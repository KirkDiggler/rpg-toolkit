// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// The cheat fixtures are test copies of the small site: a game that defines
// one cheat, and a table that allows it. No authored site names a cheat, an
// allowed list or a sharing word.
const (
	cheatGame  = "    tie: split\n"
	cheatGames = "    tie: split\n    #cheat palm\n" // the game writes a palm: a move that turns a face
	cheatStake = "    stake: \"2 sp\"\n"
	cheatTable = "    stake: \"2 sp\"\n" // a table plays its game as written: it lists no cheat
	ownTable   = "    stake: \"2 sp\"\n    sharing: own\n"
	siteKey    = "key: table-games-site\n"
	ownParty   = "key: table-games-site\nparty: { sharing: own }\n"
)

// cheatSite launches the cheat site for alice, bob and carol.
func cheatSite(t *testing.T, tableLines string, pairs ...string) *tableScene {
	t.Helper()
	all := append([]string{cheatGame, cheatGames, cheatStake, tableLines}, pairs...)
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{},
		now: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC), driver: driverOf(pairs)}
	people := []string{"alice", "bob", "carol"}
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(100)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t, all...)))
	require.NoError(t, err)
	_, err = hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: withWorld(&compiled, tableWorld(t, all...)), Party: people,
	})
	require.NoError(t, err)

	return s
}

// recordSteps is every table step the run's record holds, whoever was told:
// the GM's read.
func recordSteps(t *testing.T, s *tableScene) []tableplay.Step {
	t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	var out []tableplay.Step
	for _, entry := range all.Entries {
		var beat struct {
			Beat string          `json:"beat"`
			Data json.RawMessage `json:"data"`
		}
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat.Beat != encounter.BeatTableStep {
			continue
		}
		var step tableplay.Step
		require.NoError(t, json.Unmarshal(beat.Data, &step))
		out = append(out, step)
	}

	return out
}

// kindsOf is the kinds of table acts a member holds, in order.
func kindsOf(t *testing.T, s *tableScene, member string) []tableplay.StepKind {
	t.Helper()
	var out []tableplay.StepKind
	for _, act := range tableActs(t, s.mgr, member) {
		out = append(out, act.Step.Kind)
	}

	return out
}

// actOf is the first act of a kind a member holds.
func actOf(t *testing.T, s *tableScene, member string, kind tableplay.StepKind) (session.TableStepAct, bool) {
	t.Helper()
	for _, act := range tableActs(t, s.mgr, member) {
		if act.Step.Kind == kind {
			return act, true
		}
	}

	return session.TableStepAct{}, false
}

// aHand deals alice, bob and carol a hand on a site, alice's roll under the
// cup. The dice after the guards' and alice's are the d20s the test names, in
// the order the moves ask for them.
func aHand(t *testing.T, tableLines string, d20s []int, pairs ...string) *tableScene {
	t.Helper()
	s := cheatSite(t, tableLines, pairs...)
	script := append(append([]int{}, handScript()[:10]...), 3, 3, 3, 3, 3)
	s.script(append(script, d20s...)...)
	for _, who := range []string{"alice", "bob", "carol"} {
		s.move(who, session.TableMoveSit)
	}
	s.move("alice", session.TableMoveDeal)
	s.move("alice", session.TableMoveRoll)

	return s
}

func (s *tableScene) watch(member string) (*session.TableMoveOutput, error) {
	return s.rawMove(member, session.TableMoveWatch)
}

func (s *tableScene) turn(member string, index, face int) (*session.TableMoveOutput, error) {
	return s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: member, Table: messHall, Kind: session.TableMoveTurn, Index: index, Face: face, At: s.now,
	})
}

// bobWatchesAliceTurns is the hand the tests share: bob watches (a 20, so a
// score of 21), then alice turns her first die to a 5 with a cheat roll of
// cheat (plus 2). Guards stand at 9 and carol at 11.
func bobWatchesAliceTurns(t *testing.T, tableLines string, cheat int, pairs ...string) *tableScene {
	t.Helper()
	s := aHand(t, tableLines, []int{20, cheat}, pairs...)
	_, err := s.watch("bob")
	require.NoError(t, err)
	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err)

	return s
}

