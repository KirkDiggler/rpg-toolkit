// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_move_test.go is Table games S4 (rpg-project#1471): a run holds its
// game tables from launch and a player moves at one. Played on the small site
// testdata/table-games-site.yaml. Each move's expectation is the same tableplay
// verb run on the sitting before it, with the faces the session rolled
// replayed: a session that rolled anything else, or recorded other steps,
// fails against it.

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

const tableSitePath = "testdata/table-games-site.yaml"

const messHall = "mess-hall-table"

// tableDice hands out a script and then 1 for every roll after it, and logs
// every face it hands out since its last mark.
type tableDice struct {
	rolls  []int
	next   int
	log    []int
	sizes  []int // the size of the die each logged face was rolled on
	broken error // when set, every roll fails with it
	// failAt is the roll, counted from 1 since the last mark, that fails with
	// errDiceFailed; 0 never fails.
	failAt int
	count  int
	// onRoll is called once, at the next roll, before it is made.
	onRoll func()
}

var errDiceFailed = errors.New("the dice failed")

func (d *tableDice) Roll(_ context.Context, size int) (int, error) {
	if d.onRoll != nil {
		call := d.onRoll
		d.onRoll = nil
		call()
	}
	if d.broken != nil {
		return 0, d.broken
	}
	d.count++
	if d.failAt != 0 && d.count == d.failAt {
		return 0, errDiceFailed
	}
	face := 1
	if d.next < len(d.rolls) {
		face = d.rolls[d.next]
		d.next++
	}
	face = onTheDie(face, size)
	d.log = append(d.log, face)
	d.sizes = append(d.sizes, size)
	return face, nil
}

func (d *tableDice) RollN(ctx context.Context, count, size int) ([]int, error) {
	out := make([]int, 0, count)
	for i := 0; i < count; i++ {
		face, err := d.Roll(ctx, size)
		if err != nil {
			return nil, err
		}
		out = append(out, face)
	}
	return out, nil
}

func (d *tableDice) mark() { d.log, d.sizes, d.count = nil, nil, 0 }

// replay answers the faces the session rolled, in order.
type replay struct{ faces []int }

func (r *replay) RollN(_ context.Context, count, _ int) ([]int, error) {
	out := r.faces[:count]
	r.faces = r.faces[count:]
	return out, nil
}

type tableScene struct {
	t     *testing.T
	mgr   *session.Manager
	chars *fakeCharacters
	sess  *fakeSessions
	encs  *fakeEncounters
	dice  *tableDice
	// now is the host's clock for the scene: every table move is stamped with it.
	now time.Time
	// driver is the scene's turn driver; nil is Pass, which moves no creature.
	driver session.TurnDriver
	// machined is a scene whose guards are driven by their own machines: what
	// they pick is theirs, so a move is not replayed through tableplay's default
	// guard.
	machined bool
	// lastNudge is the answer of the last nudge the scene sent.
	lastNudge *session.TableMoveOutput
	// live, when set, keeps every act the host publishes as a commit lands.
	live *actCapture
	// logger, when set, is the host's logger.
	logger *slog.Logger
}

func tableSiteText(t *testing.T, pairs ...string) string {
	t.Helper()
	raw, err := os.ReadFile(tableSitePath)
	require.NoError(t, err)
	site, _ := splitWorldPairs(pairs)
	return withCheatsWritten(t, editText(t, string(raw), site))
}

// tableWorld is the world's list the table site plays in after pairs: the
// pairs that edit the world's list ([worldAt]) applied to the list beside
// the site ([worldText]), as the host stores it.
func tableWorld(t *testing.T, pairs ...string) map[string]json.RawMessage {
	t.Helper()
	return siteWorld(t, tableSitePath, pairs...)
}

// cheatMark matches a test's mark of a face-turning move to write into the
// site's game: `    #cheat palm uses=3 skill=stealth`, the uses and the skill left
// out when there is no limit and for the default (sleight of hand).
var cheatMark = regexp.MustCompile(`(?m)^    #cheat ([a-z]+)(?: uses=(\d+))?(?: skill=([a-z-]+))?\n`)

