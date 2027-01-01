// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// LoadWorldForTest composes a session's world exactly as a read does, so an
// external test can ask the encounter directly and compare its answer with
// what the session projected.
func (m *Manager) LoadWorldForTest(ctx context.Context, sessionID string) (*encounter.Encounter, error) {
	data, err := m.loadSessionData(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return m.loadWorld(ctx, data)
}

// RoundHeardForTest is whether a world round raised now would be heard at
// the session's places ([roundHeard]): a member outside a fight stands in a
// place that holds something.
func (m *Manager) RoundHeardForTest(ctx context.Context, sessionID string) (bool, error) {
	data, err := m.loadSessionData(ctx, sessionID)
	if err != nil {
		return false, err
	}
	enc, err := m.loadWorld(ctx, data)
	if err != nil {
		return false, err
	}
	roster, err := enc.Members()
	if err != nil {
		return false, err
	}
	combatTurns, err := combatTurnsOf(enc, roster)
	if err != nil {
		return false, err
	}
	return roundHeard(enc, data, roster, combatTurns), nil
}

// OpenWorldAsAVerbForTest opens a session's world the way a write verb does
// ([Manager.openForWrite]) and returns its encounter, so the session's own
// announcer answers what the test does to it. It exists because a relocation
// announces, one boundary per member moved, and the world LoadWorldForTest
// answers is a READ world whose every actor refuses by name: a test that
// relocates directly takes its world from here. It takes no lock and saves
// nothing, as a test that is the only thing touching its stores needs; the
// caller saves what it changed.
func (m *Manager) OpenWorldAsAVerbForTest(ctx context.Context, sessionID string) (*encounter.Encounter, error) {
	scope, err := m.openForWrite(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return scope.enc, nil
}

// FamilyOfBeatForTest exposes the act family table (act_family.go) to
// TestEveryBeatHasAFamily: a beat's family, whether it has one, and whether
// it is one of R9's record-only beats.
func FamilyOfBeatForTest(beat string) (family Family, mapped, recordOnlyBeat bool) {
	family, mapped = familyOf(beat)
	return family, mapped, recordOnly[beat]
}

// SpeakMenuForTest counts lines on an already-loaded world, including the
// same stored monster hold hints as Afford.
func SpeakMenuForTest(enc *encounter.Encounter, data *SessionData, member string) (int, error) {
	menu, err := (&Manager{}).readSpeakMenu(context.Background(), enc, data, member, nil, nil)
	return len(menu.lines), err
}

// CountEncounterLoadsForTest counts every encounter this package loads from
// stored data until t ends, and returns the running count. The test that
// calls it must not run in parallel: the count is package-wide.
func CountEncounterLoadsForTest(t testing.TB) func() int {
	t.Helper()
	var n atomic.Int64
	previous := loadEncounter
	loadEncounter = func(in *encounter.LoadEncounterInput) (*encounter.Encounter, error) {
		n.Add(1)
		return previous(in)
	}
	t.Cleanup(func() { loadEncounter = previous })
	return func() int { return int(n.Load()) }
}

// ActFoldWatch is what [WatchActFoldForTest] saw the live fold do.
type ActFoldWatch struct {
	mu sync.Mutex
	// unbounded is, per recipient fold in commit order, the acts the fold
	// made before rpg-project#891: the recipient's WHOLE story, cut at the
	// last entry held before the baseline.
	unbounded []Act
	// folds is one row per recipient fold.
	folds []ActFoldRead
}

// ActFoldRead is one recipient fold at one commit: what it read, and what
// the reads it replaced would have.
type ActFoldRead struct {
	Member string
	// Read is how many entries the live fold's story read returned.
	Read int
	// Whole is how many entries the member's whole story holds — what the
	// unbounded fold copied.
	Whole int
	// Delta is how many of the member's entries are at or after the
	// baseline: what this verb told them.
	Delta int
	// Needed is how many entries the fold cannot do without: from the
	// member's first entry at the baseline, or the first entry of the
	// earliest act the delta continues, to the end.
	Needed int
}

// Unbounded is the unbounded fold's acts, every recipient fold in order.
func (w *ActFoldWatch) Unbounded() []Act {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]Act(nil), w.unbounded...)
}

// Folds is one row per recipient fold, in order.
func (w *ActFoldWatch) Folds() []ActFoldRead {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]ActFoldRead(nil), w.folds...)
}