func TestWatchIsToldToTheWatcherOnly(t *testing.T) {
	s := aHand(t, cheatTable, []int{20})
	_, err := s.watch("bob")
	require.NoError(t, err)

	watched, ok := actOf(t, s, "bob", tableplay.StepWatched)
	require.True(t, ok, "the watcher is told her watch")
	require.Equal(t, 21, watched.Step.Total)
	require.NotContains(t, kindsOf(t, s, "alice"), tableplay.StepWatched)
	require.NotContains(t, kindsOf(t, s, "carol"), tableplay.StepWatched)
	require.Contains(t, kindsOf(t, s, "carol"), tableplay.StepCupped, "the others hold the table's public steps")
}

func TestTurnedReachesOnlyTheTurner(t *testing.T) {
	s := bobWatchesAliceTurns(t, cheatTable, 10)
	turned, ok := actOf(t, s, "alice", tableplay.StepTurned)
	require.True(t, ok, "the turner is told her turn")
	require.Equal(t, 3, turned.Step.From)
	require.Equal(t, 5, turned.Step.To)
	_, err := s.rawMove("alice", session.TableMoveShow)
	require.NoError(t, err)

	for _, other := range []string{"bob", "carol"} {
		// the guards' rolls go under the cup and are shown too (rulebooks/dnd5e
		// v0.283): alice's is the one shown by alice.
		var shown session.TableStepAct
		var ok bool
		for _, act := range tableActs(t, s.mgr, other) {
			if act.Step.Kind == tableplay.StepShown && act.Step.Seat == "alice" {
				shown, ok = act, true
			}
		}
		require.True(t, ok, "%s is shown the roll", other)
		require.Equal(t, 5, shown.Step.Faces[0], "the table sees the turned face")
		require.NotContains(t, kindsOf(t, s, other), tableplay.StepTurned)
		for _, act := range tableActs(t, s.mgr, other) {
			require.NotEqual(t, tableplay.StepTurned, act.Step.Kind)
			require.Zero(t, act.Step.From, "nothing says a die was turned")
		}
	}
}

func TestComparedReachesNoStory(t *testing.T) {
	s := bobWatchesAliceTurns(t, cheatTable, 10)
	var compared *tableplay.Step
	for _, step := range recordSteps(t, s) {
		if step.Kind == tableplay.StepCompared {
			compared = &step
		}
	}
	require.NotNil(t, compared, "the record holds the compare")
	require.Equal(t, []string{"bob"}, compared.Beaten)
	require.Equal(t, 12, compared.Total)
	for _, who := range []string{"alice", "bob", "carol"} {
		require.NotContains(t, kindsOf(t, s, who), tableplay.StepCompared, "%s's story holds no compare", who)
	}
}

func TestSpottedReachesTheSpotterOnly(t *testing.T) {
	s := bobWatchesAliceTurns(t, cheatTable, 10, siteKey, ownParty)
	spotted, ok := actOf(t, s, "bob", tableplay.StepSpotted)
	require.True(t, ok, "the seat that beat the cheat is told")
	require.Equal(t, "alice", spotted.Step.Seat, "who turned")
	require.Equal(t, "bob", spotted.Step.Spotter)
	require.NotContains(t, kindsOf(t, s, "alice"), tableplay.StepSpotted, "the turner is not told who caught them")
	require.NotContains(t, kindsOf(t, s, "carol"), tableplay.StepSpotted, "a seat that did not beat it is not told")
}

func TestAGuardThatBeatTheCheatIsRecordedAndNotTold(t *testing.T) {
	s := bobWatchesAliceTurns(t, cheatTable, 2, siteKey, ownParty)
	var compared tableplay.Step
	for _, step := range recordSteps(t, s) {
		if step.Kind == tableplay.StepCompared {
			compared = step
		}
	}
	require.Contains(t, compared.Beaten, "guard-1", "the compare records the guard beating it")
	for _, who := range []string{"alice", "bob", "carol"} {
		for _, act := range tableActs(t, s.mgr, who) {
			if act.Step.Kind == tableplay.StepSpotted {
				require.NotEqual(t, "guard-1", act.Step.Spotter)
				require.NotEqual(t, "guard-2", act.Step.Spotter)
			}
		}
	}
}