// withCheatsWritten writes each marked face-turning move into the fixture's
// game as an author writes one (spelling page, section 4): the move in the
// step's list, the score that counts its uses, and the move itself, which asks
// its skill and pays one use. The game's other places are the fixture's own. A
// site with no mark is the game written without a palm, as it is.
func withCheatsWritten(t *testing.T, text string) string {
	t.Helper()
	for _, m := range cheatMark.FindAllStringSubmatch(text, -1) {
		name, uses, skill := m[1], m[2], m[3]
		if skill == "" {
			skill = "sleight-of-hand"
		}
		list := regexp.MustCompile(`(moves: \[roll, show, keep, watch[a-z, ]*)\]`)
		require.Regexp(t, list, text)
		text = list.ReplaceAllString(text, "${1}, "+name+"]")
		move := "      " + name + ":\n        when:\n          - { place: cup, empty: false }\n"
		if uses != "" {
			const watchScore = "      watch:     { perPlayer: true, perHand: true }\n"
			require.Contains(t, text, watchScore)
			text = strings.Replace(text, watchScore, watchScore+"      "+name+"-uses: { perPlayer: true, perHand: true, start: "+uses+" }\n", 1)
			move += "          - { score: " + name + "-uses, reaches: 1 }\n"
		}
		move += "        does: { turn: cup, pick: any }\n        asks: { skill: " + skill + " }\n"
		if uses != "" {
			move += "        pays: { " + name + "-uses: 1 }\n"
		}
		const watchMove = "      watch:\n        oncePerHand: true\n        asks: { skill: perception }\n        sets: watch\n"
		require.Contains(t, text, watchMove)
		text = strings.Replace(text, watchMove, watchMove+move, 1)
	}

	return cheatMark.ReplaceAllString(text, "")
}

// launchTableScene launches the site (with its replacements) for alice and
// bob; bobCoins is bob's wallet in copper.
func launchTableScene(t *testing.T, bobCoins int, pairs ...string) (*tableScene, error) {
	t.Helper()
	return launchTableSceneEdited(t, bobCoins, nil, pairs...)
}

// launchTableSceneEdited is launchTableScene with a last look at the compiled
// site before it launches.
func launchTableSceneEdited(
	t *testing.T, bobCoins int, edit func(*dungeonspec.Compiled), pairs ...string,
) (*tableScene, error) {
	t.Helper()
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{}, now: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}
	alice, bob := talkingFighter("alice"), talkingFighter("bob")
	alice.Wallet = currency.FromCopper(100)
	bob.Wallet = currency.FromCopper(bobCoins)
	s.chars = newFakeCharacters(alice, bob)
	s.manager()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t, pairs...)))
	require.NoError(t, err)
	if edit != nil {
		edit(&compiled)
	}
	_, err = hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: withWorld(&compiled, tableWorld(t, pairs...)), Party: []string{"alice", "bob"},
	})
	return s, err
}

func newTableScene(t *testing.T) *tableScene {
	t.Helper()
	s, err := launchTableScene(t, 100)
	require.NoError(t, err)
	return s
}

// script sets the faces the next rolls hand out, after the launch.
func (s *tableScene) script(rolls ...int) { s.dice.rolls, s.dice.next = rolls, 0 }

// manager builds the host over the scene's stores: called again, it is a restart.
func (s *tableScene) manager() {
	var err error
	var acts session.ActStream = session.DiscardActs{}
	if s.live != nil {
		acts = s.live
	}
	s.mgr, err = newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(acts), Seats: newFakeSeats(), Logger: s.logger,
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: s.turnDriver(), Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(s.t, err)
}

func (s *tableScene) sitting() tableplay.SittingData { return s.sess.byID["sess"].Tables[0] }

func (s *tableScene) coins(member string) int {
	record, err := s.chars.GetCharacter(context.Background(), member)
	require.NoError(s.t, err)
	return record.Wallet.Copper
}

func (s *tableScene) coinsOf() map[string]int {
	out := map[string]int{}
	for id := range s.chars.byID {
		out[id] = s.coins(id)
	}

	return out
}

func (s *tableScene) rawMove(member string, kind session.TableMoveKind, picks ...int) (*session.TableMoveOutput, error) {
	return s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: member, Table: messHall, Kind: kind, Picks: picks, At: s.now,
	})
}

// rollAndShow is a roll and its show: the game of the small site has no beat,
// so a show is accepted at once, at the same time.
func (s *tableScene) rollAndShow(member string) {
	s.t.Helper()
	s.move(member, session.TableMoveRoll)
	s.move(member, session.TableMoveShow)
}