// WatchActFoldForTest watches every story read the live act fold makes until
// t ends: beside each it folds the member's whole story the way the commit
// did before rpg-project#891, and counts what each read returned. The test
// that calls it must not run in parallel: the watch is package-wide.
func WatchActFoldForTest(t testing.TB, sessionID string) *ActFoldWatch {
	t.Helper()
	w := &ActFoldWatch{}
	previous := actStory
	actStory = func(enc *encounter.Encounter, baseline uint64, member encounter.MemberID) ([]record.Entry, error) {
		out, err := previous(enc, baseline, member)
		if err != nil {
			return out, err
		}
		whole, wholeErr := enc.Story(&encounter.StoryInput{Audience: member})
		if wholeErr != nil {
			t.Errorf("whole story of %s: %v", member, wholeErr)
			return out, err
		}
		held := ""
		first := len(whole)
		for i, e := range whole {
			if e.Seq >= baseline {
				first = i
				break
			}
			held = e.ID
		}
		acts := map[string]bool{}
		for _, e := range whole[first:] {
			if tag := e.Tags[encounter.ActTag]; tag != "" {
				acts[tag] = true
			}
		}
		start := first
		for i, e := range whole[:first] {
			if acts[e.Tags[encounter.ActTag]] {
				start = i
				break
			}
		}
		w.mu.Lock()
		defer w.mu.Unlock()
		w.unbounded = append(w.unbounded, actsAfter(sessionID, string(member), ownStory(whole), held)...)
		w.folds = append(w.folds, ActFoldRead{Member: string(member), Read: len(out), Whole: len(whole), Delta: len(whole) - first, Needed: len(whole) - start})
		return out, err
	}
	t.Cleanup(func() { actStory = previous })
	return w
}

// CountParticipationAttachesForTest counts what the standing seam hands
// resolution's participation entry until t ends: the assessments, and the
// monster sheets attached for them. Every assessment asks about its players first, in
// one call that carries no monster (possibly an empty one), so a call with no
// monster in it is one assessment. The test that calls it must not run in parallel: the
// count is package-wide.
func CountParticipationAttachesForTest(t testing.TB) func() (assessments, monsterSheets int) {
	t.Helper()
	var nAssessments, nSheets atomic.Int64
	previous := participationOf
	participationOf = func(ctx context.Context, in *resolution.ParticipationInput) (*resolution.ParticipationOutput, error) {
		monsters := 0
		if in != nil {
			for _, p := range in.Participants {
				if p.Monster != nil {
					monsters++
				}
			}
		}
		nSheets.Add(int64(monsters))
		if monsters == 0 {
			nAssessments.Add(1)
		}
		return previous(ctx, in)
	}
	t.Cleanup(func() { participationOf = previous })
	return func() (int, int) { return int(nAssessments.Load()), int(nSheets.Load()) }
}

// WithSiteWalls, EditSiteForTest and SiteFieldForTest reach a stored world's
// site, which the checkpoint names by hash (rpg-project#879 S5): see
// sitehelp_internal_test.go.
var (
	WithSiteWalls    = withSiteWalls
	EditSiteForTest  = editSite
	SiteFieldForTest = siteField
)

// OpenActForTest opens an act on a kept copy, so a test can hand the session
// a copy its Rebind refuses (ErrVerbInFlight).
func (r *Resident) OpenActForTest(verb string) error {
	_, err := r.enc.OpenAct(&encounter.OpenActInput{Verb: verb})
	return err
}

// monsterSheetLoads counts every monster the sheet seam loads, in every test
// of the package; read by benchmarks through [MonsterSheetLoadsForTest].
var monsterSheetLoads atomic.Int64

func init() {
	load := loadMonsterForSheet
	loadMonsterForSheet = func(ctx context.Context, d *monster.Data) (*monster.Monster, error) {
		monsterSheetLoads.Add(1)
		return load(ctx, d)
	}
}

// MonsterSheetLoadsForTest is how many monsters the sheet seam has loaded so
// far, package-wide (rpg-toolkit#2493). A count, never a gate.
func MonsterSheetLoadsForTest() int { return int(monsterSheetLoads.Load()) }