func TestAtSharedViewAFriendIsShownASpottedStep(t *testing.T) {
	s := bobWatchesAliceTurns(t, cheatTable, 10)
	_, mine := actOf(t, s, "bob", tableplay.StepSpotted)
	require.True(t, mine, "the spotter holds it")
	friend, ok := actOf(t, s, "carol", tableplay.StepSpotted)
	require.True(t, ok, "the table's sharing is unwritten: bob's friend is shown it")
	require.Equal(t, "bob", friend.Step.Spotter)
	require.NotContains(t, kindsOf(t, s, "alice"), tableplay.StepSpotted,
		"the one caught is never told who caught them, though she is bob's friend too")
}

func TestTableSharingOwnKeepsASpottedStepFromFriends(t *testing.T) {
	s := bobWatchesAliceTurns(t, ownTable, 10)
	_, mine := actOf(t, s, "bob", tableplay.StepSpotted)
	require.True(t, mine, "the spotter holds it")
	require.NotContains(t, kindsOf(t, s, "carol"), tableplay.StepSpotted, "at own, the third friend is not shown it either")
	require.NotContains(t, kindsOf(t, s, "alice"), tableplay.StepSpotted)
}

// TestTheCupAndTheTurnAreNeverSharedUnderEitherSetting: the roller holds her
// rolled step; the friend at shared view then holds the public shown step and
// never the roller's faces under the cup or the turn.
func TestTheCupAndTheTurnAreNeverSharedUnderEitherSetting(t *testing.T) {
	for _, tableLines := range []string{cheatTable, ownTable} {
		s := bobWatchesAliceTurns(t, tableLines, 10)
		_, err := s.rawMove("alice", session.TableMoveShow)
		require.NoError(t, err)

		require.Contains(t, kindsOf(t, s, "alice"), tableplay.StepRolled, "the roller holds her rolled step")
		require.Contains(t, kindsOf(t, s, "carol"), tableplay.StepShown, "the friend holds the public shown step")
		require.NotContains(t, kindsOf(t, s, "carol"), tableplay.StepTurned)
		for _, act := range tableActs(t, s.mgr, "carol") {
			require.False(t, act.Step.Kind == tableplay.StepRolled && act.Step.Seat == "alice", "never the roller's rolled step")
		}
	}
}

func TestAWatchAndATurnAreRefusedInWords(t *testing.T) {
	s := aHand(t, cheatTable, []int{20})
	_, err := s.watch("bob")
	require.NoError(t, err)
	before := asJSON(t, s.sitting())
	s.dice.mark()
	_, err = s.watch("bob")
	refusedWith(t, err, session.ErrAlreadyWatching,
		"table move: already watching this hand: You are already watching this hand.")
	require.Equal(t, before, asJSON(t, s.sitting()))
	require.Empty(t, s.dice.log, "a refused watch rolls nothing")
}

// withLimit writes the most times one seat may turn in a hand on the fixture's
// cheat: a test copy, never an authored site.
func withLimit(n int) []string {
	return []string{"    #cheat palm\n", fmt.Sprintf("    #cheat palm uses=%d\n", n)}
}

func TestATurnPastTheWrittenLimitIsRefusedInWords(t *testing.T) {
	s := aHand(t, cheatTable, []int{10}, withLimit(1)...)
	_, err := s.turn("alice", 0, 5)
	require.NoError(t, err)
	// Her cup is still up (a turn does not show), so only a second turn is refused.
	before := asJSON(t, s.sitting())
	s.dice.mark()
	_, err = s.turn("alice", 1, 5)
	refusedWith(t, err, session.ErrAlreadyTurned,
		"table move: already turned a die this hand: You have turned 1 die this hand, the most this table's game allows.")
	require.Equal(t, before, asJSON(t, s.sitting()))
	require.Empty(t, s.dice.log)
}

func TestATurnAtATableThatAllowsNoCheatIsRefusedInWords(t *testing.T) {
	// A table plays its game as written, so a table that allows no cheat plays a
	// game written without one: the mark that writes the palm is taken out.
	s := aHand(t, cheatStake, nil, "    #cheat palm\n", "")
	before := asJSON(t, s.sitting())
	s.dice.mark()
	_, err := s.turn("alice", 0, 5)
	refusedWith(t, err, session.ErrCheatNotAllowed,
		"table move: cheat not allowed at this table: This table does not allow that.")
	require.Equal(t, before, asJSON(t, s.sitting()))
	require.Empty(t, s.dice.log)
}