// expectation runs the tableplay verb a move names on the sitting before it,
// replaying the faces the session rolled.
func (s *tableScene) expectation(
	before tableplay.SittingData, doors *expectDoor, faces []int, member string, kind session.TableMoveKind, picks []int,
) (tableplay.SittingData, []tableplay.Step) {
	ctx, roller, door := context.Background(), &replay{faces: faces}, doors
	switch kind {
	case session.TableMoveSit:
		o, err := tableplay.Sit(ctx, &tableplay.SitInput{Data: before, Member: member, Host: door})
		require.NoError(s.t, err)
		return o.Data, o.Steps
	case session.TableMoveLeave:
		o, err := tableplay.Leave(ctx, &tableplay.LeaveInput{Data: before, Member: member, Roller: roller, At: s.now, Host: door})
		require.NoError(s.t, err)
		return o.Data, o.Steps
	case session.TableMoveDeal:
		o, err := tableplay.Deal(ctx, &tableplay.DealInput{Data: before, Member: member, Roller: roller, At: s.now, Host: door})
		require.NoError(s.t, err)
		return o.Data, o.Steps
	case session.TableMoveRoll:
		o, err := tableplay.Roll(ctx, &tableplay.RollInput{Data: before, Member: member, Roller: roller, At: s.now, Host: door})
		require.NoError(s.t, err)
		return o.Data, o.Steps
	case session.TableMoveShow:
		o, err := tableplay.Show(ctx, &tableplay.ShowInput{Data: before, Member: member, At: s.now, Host: door})
		require.NoError(s.t, err)
		return o.Data, o.Steps
	case session.TableMoveKeep:
		o, err := tableplay.Keep(ctx, &tableplay.KeepInput{Data: before, Member: member, Picks: picks, Roller: roller, At: s.now, Host: door})
		require.NoError(s.t, err)
		return o.Data, o.Steps
	case session.TableMovePlayOn:
		o, err := tableplay.PlayOn(ctx, &tableplay.PlayOnInput{Data: before, Member: member, Roller: roller, At: s.now, Host: door})
		require.NoError(s.t, err)
		return o.Data, o.Steps
	}
	s.t.Fatalf("no expectation for %q", kind)
	return tableplay.SittingData{}, nil
}

// move makes a move and checks the stored sitting equals its expectation. It
// answers the steps the expectation reports.
func (s *tableScene) move(member string, kind session.TableMoveKind, picks ...int) []tableplay.Step {
	steps, _ := s.moveTold(member, kind, picks...)
	return steps
}

// moveTold is move, and the acts the move must tell.
func (s *tableScene) moveTold(
	member string, kind session.TableMoveKind, picks ...int,
) ([]tableplay.Step, []session.TableStepAct) {
	s.t.Helper()
	before, doors := s.sitting(), s.expectDoor()
	s.dice.mark()
	out, err := s.rawMove(member, kind, picks...)
	require.NoError(s.t, err)
	want, steps := s.expectation(before, doors, s.dice.log, member, kind, picks)
	// A machined guard whose roll waits under his cup has been told his turn by
	// the verb that passed it to him, and what his machine does with it (a watch
	// he makes) is in the sitting until the hand ends, where the replay without
	// a teller has none: the replay is compared once the table has played on.
	if !s.machined || !s.guardWaits() {
		require.Equal(s.t, asJSON(s.t, want), asJSON(s.t, s.sitting()), "the stored sitting is what tableplay made")
	}
	require.Equal(s.t, s.viewFor(member), out.Table, "the mover gets the table as the mover sees it")
	acts := actsFor(messHall, member, steps)
	if kind == session.TableMoveDeal || kind == session.TableMoveKeep || kind == session.TableMoveLeave {
		more, moreActs := s.playTheTableOn()
		steps, acts = append(steps, more...), append(acts, moreActs...)
	}

	return steps, acts
}

// guardWaits is whether a seated player is offered the nudge: a guard's roll is
// under his cup.
func (s *tableScene) guardWaits() bool {
	s.t.Helper()
	for _, seat := range s.sitting().Seats {
		view, err := tableplay.ViewFor(s.sitting(), string(seat), session.ReadHostForTest())
		require.NoError(s.t, err)
		for _, move := range view.Offered {
			if move.Name == string(session.TableMovePlayOn) {
				return true
			}
		}
	}

	return false
}

