// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// copyOf returns an independent copy, the way a real repository does.
//
// This matters more than it looks. A fake that hands back the pointer it stores
// makes every in-memory mutation instantly "persisted", so a verb that forgets
// to save still passes — the store and the working copy are the same object.
// Found by a mutant that deleted a save and survived; every fake in this file
// had the flaw, and had had it since wave 1.
func copyOf[T any](in *T) (*T, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// fakeSessions is an in-memory SessionRepository. Key-value only, matching S12:
// if a test double needed more than get-and-put to satisfy it, the interface
// would be asking too much of a real store.
type fakeSessions struct {
	byID  map[string]*session.SessionData
	saves int
	// honorCtx makes every call fail with the context's error once it has ended,
	// as a real store does.
	honorCtx bool
}

func newFakeSessions() *fakeSessions {
	return &fakeSessions{byID: map[string]*session.SessionData{}}
}

func (f *fakeSessions) GetSession(ctx context.Context, id string) (*session.SessionData, error) {
	if err := f.ctxDone(ctx); err != nil {
		return nil, err
	}
	data, ok := f.byID[id]
	if !ok {
		return nil, session.ErrNotFound
	}
	return copyOf(data)
}

func (f *fakeSessions) SaveSession(ctx context.Context, data *session.SessionData) error {
	if err := f.ctxDone(ctx); err != nil {
		return err
	}
	f.saves++
	f.byID[data.ID] = data
	return nil
}

// fakeEncounters is an in-memory EncounterRepository.
type fakeEncounters struct {
	byID    map[string]*encounter.EncounterData
	saves   int
	records int
	// lapses is the armed lapses of each save, in save order, so a test can
	// read which count was due when a status ended ([endedCounts]).
	lapses [][]encounter.StatusLapseData
	// honorCtx: see fakeSessions.
	honorCtx bool
}

func newFakeEncounters() *fakeEncounters {
	return &fakeEncounters{byID: map[string]*encounter.EncounterData{}}
}

func (f *fakeEncounters) GetEncounter(ctx context.Context, id string) (*encounter.EncounterData, error) {
	if err := f.ctxDone(ctx); err != nil {
		return nil, err
	}
	data, ok := f.byID[id]
	if !ok {
		return nil, session.ErrNotFound
	}
	return copyOf(data)
}

func (f *fakeEncounters) SaveEncounter(ctx context.Context, id string, data *encounter.EncounterData) error {
	if err := f.ctxDone(ctx); err != nil {
		return err
	}
	f.saves++
	if previous, ok := f.byID[id]; ok {
		before, after := storedNextSeq(previous), storedNextSeq(data)
		if after > before {
			f.records += int(after - before)
		}
	}
	f.byID[id] = data
	f.lapses = append(f.lapses, slices.Clone(data.Lapses))
	return nil
}

// storedNextSeq normalizes record.LogData's zero encoding for a fresh log to
// the runtime next sequence, so fakeEncounters can count appended story beats.
func storedNextSeq(data *encounter.EncounterData) uint64 {
	if data == nil || data.Log.NextSeq == 0 {
		return 1
	}
	return data.Log.NextSeq
}

// fakeCharacters is an in-memory CharacterRepository.
type fakeCharacters struct {
	byID map[string]*character.Data

	// saves counts durable character writes independently of stored values.
	saves int

	// loads counts GetCharacter calls, so a test can assert that loading
	// happens per call rather than being cached between them.
	loads int

	// asked counts them per ID, because a count alone stopped being able to
	// answer the question two tests ask. Every sight refresh now consults the
	// standing capability, which reads the players' sheets — so "was the
	// repository touched" and "was THIS member looked up" are different
	// questions, and only the second one is a claim about the entry verbs.
	asked map[string]int

	// failFrom makes a member's sheet fail to load from that many asks of it
	// on (counted in asked): a repository that goes down partway through a
	// verb. Nil never fails.
	failFrom map[string]int

	// failOn makes a member's sheet fail to load at exactly that ask of it (counted
	// in asked) and at no other: a repository that blips once. Nil never fails.
	failOn map[string]int

	// honorCtx: see fakeSessions.
	honorCtx bool
}

func newFakeCharacters(chars ...*character.Data) *fakeCharacters {
	f := &fakeCharacters{byID: map[string]*character.Data{}, asked: map[string]int{}}
	for _, c := range chars {
		f.byID[c.ID] = withFreeStatuses(withFreeReactions(c))
	}
	return f
}

// withFreeReactions gives a hand-built fixture what the character draft's
// Finalize gives a real sheet: the reactions every combatant carries are
// written into its stored conditions, because a member holds only what its
// stored record says. A fixture that skips this holds no opportunity attack.
//
// Idempotent, because a suite may hand the same record to a fresh store more
// than once and a sheet naming one reaction twice is not a sheet.
// withFreeStatuses gives c the free reactions as statuses, as creation does
// ([session.FreeStatusesForTest]), each it does not already hold by id: until
// the flip a creature holds both systems.
func withFreeStatuses(c *character.Data) *character.Data {
	for _, free := range session.FreeStatusesForTest() {
		if !slices.ContainsFunc(c.Statuses, func(d status.Data) bool { return d.ID == free.ID }) {
			c.Statuses = append(c.Statuses, free)
		}
	}
	return c
}

// withoutFreeReactions takes withFreeReactions' blobs back off a fixture, so a
// sheet put back after a re-look on statuses holds no condition but what its
// test wrote on purpose.
func withoutFreeReactions(c *character.Data) *character.Data {
	free := map[string]bool{}
	for _, reaction := range conditions.FreeReactions(c.ID) {
		blob, err := reaction.ToJSON()
		if err != nil {
			panic(err)
		}
		free[string(blob)] = true
	}
	c.Conditions = slices.DeleteFunc(slices.Clone(c.Conditions), func(held json.RawMessage) bool {
		return free[string(held)]
	})
	if len(c.Conditions) == 0 {
		c.Conditions = nil
	}
	return c
}

func withFreeReactions(c *character.Data) *character.Data {
	for _, reaction := range conditions.FreeReactions(c.ID) {
		blob, err := reaction.ToJSON()
		if err != nil {
			panic(err)
		}
		held := false
		for _, stored := range c.Conditions {
			if bytes.Equal(stored, blob) {
				held = true
			}
		}
		if !held {
			c.Conditions = append(c.Conditions, blob)
		}
	}
	return c
}

func (f *fakeCharacters) GetCharacter(ctx context.Context, id string) (*character.Data, error) {
	if err := f.ctxDone(ctx); err != nil {
		return nil, err
	}
	f.loads++
	f.asked[id]++
	if from, down := f.failFrom[id]; down && f.asked[id] >= from {
		return nil, errors.New("the character store is down")
	}
	if at, blip := f.failOn[id]; blip && f.asked[id] == at {
		return nil, errors.New("the character store is down")
	}
	data, ok := f.byID[id]
	if !ok {
		return nil, session.ErrNotFound
	}
	return cloneCharacter(data), nil
}

// cloneCharacter copies without going through JSON.
//
// Characters get their own clone because one fixture deliberately holds a
// MALFORMED json.RawMessage to exercise the upstream drop path, and malformed
// raw JSON cannot be marshalled. That fixture is reachable in process but not
// from a real JSON store, so modelling it costs a struct copy rather than a
// round trip.
func cloneCharacter(in *character.Data) *character.Data {
	out := *in
	out.Conditions = slices.Clone(in.Conditions)
	out.Features = slices.Clone(in.Features)
	out.Inventory = slices.Clone(in.Inventory)
	return &out
}

func (f *fakeCharacters) SaveCharacter(ctx context.Context, data *character.Data) error {
	if err := f.ctxDone(ctx); err != nil {
		return err
	}
	f.saves++
	f.byID[data.ID] = data
	return nil
}

// dwarfCharacter builds a minimal stored character.
//
// A DWARF on purpose. Speed is not a field of character.Data at all — it is
// derived from race by the loaded character — and a dwarf's 25 is distinct
// both from a human's 30 and from the 30 that GetSpeed falls back to when race
// data is missing. So an assertion of 25 can only pass if the stored bytes were
// genuinely reconstituted, which is the thing worth proving.
func dwarfCharacter(id string) *character.Data {
	return &character.Data{
		ID:               id,
		PlayerID:         "player-" + id,
		Name:             "Alice",
		Level:            3,
		Levels:           syntheticLevels(classes.Fighter, 3),
		ProficiencyBonus: 2,
		RaceID:           races.Dwarf,
		ClassID:          classes.Fighter,
		HitPoints:        24,
		MaxHitPoints:     28,
		// ArmorClass is the STORED scalar and is deliberately left at 16 while
		// the ability scores below derive to 12 (10 + DEX 14's +2, unarmoured).
		// projectCharacter folds AC rather than echoing this field, so the two
		// disagreeing is what makes the assertion discriminating — the same
		// trick the Speed assertion uses with a dwarf's 25.
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16,
			abilities.DEX: 14, // +2
			abilities.CON: 15,
			abilities.INT: 10,
			abilities.WIS: 12,
			abilities.CHA: 8,
		},
	}
}