func TestASeatNotDealtInIsToldSoInWords(t *testing.T) {
	s := cheatSite(t, cheatTable)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	s.move("carol", session.TableMoveSit)

	_, err := s.watch("carol")
	refusedWith(t, err, session.ErrNotAtTable,
		"table move: not seated at this table: You were not dealt in to this hand, so you cannot do that.")
}

// TestTheMoveReturnIsTheMoversOwnForWatchAndTurn: the table a watch or a turn
// returns is the mover's view. Positive first: the turner's return holds her
// turned face; then bob's watch, made while her roll is under the cup, shows
// the cup and not the faces.
func TestTheMoveReturnIsTheMoversOwnForWatchAndTurn(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 10})
	seatOf := func(view tableplay.View, seat string) tableplay.HandSeatView {
		require.NotNil(t, view.Hand)
		for _, hs := range view.Hand.Seats {
			if hs.Member == seat {
				return hs
			}
		}
		t.Fatalf("no seat %s", seat)

		return tableplay.HandSeatView{}
	}
	watched, err := s.watch("bob")
	require.NoError(t, err)
	theirs := seatOf(watched.Table, "alice")
	require.True(t, theirs.UnderCup, "bob's watch shows her cup")
	require.Empty(t, theirs.Rolled, "and not her faces")

	turned, err := s.turn("alice", 0, 5)
	require.NoError(t, err)
	mine := seatOf(turned.Table, "alice")
	require.Equal(t, 5, mine.Rolled[0], "her own turn's return holds the turned face")
}

// TestNoStepViewShowsAnotherSeatsCup: every table act a member holds shows
// another seat's roll under the cup without its faces.
func TestNoStepViewShowsAnotherSeatsCup(t *testing.T) {
	s := bobWatchesAliceTurns(t, ownTable, 10)
	acts := tableActs(t, s.mgr, "alice")
	require.NotEmpty(t, acts, "precondition: the roller holds her own steps")
	for _, who := range []string{"bob", "carol"} {
		held := tableActs(t, s.mgr, who)
		require.NotEmpty(t, held)
		for _, act := range held {
			if act.Step.View.Hand == nil {
				continue
			}
			for _, hs := range act.Step.View.Hand.Seats {
				if hs.Member == "alice" && hs.UnderCup {
					require.Empty(t, hs.Rolled, "%s's %s step shows her cup, not her faces", who, act.Step.Kind)
				}
			}
		}
	}
}

func TestEveryRulebookSkillIsAllowedAsACheatsSkill(t *testing.T) {
	for _, skill := range skills.List() {
		t.Run(string(skill), func(t *testing.T) {
			source := tableSiteText(t, cheatGame, "    tie: split\n    #cheat palm skill="+string(skill)+"\n",
				cheatStake, cheatTable)
			_, err := dungeonspec.Load([]byte(source))
			require.NoError(t, err, "the compile refuses no skill the rulebook lists")
		})
	}
}

func TestTheBeatAndTheCheatsReachTheGameAtLaunch(t *testing.T) {
	s := cheatSite(t, cheatTable)
	sitting := s.sitting()
	view, err := tableplay.ViewOf(sitting, session.ReadHostForTest())
	require.NoError(t, err)
	require.Equal(t, []tableplay.TurnMove{{Name: "palm", Kind: "turn", Skill: "sleight-of-hand"}}, view.Cheats,
		"the table plays its game as written: its face-turning moves are the game's own")
	require.Empty(t, sitting.Settings.Sharing)
	require.Equal(t, "own", cheatSite(t, ownTable).sitting().Settings.Sharing)
}

// TestWatchingAndCheatingAtOnceIsAtDisadvantageInEitherOrder: after a watch
// then a turn the standing score is re-made worse, and after a turn then a
// watch the watch is made worse. Positive first: before the turn the watch
// holds no such source.
func TestWatchingAndCheatingAtOnceIsAtDisadvantageInEitherOrder(t *testing.T) {
	const source = "Watching and cheating at once"
	const ref = "dnd5e:rules:watching_and_cheating"

	// Watch, then turn: the cheat roll rolls two d20s and the watch gets one more.
	s := aHand(t, cheatTable, []int{15, 15, 4, 2})
	_, err := s.watch("alice")
	require.NoError(t, err)
	require.NotContains(t, string(s.sitting().WatchRolls["alice"]), source, "before the turn the watch is a single die")
	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err)
	require.Contains(t, string(s.sitting().WatchRolls["alice"]), source, "the standing score is re-made at disadvantage")
	require.Contains(t, string(s.sitting().WatchRolls["alice"]), ref, "with a real ref")
	turned, ok := actOf(t, s, "alice", tableplay.StepTurned)
	require.True(t, ok)
	require.Contains(t, string(turned.Step.Roll), source, "and the cheat roll names it")
	require.Contains(t, string(turned.Step.Roll), ref)

	// Turn, then watch: one cheat die, then the watch at disadvantage.
	s = aHand(t, cheatTable, []int{10, 15, 4})
	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err)
	_, err = s.watch("alice")
	require.NoError(t, err)
	require.Contains(t, string(s.sitting().WatchRolls["alice"]), source)
}