// playTheTableOn plays the table on: while a seated player is offered the
// nudge, that player sends it at the instant it is offered for (never before
// the scene's own time), and each nudge is checked against tableplay.PlayOn as
// every verb is. It answers the steps and acts of every nudge, in order. The
// scene's clock is as it was.
func (s *tableScene) playTheTableOn() ([]tableplay.Step, []session.TableStepAct) {
	s.t.Helper()
	var steps []tableplay.Step
	var acts []session.TableStepAct
	for range 20 {
		nudger, at := "", s.now
		for _, seat := range s.sitting().Seats {
			view, err := tableplay.ViewFor(s.sitting(), string(seat), session.ReadHostForTest())
			require.NoError(s.t, err)
			for _, move := range view.Offered {
				if move.Name == string(session.TableMovePlayOn) && nudger == "" {
					nudger = string(seat)
					if move.NotBefore.After(at) {
						at = move.NotBefore
					}
				}
			}
		}
		if nudger == "" {
			return steps, acts
		}
		before, doors, now := s.sitting(), s.expectDoor(), s.now
		s.dice.mark()
		s.now = at
		out, err := s.rawMove(nudger, session.TableMovePlayOn)
		require.NoError(s.t, err)
		s.lastNudge = out
		s.now = now
		require.Equal(s.t, s.viewFor(nudger), out.Table, "the nudger gets the table as the nudger sees it")
		if s.machined {
			continue
		}
		s.now = at
		want, more := s.expectation(before, doors, s.dice.log, nudger, session.TableMovePlayOn, nil)
		s.now = now
		require.Equal(s.t, asJSON(s.t, want), asJSON(s.t, s.sitting()), "the stored sitting is what tableplay made")
		steps, acts = append(steps, more...), append(acts, actsFor(messHall, nudger, more)...)
	}
	s.t.Fatalf("the table never stopped waiting for the nudge")

	return nil, nil
}

// told is a move's expected acts, the move itself made and checked.
func (s *tableScene) told(member string, kind session.TableMoveKind, picks ...int) []session.TableStepAct {
	_, acts := s.moveTold(member, kind, picks...)
	return acts
}

// toldTo is the acts a member hears: a step naming no one is for the whole
// table, and one naming seats is for those seats alone.
func toldTo(acts []session.TableStepAct, member string) []session.TableStepAct {
	var out []session.TableStepAct
	for _, act := range acts {
		if len(act.Step.Told) == 0 || slices.Contains(act.Step.Told, member) {
			out = append(out, act)
		}
	}
	return out
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return string(raw)
}

// tableActs is the TableStepAct bodies a member has been told, in order.
func tableActs(t *testing.T, mgr *session.Manager, member string) []session.TableStepAct {
	t.Helper()
	var out []session.TableStepAct
	for _, act := range actsOf(t, mgr, member, "").Acts {
		if body, ok := act.Body.(session.TableStepAct); ok {
			out = append(out, body)
		}
	}
	return out
}

func actsFor(table string, mover string, steps []tableplay.Step) []session.TableStepAct {
	var out []session.TableStepAct
	for _, step := range steps {
		by := step.Seat
		if by == "" {
			by = mover
		}
		out = append(out, session.TableStepAct{
			By: session.Party{Kind: session.PartyMember, ID: by}, Table: table, Step: step,
		})
	}
	return out
}

// the hand script: guard-1, guard-2, alice, bob.
func handScript() []int {
	return []int{1, 1, 1, 1, 1, 3, 1, 3, 1, 3, 3, 3, 3, 3, 3, 6, 6, 6, 6, 6}
}

func TestLaunchHoldsTheTables(t *testing.T) {
	s := newTableScene(t)
	tables := s.sess.byID["sess"].Tables
	require.Len(t, tables, 2)
	require.Equal(t, "far-table", tables[1].Settings.ID)

	settings := tables[0].Settings
	require.Equal(t, messHall, settings.ID)
	require.Equal(t, "The mess hall table", settings.Name)
	require.Equal(t, currency.FromCopper(20), settings.Stake)
	require.Equal(t, []tableplay.GuardSeat{
		{Member: "guard-1", Purse: currency.FromCopper(300)},
		{Member: "guard-2", Purse: currency.FromCopper(300)},
	}, settings.Seats)
	// The game is the written game, saved in the form the table plays it from, with
	// what its cup rules read off it.
	require.NotNil(t, settings.Game.Authored)
	// What only the written game holds: the die's faces with their values (a 3 is
	// worth nothing), and the keep move that sends the rest back to the pile.
	require.Len(t, settings.Game.Authored.Pieces.Sources, 1)
	var values []int
	for _, face := range settings.Game.Authored.Pieces.Sources[0].Faces {
		values = append(values, face.Value)
	}
	require.Equal(t, []int{1, 2, 0, 4, 5, 6}, values)
	require.Equal(t, "unrolled", settings.Game.Authored.Verbs[2].Rest, "the keep's rest goes back to the pile")
	require.Equal(t, "ladys-favor", settings.Game.ID)
	require.Equal(t, "Lady's Favor", settings.Game.Name)
	require.Equal(t, []string{"Wish", "Wager", "Leap", "Favor", "Fortune"}, settings.Game.Slots)
	view, err := tableplay.ViewOf(tables[0], session.ReadHostForTest())
	require.NoError(t, err)
	require.Equal(t, &tableplay.GameFacts{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, LowWins: true}, view.Facts,
		"the view carries the game's dice, derived once by the table")
	require.Equal(t, map[string]int{"guard-1": 300, "guard-2": 300}, s.purses())
	require.Equal(t, "guard-1", string(tables[0].Button))

	out, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	// Alice sees the mess hall's guards and not the far table's, which stands
	// out of her sight: she reads the one table (rpg-project#1544).
	require.Len(t, out.Tables, 1)
	require.Equal(t, s.viewFor("alice"), out.Tables[0])
}