// testCharacters holds the cast the suites join through Join. Members placed
// directly into a world fixture never pass through the repository, so only the
// ones a test actually joins need to exist here.
func testCharacters() *fakeCharacters {
	return newFakeCharacters(
		dwarfCharacter("alice"),
		dwarfCharacter("bob"),
		dwarfCharacter("carol"),
		dwarfCharacter("dave"),
		dwarfCharacter("erin"),
	)
}

// currentDeclaration returns the server-authored current offer for one verb.
// Mutation tests call this exactly where a real client would refresh Afford;
// no helper guesses or reconstructs a selector.
func currentDeclaration(
	t fataler, mgr *session.Manager, sessionID, member string, verb session.Verb,
) session.Declaration {
	out, err := mgr.Afford(context.Background(), &session.AffordInput{Session: sessionID, Member: member})
	if err != nil {
		t.Fatalf("afford %s for %s: %v", verb, member, err)
	}
	for _, declaration := range out.Declarations {
		if declaration.Verb == verb {
			return declaration
		}
	}
	t.Fatalf("afford returned no %s declaration for %s", verb, member)
	return session.Declaration{}
}

func currentAttackID(t fataler, mgr *session.Manager, sessionID, member string) string {
	return currentDeclaration(t, mgr, sessionID, member, session.VerbAttack).ID
}