// TestNothingAnotherSeatCanSeeDiffersForATurn: a turn that nobody beats leaves
// every other seat's story as it was for a roll with no turn: the same acts,
// in the same order. The hidden steps are in the record, and no seat that was
// not told can read that they happened. Act ids are time-ordered ULIDs and an
// act carries no sequence number, so there is no count that moves.
func TestNothingAnotherSeatCanSeeDiffersForATurn(t *testing.T) {
	received := func(turn bool) map[string][]string {
		s := aHand(t, ownTable, []int{20}, siteKey, ownParty)
		if turn {
			_, err := s.turn("alice", 0, 3)
			require.NoError(t, err)
		}
		_, err := s.rawMove("alice", session.TableMoveShow)
		require.NoError(t, err)
		out := map[string][]string{}
		for _, who := range []string{"bob", "carol"} {
			for _, act := range actsOf(t, s.mgr, who, "").Acts {
				line := act.Verb + " " + fmt.Sprintf("%T", act.Body) + " " + act.Recipient
				if step, ok := act.Body.(session.TableStepAct); ok {
					line += " " + string(step.Step.Kind) + " " + step.Step.Seat
				}
				out[who] = append(out[who], line)
			}
		}
		if turn {
			steps := recordSteps(t, s)
			var kinds []tableplay.StepKind
			for _, step := range steps {
				kinds = append(kinds, step.Kind)
			}
			require.Contains(t, kinds, tableplay.StepTurned, "precondition: the turn happened and is in the record")
			require.Contains(t, kinds, tableplay.StepCompared)
		}

		return out
	}
	straight, turned := received(false), received(true)
	// Every view another seat is shown, with the turn made: no seat carries a flag.
	s := aHand(t, ownTable, []int{20}, siteKey, ownParty)
	_, err := s.turn("alice", 0, 3)
	require.NoError(t, err)
	require.True(t, ownSeat(t, everyViewOf(t, s, "alice")["the table read"].view, "alice").Turned, "the turner's own view says she turned")
	for _, who := range []string{"bob", "carol"} {
		for where, shown := range everyViewOf(t, s, who) {
			noFlagOnAnotherSeat(t, shown.view, shown.owner, who+"'s "+where)
		}
	}
	for _, who := range []string{"bob", "carol"} {
		require.NotEmpty(t, straight[who], "%s receives the roll's steps", who)
		require.Equal(t, straight[who], turned[who], "%s receives the same acts, in the same order, turn or no turn", who)
	}
}

// TestTheTurnerCannotTellACatchAtEitherSetting: what the turner receives for
// a turn that was caught equals what she receives for one that was not, at the
// party's default sharing and at own. Positive first: the spotter does hold
// the difference.
func TestTheTurnerCannotTellACatchAtEitherSetting(t *testing.T) {
	for name, setting := range map[string]struct {
		table string
		pairs []string
	}{
		"default": {cheatTable, nil},
		"own":     {ownTable, []string{siteKey, ownParty}},
	} {
		t.Run(name, func(t *testing.T) {
			received := func(cheat int) ([]string, *tableScene) {
				s := bobWatchesAliceTurns(t, setting.table, cheat, setting.pairs...)
				_, err := s.rawMove("alice", session.TableMoveShow)
				require.NoError(t, err)
				var out []string
				for _, act := range actsOf(t, s.mgr, "alice", "").Acts {
					line := act.Verb + " " + fmt.Sprintf("%T", act.Body)
					if step, ok := act.Body.(session.TableStepAct); ok {
						line += " " + string(step.Step.Kind) + " " + step.Step.Seat
					}
					out = append(out, line)
				}

				return out, s
			}
			caught, caughtScene := received(10)
			uncaught, uncaughtScene := received(20)
			for _, sc := range []*tableScene{caughtScene, uncaughtScene} {
				require.True(t, ownSeat(t, everyViewOf(t, sc, "alice")["the table read"].view, "alice").Turned, "the turner's own view says she turned")
				for where, shown := range everyViewOf(t, sc, "alice") {
					noFlagOnAnotherSeat(t, shown.view, shown.owner, "alice's "+where)
				}
			}
			require.Contains(t, kindsOf(t, caughtScene, "bob"), tableplay.StepSpotted, "the spotter holds the catch")
			require.NotContains(t, kindsOf(t, uncaughtScene, "bob"), tableplay.StepSpotted)
			require.NotEmpty(t, caught)
			require.Equal(t, uncaught, caught, "the turner receives the same acts, caught or not")
		})
	}
}

