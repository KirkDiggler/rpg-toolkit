// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// Durable condition state across a suspension.
//
// Wave 2 established that no Go stack survives a wait: a suspension drops every
// entity, and Answer reloads from data. That turns a question the design could
// have deferred into an invariant it must honour — if a condition's durable
// state does not round-trip through the character's own blob, a suspension
// quietly ends the rage.
//
// WHAT THESE TESTS PIN, EXACTLY: that verbs with no character mutation do not
// damage the host's stored character. First-ever Join is now deliberately
// outside that set: it performs a normal long rest and persists the complete
// outcome. The Join row below is therefore a real NON-FIRST Join, established
// through Join then Exit so persisted EverMembers — not a test-only flag — is
// what suppresses the second rest and save.
//
// That negative remains load-bearing. A non-first Join must not save over a
// record it could not read whole, and it no longer reads one leniently: the
// projection refuses a condition it cannot load (rpg-toolkit#1968), so a
// rejoin past one is refused and the store keeps every byte.
type ConditionsTestSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager
	// live is whether the suite's manager has statuses live.
	live bool
}

func TestConditionsSuite(t *testing.T) {
	suite.Run(t, new(ConditionsTestSuite))
}

func (s *ConditionsTestSuite) SetupTest() { s.launch(true) }

// launch hosts the ambush, with statuses live or not
// ([session.Config.StatusesLive]). Live, every sheet holds its statuses and
// alice rages as a raging status; not live (a test of the legacy shape
// itself), alice rages as the raging condition.
func (s *ConditionsTestSuite) launch(live bool) {
	s.live = live
	s.sessions = newFakeSessions()
	s.encounters = newFakeEncounters()
	s.characters = newFakeCharacters(ragingDwarf("alice"), dwarfCharacter("bob"))
	s.mgr = s.managerOverStores(s.sessions, s.encounters, s.characters)

	launchScene(s.T(), s.mgr, ambushWorld())
	// The launch long-rests every party sheet, and a long rest ends a rage:
	// alice is put back mid-rage after it, as the suite's subject needs.
	if !live {
		s.characters.byID["alice"] = withFreeStatuses(withFreeReactions(ragingDwarf("alice")))
		return
	}
	s.characters.byID["alice"] = withFreeStatuses(ragingDwarfOnStatuses("alice"))
	lookAgainOnStatuses(s.T(), s.mgr, s.characters, s.sessions, "sess")
	s.Require().True(heldOf(s.T(), s.mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")
}

func (s *ConditionsTestSuite) SetupSubTest() { s.SetupTest() }

func (s *ConditionsTestSuite) managerOverStores(
	sessions *fakeSessions, encounters *fakeEncounters, characters *fakeCharacters,
) *session.Manager {
	mgr, err := session.NewManager(&session.Config{StatusesLive: s.live, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: encounters,
		Characters: characters,
	})
	s.Require().NoError(err)
	return mgr
}

// ragingDwarf is Alice mid-rage, with the durable state a rage actually carries.
//
// The fields are deliberately non-zero and non-default: TurnsActive 2 rather
// than 0, both this-turn flags set. A round-trip that reconstructed a rage from
// scratch would produce zeroes here and pass any test that only asked "is she
// still raging".
func ragingDwarf(id string) *character.Data {
	data := dwarfCharacter(id)
	blob, err := ragingForTest(id).ToJSON()
	if err != nil {
		panic("building the raging fixture: " + err.Error())
	}
	var saved conditions.ComposedData
	if err := json.Unmarshal(blob, &saved); err != nil {
		panic(err)
	}
	saved.Runtime.State = "raging"
	saved.Runtime.Bag["saw_turn_end"] = true
	saved.Runtime.Bag["round_activated"] = 1
	saved.Runtime.Bag["turns_active"] = 2
	saved.Runtime.Bag["was_hit_this_turn"] = true
	saved.Runtime.Bag["did_attack_this_turn"] = true
	blob, err = json.Marshal(&saved)
	if err != nil {
		panic(err)
	}
	data.Conditions = []json.RawMessage{blob}
	return data
}

// ragingDwarfOnStatuses is Alice mid-rage on statuses: the raging status as
// the rage gives it (its giver, its damage bonus) with a mark of what it has
// seen, so a rage rebuilt from scratch, holding none of that, is told apart.
func ragingDwarfOnStatuses(id string) *character.Data {
	data := dwarfCharacter(id)
	raging := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Raging().ID,
		With: map[string]any{status.GiverHole: id, "damage_bonus": 2}})
	raging[0].Marks = []string{rageGrace}
	data.Statuses = append(data.Statuses, raging...)
	return data
}