func TestLaunchRefusesCoinsItCannotRead(t *testing.T) {
	s, err := launchTableScene(t, 100, `stake: "2 sp"`, `stake: "2 zz"`)
	require.ErrorIs(t, err, session.ErrUnknownContent)
	require.Contains(t, err.Error(), messHall)
	require.Empty(t, s.sess.byID)
}

func TestSitNeedsAGuardInReach(t *testing.T) {
	s := newTableScene(t)
	_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: "far-table", Kind: session.TableMoveSit,
	})
	// The far table's guard stands out of alice's sight, so for her the table
	// is not there (rpg-project#1544); "too far" is told only to a member who
	// sees a seat (TestSitNeedsSightOfASeatAndReach).
	require.ErrorIs(t, err, session.ErrNoTable)
	require.Empty(t, s.sess.byID["sess"].Tables[1].Seats[1:], "the far table is unchanged")

	s.move("alice", session.TableMoveSit)
	seats := s.sitting().Seats
	ids := make([]string, 0, len(seats))
	for _, seat := range seats {
		ids = append(ids, string(seat))
	}
	require.Equal(t, []string{"guard-1", "guard-2", "alice"}, ids)
}

func TestAHandIsPlayedForCoins(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	var told []session.TableStepAct
	var last []tableplay.Step
	told = append(told, s.told("alice", session.TableMoveSit)...)
	told = append(told, s.told("bob", session.TableMoveSit)...)
	require.Equal(t, map[string]int{"alice": 100, "bob": 100}, s.coinsOf())
	told = append(told, s.told("alice", session.TableMoveDeal)...)
	require.Equal(t, map[string]int{"alice": 80, "bob": 80}, s.coinsOf())
	told = append(told, s.told("alice", session.TableMoveRoll)...)
	told = append(told, s.told("alice", session.TableMoveShow)...)
	told = append(told, s.told("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)...)
	told = append(told, s.told("bob", session.TableMoveRoll)...)
	told = append(told, s.told("bob", session.TableMoveShow)...)
	var lastTold []session.TableStepAct
	last, lastTold = s.moveTold("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	told = append(told, lastTold...)

	require.Equal(t, map[string]int{"alice": 160, "bob": 80}, s.coinsOf())
	kinds := make([]tableplay.StepKind, 0, len(last))
	for _, step := range last {
		kinds = append(kinds, step.Kind)
	}
	require.Equal(t, []tableplay.StepKind{
		tableplay.StepKept, tableplay.StepPaid, tableplay.StepSettled, tableplay.StepButton,
	}, kinds)
	require.Equal(t, "bob", last[0].Seat)
	require.True(t, last[0].Done)
	require.Equal(t, 30, last[0].Total)
	require.Equal(t, "alice", last[1].Seat)
	require.Equal(t, 80, last[1].Amount)

	final := s.sitting()
	require.Nil(t, mustView(t, final).Hand)
	require.Equal(t, 1, final.Hands)
	require.Equal(t, map[string]int{"guard-1": 280, "guard-2": 280}, s.purses())
	require.Equal(t, "guard-2", string(final.Button))

	for _, member := range []string{"alice", "bob"} {
		require.Equal(t, asJSON(t, toldTo(told, member)), asJSON(t, tableActs(t, s.mgr, member)),
			"%s is told the steps meant for them, in order", member)
	}
}

func TestAPlayerWhoCannotCoverIsNotDealtIn(t *testing.T) {
	s, err := launchTableScene(t, 10)
	require.NoError(t, err)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)

	hand := mustView(t, s.sitting()).Hand
	require.NotNil(t, hand)
	seats := make([]string, 0, len(hand.Seats))
	for _, seat := range hand.Seats {
		seats = append(seats, string(seat.Member))
	}
	require.Equal(t, []string{"guard-1", "guard-2", "alice"}, seats)
	require.Equal(t, 10, s.coins("bob"))
	require.Equal(t, 80, s.coins("alice"))
}

func TestNoSuchTable(t *testing.T) {
	s := newTableScene(t)
	for _, id := range []string{"no-such-table", ""} {
		_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
			Session: "sess", Member: "alice", Table: id, Kind: session.TableMoveSit,
		})
		require.ErrorIs(t, err, session.ErrNoTable)
	}
}