func currentMoveID(t fataler, mgr *session.Manager, sessionID, member string) string {
	return currentDeclaration(t, mgr, sessionID, member, session.VerbMove).ID
}

func currentEndTurnID(t fataler, mgr *session.Manager, sessionID, member string) string {
	return currentDeclaration(t, mgr, sessionID, member, session.VerbEndTurn).ID
}

// fakeStream records the acts the act stream was handed (Config.Acts).
type fakeStream struct {
	published []session.Act
}

func (f *fakeStream) PublishActs(_ context.Context, acts []session.Act) error {
	f.published = append(f.published, acts...)
	return nil
}

// ManagerTestSuite covers construction (S8): the manager refuses to exist
// without what it needs, and says which piece is missing.
type ManagerTestSuite struct {
	suite.Suite
}

// TestNilConfigRejected distinguishes a nil config from an incomplete one. They
// are different mistakes — one is a bad call site, the other an incomplete
// wiring decision — and collapsing them into one error would send whoever hits
// it looking in the wrong place.
func (s *ManagerTestSuite) TestNilConfigRejected() {
	mgr, err := session.NewManager(nil)
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrNilConfig)
	s.NotErrorIs(err, session.ErrIncompleteConfig, "a nil config is not an incomplete one")
	s.Nil(mgr)
}