// storedBytes is the character exactly as the host holds it.
func (s *ConditionsTestSuite) storedBytes(id string) []byte {
	data, ok := s.characters.byID[id]
	s.Require().True(ok, "the store holds %q", id)
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	return raw
}

// walkIntoTheAmbush walks alice into the ogre's line of sight, which starts a
// fight and stops the walk short.
func (s *ConditionsTestSuite) walkIntoTheAmbush(mgr *session.Manager) *session.MoveOutput {
	out, err := mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice",
		Path: ambushPath(),
	})
	s.Require().NoError(err)
	return out
}

// TestAVerbLeavesTheCharacterStoreUntouched is the no-clobber pin.
//
// Every row is a path that has no business writing a sheet. The Join row is
// explicitly an exit/rejoin: first admission must write its rest, while a
// persisted EverMembers match must not. Attack remains a separate writing
// exception — see TestDamagePersists.
//
// Byte comparison rather
// than a field-by-field check on purpose: the failure this guards against is a
// well-meaning SaveCharacter added to the write path, and ToData stamps
// UpdatedAt with time.Now() on every call — so an unconditional save changes
// the bytes even when it changes no game state. A field-wise assertion chosen
// by whoever added the save would likely skip that field and pass.
func (s *ConditionsTestSuite) TestAVerbLeavesTheCharacterStoreUntouched() {
	ctx := context.Background()

	s.Run("non-first join", func() {
		_, err := s.mgr.Join(ctx, &session.JoinInput{
			Session: "sess", Member: "bob",
			Position: spatial.Position{X: 0, Y: 0},
		})
		s.Require().NoError(err, "establish the first admission through the real verb")
		_, err = s.mgr.Exit(ctx, &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
		s.Require().NoError(err, "EverMembers must survive a real exit")

		before := s.storedBytes("bob")
		_, err = s.mgr.Join(ctx, &session.JoinInput{
			Session: "sess", Member: "bob",
			Position: spatial.Position{X: 0, Y: 0},
		})
		s.Require().NoError(err)
		s.Equal(string(before), string(s.storedBytes("bob")))
	})

	s.Run("move that starts a fight", func() {
		before := cloneCharacter(s.characters.byID["alice"])
		out := s.walkIntoTheAmbush(s.mgr)
		s.Require().NotNil(out.Formed, "this walk is supposed to start a fight")
		after := cloneCharacter(s.characters.byID["alice"])
		s.Require().NotNil(after.ActionEconomy, "combat entry grants the normal budget")
		// Only the newly initialized economy and the save timestamp may
		// change. The sheet names its opportunity attack from creation, so
		// attach records nothing new: everything else the sheet held must
		// come back byte for byte.
		s.True(slices.ContainsFunc(before.Statuses, func(d status.Data) bool { return d.ID == refs.Conditions.OpportunityAttack().ID }),
			"the seeded sheet holds the opportunity attack itself")
		after.ActionEconomy = before.ActionEconomy
		after.UpdatedAt = before.UpdatedAt
		if len(before.Inventory) == 0 {
			s.Empty(after.Inventory)
			after.Inventory = before.Inventory
		}
		s.JSONEq(storedJSON(s.T(), before), storedJSON(s.T(), after))
	})
}

// TestTheRageSurvivesTheFightAndARestart is the wave-2 invariant applied to an
// entity, and the closest a test gets to the real failure: play continues from
// a process that never saw the fight start.
//
// It used to resume a suspended walk across the restart. Nothing suspends now
// (rpg-toolkit#964 slice 2), so the restart is what it always really was — the
// stores round-tripping through JSON — and the claim is unchanged: a condition
// is DURABLE, not an artifact of the manager that wrote it. All three stores go
// through, so the second manager shares no pointer with the first. The
// assertion is on the durable FIELDS rather than on "a condition is present",
// because presence is what a reconstructed-from-scratch rage would also
// satisfy.
func (s *ConditionsTestSuite) TestTheRageSurvivesTheFightAndARestart() {
	ctx := context.Background()

	out := s.walkIntoTheAmbush(s.mgr)
	s.Require().NotNil(out.Formed, "she walks into a fight")

	sessions, encounters, characters := s.roundTripAllStores()
	restarted := s.managerOverStores(sessions, encounters, characters)

	// The far side reads the same world: she is where the fight stopped her.
	seen, err := restarted.View(ctx, &session.ViewInput{Session: "sess", Member: "ogre"})
	s.Require().NoError(err)
	s.Require().Len(seen.Sightings, 1, "the ogre still holds her across the restart")
	s.Equal("alice", seen.Sightings[0].Subject)

	stored, ok := characters.byID["alice"]
	s.Require().True(ok)
	at := slices.IndexFunc(stored.Statuses, func(d status.Data) bool { return d.ID == refs.Conditions.Raging().ID })
	s.Require().GreaterOrEqual(at, 0, "she is still raging on the far side")
	got := stored.Statuses[at]
	s.Equal([]string{rageGrace}, got.Marks, "the rage remembers what it has seen")
	s.Equal("alice", got.With[status.GiverHole], "and who gave it")
	s.EqualValues(2, got.With["damage_bonus"], "and what it adds")
}

// roundTripAllStores marshals all three repositories through JSON into fresh
// ones — as close as a test gets to "a different process picked this up".
//
// The character store is included deliberately. Without it the resumed manager
// would read from the same map the suspended one wrote to, and every claim
// about a condition surviving would be a claim about a pointer that never went
// anywhere.
func (s *ConditionsTestSuite) roundTripAllStores() (*fakeSessions, *fakeEncounters, *fakeCharacters) {
	sessions := newFakeSessions()
	for id, data := range s.sessions.byID {
		var reloaded session.SessionData
		s.requeueJSON(data, &reloaded)
		sessions.byID[id] = &reloaded
	}

	encounters := newFakeEncounters()
	for id, data := range s.encounters.byID {
		var reloaded encounter.EncounterData
		s.requeueJSON(data, &reloaded)
		encounters.byID[id] = &reloaded
	}

	characters := newFakeCharacters()
	for id, data := range s.characters.byID {
		var reloaded character.Data
		s.requeueJSON(data, &reloaded)
		characters.byID[id] = &reloaded
	}
	return sessions, encounters, characters
}

func (s *ConditionsTestSuite) requeueJSON(from any, into any) {
	raw, err := json.Marshal(from)
	s.Require().NoError(err)
	s.Require().NoError(json.Unmarshal(raw, into))
}

// TestARejoinPastAnUnreadableConditionRefusesAndLeavesTheStoreWhole is where
// the non-first no-clobber property earns its keep.
//
// A FIRST admission strictly rests and therefore rejects a condition this build
// cannot parse rather than writing a lossy sheet. A rejoin now refuses the same
// way: the projection is strict (rpg-toolkit#1968), because Join writes the
// projected AC and facts onto the member and a lenient read would put numbers
// from a sheet missing an effect into play. This test establishes a prior
// admission while the record is clean, exits, then replaces the repository
// record with an unreadable condition. The rejoin is refused by name, and the
// unknown blob remains whole in the store.
//
// LEGACY SUBJECT: a condition blob this build cannot read is the legacy
// shape itself, so this runs with statuses off until the flip.
func (s *ConditionsTestSuite) TestARejoinPastAnUnreadableConditionRefusesAndLeavesTheStoreWhole() {
	s.launch(false)
	s.characters.byID["dave"] = dwarfCharacter("dave")
	_, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "dave", Position: spatial.Position{X: 0, Y: 0},
	})
	s.Require().NoError(err)
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "dave"})
	s.Require().NoError(err)

	corrupt := ragingDwarf("dave")
	corrupt.Conditions = append(corrupt.Conditions,
		json.RawMessage(`{"ref":"homebrew:conditions:hexed","character_id":"dave","stacks":3}`))
	s.characters.byID["dave"] = corrupt
	before := s.storedBytes("dave")
	beforeSaves := s.characters.saves

	out, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "dave", Position: spatial.Position{X: 0, Y: 0},
	})
	s.Require().ErrorIs(err, session.ErrBadCharacter, "a rejoin refuses what a first Join refuses")
	s.Contains(err.Error(), "hexed", "and names the condition it could not read")
	s.Nil(out)

	s.Equal(beforeSaves, s.characters.saves, "a refused rejoin writes no sheet")

	s.Equal(string(before), string(s.storedBytes("dave")),
		"the condition this build could not read is still in the store")

	var held []json.RawMessage
	s.Require().NoError(json.Unmarshal(s.storedBytes("dave"), &struct {
		Conditions *[]json.RawMessage `json:"conditions"`
	}{Conditions: &held}))
	stored := make([]string, 0, len(held))
	for _, raw := range held {
		stored = append(stored, string(raw))
	}
	s.Contains(stored, `{"ref":"homebrew:conditions:hexed","character_id":"dave","stacks":3}`,
		"the condition this build could not read is still held, byte for byte")
}