func TestNotYourTurn(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	before, told, saves := asJSON(t, s.sitting()), len(actsOf(t, s.mgr, "bob", "").Acts), s.sess.saves
	s.dice.mark()

	_, err := s.rawMove("bob", session.TableMoveRoll)
	requireTableWords(t, err, session.ErrNotYourTurn)
	require.Equal(t, before, asJSON(t, s.sitting()))
	require.Empty(t, s.dice.log, "a refused move rolls nothing")
	require.Len(t, actsOf(t, s.mgr, "bob", "").Acts, told, "a refused move records nothing")
	require.Equal(t, saves, s.sess.saves, "a refused move saves nothing")
}

func TestAHandContinuesAfterARestart(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	s.manager()
	s.rollAndShow("alice")
	s.move("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.Equal(t, map[string]int{"alice": 80, "bob": 80}, s.coinsOf())
}

func TestLeavingTheRunLeavesTheTable(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)

	before, doors := s.sitting(), s.expectDoor()
	s.dice.mark()
	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	require.NoError(t, err)
	want, steps := s.expectation(before, doors, s.dice.log, "alice", session.TableMoveLeave, nil)
	require.Equal(t, asJSON(t, want), asJSON(t, s.sitting()))
	for _, seat := range s.sitting().Seats {
		require.NotEqual(t, "alice", string(seat))
	}
	kinds := make([]tableplay.StepKind, 0, len(steps))
	for _, step := range steps {
		kinds = append(kinds, step.Kind)
	}
	require.Equal(t, []tableplay.StepKind{tableplay.StepFolded, tableplay.StepTurn, tableplay.StepLeft}, kinds[:3])

	told := tableActs(t, s.mgr, "bob")
	require.GreaterOrEqual(t, len(told), len(steps))
	require.Equal(t, asJSON(t, actsFor(messHall, "alice", steps)), asJSON(t, told[len(told)-len(steps):]))

	// End closes the run: nobody is left seated.
	s2 := newTableScene(t)
	s2.move("alice", session.TableMoveSit)
	s2.move("bob", session.TableMoveSit)
	_, err = s2.mgr.End(context.Background(), &session.EndInput{Session: "sess", Ending: session.EndingWithdrawn})
	require.NoError(t, err)
	for _, seat := range s2.sitting().Seats {
		require.NotContains(t, []string{"alice", "bob"}, string(seat))
	}
}

// requireTableWords checks a refusal reaches the host as the session's word
// only: no inner sentinel is reachable through it.
func requireTableWords(t *testing.T, err error, want error) {
	t.Helper()
	require.ErrorIs(t, err, want)
	for _, module := range innerSentinels {
		for name, inner := range module {
			require.NotErrorIs(t, err, inner, "a host can reach %s through this refusal", name)
		}
	}
}

func TestTableMoveIsRefusedInOurWords(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: "no-such-table", Kind: session.TableMoveSit,
	})
	requireTableWords(t, err, session.ErrNoTable)

	s.move("alice", session.TableMoveSit)
	_, err = s.rawMove("alice", session.TableMoveSit)
	requireTableWords(t, err, session.ErrAlreadyAtTable)

	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	_, err = s.rawMove("bob", session.TableMoveRoll)
	requireTableWords(t, err, session.ErrNotYourTurn)
}

func (s *tableScene) turnDriver() session.TurnDriver {
	if s.driver == nil {
		return session.Pass{}
	}

	return s.driver
}

// mustView is the whole-truth view of a saved sitting, for a test that reads
// the hand or the carry the saved data no longer holds as its own fields.
func mustView(t testing.TB, d tableplay.SittingData) tableplay.View {
	t.Helper()
	view, err := tableplay.ViewOf(d, session.ReadHostForTest())
	require.NoError(t, err)

	return view
}