// SightForTest is how far member sees, in cells, as the encounter's sight
// question is answered ([sheetSeam.Sight]). A read: nothing is written.
func SightForTest(ctx context.Context, m *Manager, sessionID, member string) (int, error) {
	scope, err := m.openForWrite(ctx, sessionID)
	if err != nil {
		return 0, err
	}
	reach, err := sheetsBeside(scope.standing).Sight([]encounter.MemberID{encounter.MemberID(member)})
	if err != nil {
		return 0, err
	}
	return reach[encounter.MemberID(member)], nil
}

// SheetFactsForTest is what the sheet seam tells the encounter about a member
// of a launched session, read off the stored sheet as a verb would read it
// (rpg-project#1561). A read: nothing is written.
func SheetFactsForTest(ctx context.Context, m *Manager, sessionID, member string) (encounter.SheetFacts, error) {
	scope, err := m.openForWrite(ctx, sessionID)
	if err != nil {
		return encounter.SheetFacts{}, err
	}

	return sheetsBeside(scope.standing).readFacts(encounter.MemberID(member))
}

// PerceivedGiverForTest is the giver a landing would name to the creature: the
// member only when the creature could perceive them, else empty
// (rpg-project#1656). A read: nothing is written.
func PerceivedGiverForTest(ctx context.Context, m *Manager, sessionID, creature, giver string) (string, error) {
	scope, err := m.openForWrite(ctx, sessionID)
	if err != nil {
		return "", err
	}

	return string(m.perceivedGiver(scope, encounter.MemberID(creature), giver)), nil
}

// The door's own asks, for the session's door tests (the table no longer
// carries them: it asks the host by kind).
type (
	// PayAskT is one payment asked of the door.
	PayAskT = payAsk
	// HoldsAskT is the members whose coin is read.
	HoldsAskT = holdsAsk
	// HoldingsT is the coin read.
	HoldingsT = holdings
	// PaidT is the door's answer to a payment.
	PaidT = paid
	// GiveAskT is a status asked of the giver.
	GiveAskT = giveAsk
)

// CanPay, Pay and Holds are the door's own methods.
func (d *TableDoorForTest) CanPay(ctx context.Context, in *PayAskT) (bool, error) {
	return d.raw.CanPay(ctx, in)
}

// Pay takes the cost through the door.
func (d *TableDoorForTest) Pay(ctx context.Context, in *PayAskT) (*PaidT, error) {
	return d.raw.Pay(ctx, in)
}

// Holds reads each guard's coin.
func (d *TableDoorForTest) Holds(ctx context.Context, in *HoldsAskT) (*HoldingsT, error) {
	return d.raw.Holds(ctx, in)
}

// TableDoorForTest is the table's Door over one verb's scope, opened the way a
// table move opens it, with a way to read what it has taken so far. It saves
// nothing, as the verb that owns it would not until it returned nil.
type TableDoorForTest struct {
	tableplay.Host
	raw   *tableDoor
	scope *writeScope
	held  *pendingSheets
}