// TestTheTurnerAndAnotherSeatCannotTellACatch: with the table's sharing kept to
// the seat, the turner and a seat that did not spot receive the same acts for
// a turn that was caught as for one that was not. Positive first: the spotter
// does hold the difference.
func TestTheTurnerAndAnotherSeatCannotTellACatch(t *testing.T) {
	received := func(cheat int) (map[string][]string, *tableScene) {
		s := bobWatchesAliceTurns(t, ownTable, cheat, siteKey, ownParty)
		_, err := s.rawMove("alice", session.TableMoveShow)
		require.NoError(t, err)
		out := map[string][]string{}
		for _, who := range []string{"alice", "carol"} {
			for _, act := range actsOf(t, s.mgr, who, "").Acts {
				line := act.Verb + " " + fmt.Sprintf("%T", act.Body)
				if step, ok := act.Body.(session.TableStepAct); ok {
					line += " " + string(step.Step.Kind) + " " + step.Step.Seat
				}
				out[who] = append(out[who], line)
			}
		}

		return out, s
	}
	caught, caughtScene := received(10)
	uncaught, uncaughtScene := received(20)
	require.Contains(t, kindsOf(t, caughtScene, "bob"), tableplay.StepSpotted, "the spotter holds the catch")
	require.NotContains(t, kindsOf(t, uncaughtScene, "bob"), tableplay.StepSpotted, "and holds none when it was not caught")
	for _, who := range []string{"alice", "carol"} {
		require.NotEmpty(t, caught[who])
		require.Equal(t, uncaught[who], caught[who], "%s receives the same acts, caught or not", who)
	}
}

func TestAWatchedStepCarriesItsRoll(t *testing.T) {
	s := aHand(t, cheatTable, []int{20})
	_, err := s.watch("bob")
	require.NoError(t, err)

	watched, ok := actOf(t, s, "bob", tableplay.StepWatched)
	require.True(t, ok)
	require.NotNil(t, watched.Roll, "the watcher's own step carries the roll")
	require.Equal(t, 21, watched.Roll.Total)
	require.Contains(t, watched.Roll.Dice, 20, "the d20 the session's dice handed out")
	for _, act := range tableActs(t, s.mgr, "bob") {
		if act.Step.Kind != tableplay.StepWatched {
			require.Nil(t, act.Roll, "%s carries no roll", act.Step.Kind)
		}
	}
}

func TestATurnedStepCarriesTheCheatRoll(t *testing.T) {
	s := bobWatchesAliceTurns(t, ownTable, 10, siteKey, ownParty)
	turned, ok := actOf(t, s, "alice", tableplay.StepTurned)
	require.True(t, ok)
	require.NotNil(t, turned.Roll, "the turner's own step carries the cheat roll")
	require.Equal(t, 12, turned.Roll.Total)
	require.Contains(t, turned.Roll.Dice, 10)

	spotted, ok := actOf(t, s, "bob", tableplay.StepSpotted)
	require.True(t, ok)
	require.Nil(t, spotted.Roll, "a spotted step carries no roll")
}

// noFlagOnAnotherSeat requires that no hand seat but the viewer's own says it
// is watching or has turned.
func noFlagOnAnotherSeat(t *testing.T, view tableplay.View, viewer, where string) {
	t.Helper()
	if view.Hand == nil {
		return
	}
	for _, seat := range view.Hand.Seats {
		if seat.Member != viewer {
			require.False(t, seat.Watching, "%s: %s's watching shows in %s's view", where, seat.Member, viewer)
			require.False(t, seat.Turned, "%s: %s's turn shows in %s's view", where, seat.Member, viewer)
			require.Nil(t, seat.TurnsLeft, "%s: %s's turns left show in %s's view", where, seat.Member, viewer)
		}
	}
}