// TestEachRequirementIsCheckedByName is the heart of S8. Every required
// dependency gets its own row, so a check that silently stopped validating one
// of them fails here rather than surfacing as a nil-pointer panic mid-turn in
// production.
//
// The assertion is on the NAME appearing in the message, not merely on the
// sentinel: a host wiring several at once needs to be told which one, and an
// error that only says "incomplete config" makes that a guessing game.
func (s *ManagerTestSuite) TestEachRequirementIsCheckedByName() {
	cases := []struct {
		name   string
		config *session.Config
		expect string
	}{
		{
			name: "sessions absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{}, Encounters: newFakeEncounters(),
				Characters: testCharacters(),
			},
			expect: "Sessions",
		},
		{
			name: "encounters absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: newFakeSessions(),
				Characters: testCharacters(),
			},
			expect: "Encounters",
		},
		{
			name:   "characters absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters()},
			expect: "Characters",
		},
		{
			// Discovery is the only way hidden content is found, so a
			// manager without character configuration would not know any
			// finder's audience: refused at construction, never turned off.
			name: "character config absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
				Characters: testCharacters(),
			},
			expect: "CharacterConfig",
		},
		{
			name: "acts absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
				Characters: testCharacters(),
			},
			expect: "Acts",
		},
		{
			// A fight now starts by itself, inside an ordinary Move. A host
			// that wired everything else and forgot this one would get a
			// working session that failed the first time two sides saw each
			// other — which is exactly the mid-turn panic S8 exists to convert
			// into a startup failure.
			name: "dice absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
				Characters: testCharacters(),
			},
			expect: "Dice",
		},
		{
			name: "presentation IDs absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), Dice: testDice{}, TurnDriver: session.Pass{},
				Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
				Characters: testCharacters(),
			},
			expect: "PresentationIDs",
		},
		{
			// A fight can also form — or a turn can end — with the clock
			// landing on a member nobody plays: a host that wired everything
			// else and forgot this one would get a working session that
			// stalled the first time initiative rolled a monster first, or a
			// player ended their turn ahead of one (rpg-toolkit#1162).
			name: "turndriver absent",
			config: &session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
				Characters: testCharacters(),
			},
			expect: "TurnDriver",
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			mgr, err := session.NewManager(tc.config)
			s.Require().Error(err)
			s.ErrorIs(err, session.ErrIncompleteConfig)
			s.Contains(err.Error(), tc.expect, "the error must name what is missing")
			s.Nil(mgr)
		})
	}
}

// TestMissingReportIsDeterministic pins that a config missing several things
// always names the same one first. A host fixing its wiring should see a stable
// sequence rather than a message that changes between runs — the difference
// between "fix these in order" and "guess again."
func (s *ManagerTestSuite) TestMissingReportIsDeterministic() {
	for i := 0; i < 20; i++ {
		_, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}})
		s.Require().Error(err)
		s.Contains(err.Error(), "Sessions", "the first missing name must be stable across runs")
	}
}

// TestDiscardActsIsAcceptedAsAStream is the must-accept row.
//
// The act stream is required, which makes the over-tightening risk real: a
// check that demanded a "real" stream — anything beyond non-nil — would break
// every test, every headless simulation, and every analysis run, while
// passing every rejection row above.
//
// The point of DiscardActs is that wanting no delivery stays possible while
// being a stated decision. A nil reads as an oversight; this reads as a choice,
// and it greps.
func (s *ManagerTestSuite) TestDiscardActsIsAcceptedAsAStream() {
	characters := testCharacters()
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions:   sessions,
		Encounters: newFakeEncounters(),
		Characters: characters,
	})
	s.Require().NoError(err, "an explicit no-op stream is a legitimate configuration")
	s.NotNil(mgr)
}

// TestFullyWiredConstructs is the other positive control: a real stream,
// which is what any actual game supplies.
func (s *ManagerTestSuite) TestFullyWiredConstructs() {
	characters := testCharacters()
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(&fakeStream{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions:   sessions,
		Encounters: newFakeEncounters(),
		Characters: characters,
	})
	s.Require().NoError(err)
	s.NotNil(mgr)
}

func TestManagerSuite(t *testing.T) {
	suite.Run(t, new(ManagerTestSuite))
}

func storedJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(t, err)
	return string(raw)
}

// conditionByRef returns the stored condition carrying ref, or nil. A sheet's
// condition list is not a closed set the test owns — attach records the free
// reactions a member carries (rpg-toolkit#1958 item 9) — so a test about one
// condition asserts that condition's presence or absence, never the list's
// length.
func conditionByRef(t *testing.T, stored []json.RawMessage, ref string) json.RawMessage {
	t.Helper()
	for _, raw := range stored {
		var peek struct {
			Ref core.Ref `json:"ref"`
		}
		require.NoError(t, json.Unmarshal(raw, &peek))
		if peek.Ref.String() == ref {
			return raw
		}
	}
	return nil
}

func (f *fakeSessions) ctxDone(ctx context.Context) error {
	if f.honorCtx {
		return ctx.Err()
	}

	return nil
}

func (f *fakeEncounters) ctxDone(ctx context.Context) error {
	if f.honorCtx {
		return ctx.Err()
	}

	return nil
}

func (f *fakeCharacters) ctxDone(ctx context.Context) error {
	if f.honorCtx {
		return ctx.Err()
	}

	return nil
}