// NewTableDoorForTest opens a write scope on the session and builds the door a
// table move hands every verb.
func (m *Manager) NewTableDoorForTest(ctx context.Context, sessionID string) (*TableDoorForTest, error) {
	scope, err := m.openForWrite(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	held := &pendingSheets{}

	raw := &tableDoor{scope: scope, sheets: m.sheetsFor(scope), held: held}

	return &TableDoorForTest{Host: newTableHost(nil, raw, nil), raw: raw, scope: scope, held: held}, nil
}

// Translate is a table verb's error told as a player reads it, with what this
// door refused so far, as a verb that ended on that error would tell it.
func (d *TableDoorForTest) Translate(err error, member string, kind TableMoveKind, sitting tableplay.SittingData) error {
	return translateTableAt(err, member, kind, "", sitting, d.raw.refused)
}

// GuardCoin is a guard's coin, in copper, on his sheet in the scope.
func (d *TableDoorForTest) GuardCoin(id string) int {
	sheet, ok := npcSheet(d.scope.data, id)
	if !ok {
		return -1
	}

	return sheet.Wallet.Copper
}

// HeldCoin is a character's coin, in copper, on the sheet the verb holds for
// it, and whether the verb holds one at all.
func (d *TableDoorForTest) HeldCoin(id string) (int, bool) {
	record, ok := d.held.byID[id]
	if !ok {
		return 0, false
	}

	return record.Wallet.Copper, true
}

// NewTableCheckerForTest opens a write scope on the session and builds the
// check seam a table move hands every verb that plays guards, so a test can
// roll a seat's save through the session exactly as a table does.
func (m *Manager) NewTableCheckerForTest(ctx context.Context, sessionID string) (tableplay.Host, error) {
	scope, err := m.openForWrite(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	seams := m.tableSeamsFor(scope, m.sheetsFor(scope), &pendingSheets{}, "")

	return seams.host, nil
}

// PlayForTest is a seat's move of an authored game through the production entry
// (TableMove with the play kind; it was the test-only path before S19f): the same lock, scope, wallets, record, sheets and
// commit as a table move, with the same seams. It exists because the general
// "play a move by name" entry is a later slice's (S19f, rpg-project#1648), and
// this slice's save and status seams are proven through the verb that calls them.
// in.Kind is ignored; the move is the game's own word.
func (m *Manager) PlayForTest(ctx context.Context, in *TableMoveInput, move string) (*TableMoveOutput, error) {
	moved := *in
	moved.Kind, moved.Move = TableMovePlay, move

	return m.TableMove(ctx, &moved)
}

// PlayWithHostForTest is [Manager.PlayForTest] with the host the verb is handed
// wrapped by wrap (nil: as it is), so a test can make a host answer what the
// session's own never does (an error of a kind, a refusal at Do).
func (m *Manager) PlayWithHostForTest(
	ctx context.Context, in *TableMoveInput, move string, wrap func(tableplay.Host) tableplay.Host,
) (*TableMoveOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	ctx, cancel := tableMoveContext(ctx)
	defer cancel()
	moved := *in
	// A roll is a move with a time and nothing else this path reads.
	moved.Kind = TableMoveRoll

	return m.tableMove(ctx, &moved, func(
		ctx context.Context, scope *writeScope, sheets sheetStore, held *pendingSheets, in *TableMoveInput,
		sitting tableplay.SittingData,
	) (*tableOutput, error) {
		seams := m.tableSeamsFor(scope, sheets, held, in.Table)
		host := seams.host
		if wrap != nil {
			host = wrap(host)
		}
		out, err := tableplay.Play(ctx, &tableplay.PlayInput{
			Data: sitting, Member: in.Member, Move: move, At: in.At, Teller: seams.teller,
			Host: host,
		})
		if err != nil {
			return nil, translateTableAt(err, in.Member, in.Kind, in.Move, sitting, seams.door.refused)
		}

		return &tableOutput{Data: out.Data, Steps: out.Steps, Wallets: out.Wallets, faults: out.Faults, statuses: seams.statuses, host: host}, nil
	})
}

// SetTableMoveTimeoutForTest changes the server-side time a table move may take
// once it holds the session's lock, and answers how to put it back.
func SetTableMoveTimeoutForTest(d time.Duration) (restore func()) {
	was := tableMoveTimeout
	tableMoveTimeout = d

	return func() { tableMoveTimeout = was }
}

// TableStatusesForTest is the table's status giver over one verb's scope.
type TableStatusesForTest struct{ raw *tableStatuses }

// NewTableStatusesForTest opens a write scope on the session and builds the
// giver a table move hands every verb that plays guards.
func (m *Manager) NewTableStatusesForTest(ctx context.Context, sessionID, table string) (*TableStatusesForTest, error) {
	scope, err := m.openForWrite(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return &TableStatusesForTest{raw: m.tableSeamsFor(scope, m.sheetsFor(scope), &pendingSheets{}, table).statuses}, nil
}

// Give asks for a status, as a table does.
func (g *TableStatusesForTest) Give(ctx context.Context, in *giveAsk) error {
	return g.raw.Give(ctx, in)
}

// Failure is what ended the verb for the giver, if anything did.
func (g *TableStatusesForTest) Failure() error { return g.raw.failure() }

// ReadHostForTest is the host a view is judged by when no verb runs: the
// session's own host over no seams.
func ReadHostForTest() tableplay.Host { return readHost() }

// CreatedStatusesForTest is createdStatuses for the external fixtures.
func CreatedStatusesForTest(class classes.Class, level int) []status.Data {
	return createdStatuses(class, level)
}

// GivenStatusesForTest is givenStatuses for the external fixtures.
func GivenStatusesForTest(givings ...classes.StatusRef) []status.Data {
	return givenStatuses(givings)
}

// FreeStatusesForTest is freeStatuses for the external fixtures.
func FreeStatusesForTest() []status.Data { return freeStatuses() }

// HeldForTest is what one member holds as the session reads it: from its
// statuses, over the session's game and the member's stored sheet.
type HeldForTest struct {
	// Rows are the rows its sheet shows for them (CharacterState.Statuses).
	Rows []StatusRow
	// Saved are the statuses as stored, for what a row does not show (a
	// giving's link).
	Saved []status.Data
}

// HeldForTest reads what member holds the way the session reads it: the
// session's game ([Manager.statusesGame]) and the member's stored sheet, a
// monster's from the session's NPCs and a player's from the character
// store, through [sheetStatusRows]. Errors: the session or the sheet cannot be read; a held
// status the game does not have.
func (m *Manager) HeldForTest(ctx context.Context, sessionID, member string) (HeldForTest, error) {
	data, err := m.loadSessionData(ctx, sessionID)
	if err != nil {
		return HeldForTest{}, err
	}
	return m.heldIn(ctx, data, member)
}

// heldIn is [Manager.HeldForTest] over session data already in hand: the
// package's own tests, which hold a write scope rather than a saved session,
// read a member the same one way.
func (m *Manager) heldIn(ctx context.Context, data *SessionData, member string) (HeldForTest, error) {
	game, err := m.statusesGame(ctx, data)
	if err != nil {
		return HeldForTest{}, err
	}
	var saved []status.Data
	found := false
	for i := range data.NPCs {
		if data.NPCs[i].ID == member {
			saved, found = data.NPCs[i].Statuses, true
			break
		}
	}
	if !found {
		sheet, err := m.characters.GetCharacter(ctx, member)
		if err != nil {
			return HeldForTest{}, err
		}
		saved = sheet.Statuses
	}
	rows, err := sheetStatusRows(game, saved)
	if err != nil {
		return HeldForTest{}, err
	}
	return HeldForTest{Rows: rows, Saved: saved}, nil
}

// StatusGameForTest is the game the session's verbs hand every sheet they
// play ([Manager.statusesGame]): nil while statuses are not live. A test
// that reads a stored sheet the way the host would hands it this game
// (ReadStatusesIn), as [playCharacter] does. Errors: the session cannot be
// read; its statuses do not compile.
func (m *Manager) StatusGameForTest(ctx context.Context, sessionID string) (*status.Game, error) {
	data, err := m.loadSessionData(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return m.statusesGame(ctx, data)
}

// WithRuleShapesForTest joins statuses in the rules' own shape to the
// rulebook's half of every verb's game for t's span ([rulebookGame],
// [status.Game.WithShapes]): a door driven black-box through a step no
// rulebook status has yet (a grant a rest hears).
//
// NEVER IN A PARALLEL TEST: it swaps a package variable. t.Setenv enforces
// it, since the testing package panics when a test that set the
// environment calls t.Parallel, in either order
// (TestRuleShapesRefuseAParallelTest).
func WithRuleShapesForTest(t testing.TB, shapes map[string]json.RawMessage) {
	t.Helper()
	t.Setenv("SESSION_TEST_RULE_SHAPES_SWAPPED", "1")
	shaped, err := status.RulebookGame().WithShapes(shapes)
	if err != nil {
		t.Fatalf("rule shapes: %v", err)
	}
	was := rulebookGame
	rulebookGame = func() *status.Game { return shaped }
	t.Cleanup(func() { rulebookGame = was })
}

// CharacterReadsForTest is what the session reads of a stored character
// sheet with the rulebook's game: its passive Perception as the held facts
// carry it ([characterHeldReads]) and its initiative modifiers as the
// initiative seam hands them to the roll ([initiativeSeam.initiativeModifiers]
// over [character.Character.Initiative]), each as "<source>:<amount>".
func CharacterReadsForTest(ctx context.Context, record *character.Data) (passive int, initiative []string, err error) {
	game := rulebookGame()
	passive, _, err = characterHeldReads(ctx, record.ID, record, game)
	if err != nil {
		return 0, nil, err
	}
	sheet, err := playCharacter(ctx, record, game)
	if err != nil {
		return 0, nil, err
	}
	answer, err := sheet.Initiative()
	if err != nil {
		return 0, nil, err
	}
	for _, m := range modifiersFor(answer.Contributions) {
		initiative = append(initiative, fmt.Sprintf("%s:%d", m.Source.Name, m.Amount))
	}
	return passive, initiative, nil
}