// ownSeat is the viewer's own seat in a view's hand.
func ownSeat(t *testing.T, view tableplay.View, viewer string) tableplay.HandSeatView {
	t.Helper()
	require.NotNil(t, view.Hand)
	for _, seat := range view.Hand.Seats {
		if seat.Member == viewer {
			return seat
		}
	}
	t.Fatalf("no seat %s", viewer)

	return tableplay.HandSeatView{}
}

// shownView is a table as a member is shown it. Its own seat is the member's:
// no view, a shared spotted step's included, carries another seat's flag.
type shownView struct {
	view  tableplay.View
	owner string
}

// everyViewOf is each place a member is shown a table: the table read, and
// every table act's view.
func everyViewOf(t *testing.T, s *tableScene, member string) map[string]shownView {
	t.Helper()
	out := map[string]shownView{}
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: member})
	require.NoError(t, err)
	out["the table read"] = shownView{view: read.Tables[0], owner: member}
	for i, act := range tableActs(t, s.mgr, member) {
		out[fmt.Sprintf("act %d (%s)", i, act.Step.Kind)] = shownView{view: act.Step.View, owner: member}
	}

	return out
}

// TestNoFlagOfAWatchOrATurnShowsOnAnotherSeat: a seat's watching and having
// turned show only on its own seat, in a table read, a move's return and every
// act. Positive first: the mover's own seat does say so.
func TestNoFlagOfAWatchOrATurnShowsOnAnotherSeat(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 10})
	watched, err := s.watch("bob")
	require.NoError(t, err)
	require.True(t, ownSeat(t, watched.Table, "bob").Watching, "bob's own return says he is watching")
	noFlagOnAnotherSeat(t, watched.Table, "bob", "bob's watch return")

	turned, err := s.turn("alice", 0, 5)
	require.NoError(t, err)
	require.True(t, ownSeat(t, turned.Table, "alice").Turned, "alice's own return says she turned")
	noFlagOnAnotherSeat(t, turned.Table, "alice", "alice's turn return")
	require.False(t, ownSeat(t, turned.Table, "alice").Watching)

	for _, who := range []string{"alice", "bob", "carol"} {
		views := everyViewOf(t, s, who)
		require.NotEmpty(t, views)
		for where, shown := range views {
			noFlagOnAnotherSeat(t, shown.view, shown.owner, who+"'s "+where)
		}
	}
	require.True(t, ownSeat(t, everyViewOf(t, s, "bob")["the table read"].view, "bob").Watching, "bob's own read says he watches")
	require.True(t, ownSeat(t, everyViewOf(t, s, "alice")["the table read"].view, "alice").Turned)
}

// TestASharedSpottedStepShowsNoFlagOnTheSpottersSeat: at default sharing a
// third friend is shown the spotter's spotted step. Positive first: she does
// receive it and it names the turner, and the spotter's own table read says
// he is watching; then the view in her act carries no flag on his seat.
func TestASharedSpottedStepShowsNoFlagOnTheSpottersSeat(t *testing.T) {
	s := bobWatchesAliceTurns(t, cheatTable, 10)
	friend, ok := actOf(t, s, "carol", tableplay.StepSpotted)
	require.True(t, ok, "the friend receives the spotted step")
	require.Equal(t, "alice", friend.Step.Seat, "and it names the turner")
	require.True(t, ownSeat(t, everyViewOf(t, s, "bob")["the table read"].view, "bob").Watching,
		"the spotter's own read says he is watching")

	require.NotNil(t, friend.Step.View.Hand)
	for _, seat := range friend.Step.View.Hand.Seats {
		require.False(t, seat.Watching, "no flag on %s's seat in the friend's act", seat.Member)
		require.False(t, seat.Turned, "no flag on %s's seat in the friend's act", seat.Member)
	}
}

// driverOf is the behaviour driver for a site that writes a machine, and none
// otherwise: the machine only wakes under the driver that reads it.
func driverOf(pairs []string) session.TurnDriver {
	for _, pair := range pairs {
		if strings.Contains(pair, "behaviorDefinitions:") {
			return session.Driver()
		}
	}

	return nil
}
