// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_guard_ways_test.go is THE SESSION TAKING WHAT TABLEPLAY AND THE
// ENCOUNTER NOW CARRY (rpg-project#1562, #1569): a game's authored ways, the
// numbers in the open at the table handed to a guard's machine, the Checker
// every verb that plays guards on takes, and every guard's roll under the cup.
// The small table site; the dice are the scene's all-ones except where a test
// scripts them (a guard's ask rolls one die, then his roll).

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	onlyThrees = "    ways:\n      only-threes: { keepFaces: [3] }\n"
	eyesWay    = "    ways:\n      eyes: { keep: careful }\n"
)

// A GAME'S AUTHORED WAYS reach the table: a guard whose machine says
// `play: only-threes` keeps the 3s he rolled and nothing else. Positive first:
// the same roll under best-two keeps three dice, so the count means something.
func TestAGuardKeepsByAWayTheGameDefines(t *testing.T) {
	roll := []int{3, 3, 1, 2, 5}
	best := deciderScene(t, routineYAML("plays", "{ play: best-two }"), "plays", "", nil)
	best.script(append([]int{1}, roll...)...)
	require.NoError(t, best.deal())
	require.Equal(t, 3, firstKept(t, best, "guard-1", 0), "precondition: best-two keeps the 3s and the 1")

	s := deciderSceneWithGame(t, routineYAML("plays", "{ play: only-threes }"), "plays", "", onlyThrees, nil)
	s.script(append([]int{1}, roll...)...)
	require.NoError(t, s.deal())
	require.Equal(t, 2, firstKept(t, s, "guard-1", 0), "only the two 3s")

	require.Contains(t, s.sitting().Settings.Game.Ways, tableplay.Way("only-threes"), "the table holds the game's way")
}

// EVERY FIELD OF A COMPILED WAY IS MAPPED OR JUSTIFIED: a field a later
// encounter adds fails here until the session carries it onto the table's own
// way, so it cannot be silently dropped.
func TestEveryFieldOfACompiledWayIsMapped(t *testing.T) {
	mapped := map[string]string{"Keep": "Keep", "KeepFaces": "KeepFaces"}
	// justified is the fields the session knows it does not carry yet, each with why.
	justified := map[string]string{}
	typ := reflect.TypeOf(dungeonspec.CompiledWay{})
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		_, isMapped := mapped[name]
		_, isJustified := justified[name]
		require.True(t, isMapped || isJustified, "the compiled way's field %s is neither mapped onto the table's way nor justified: carry it in tableWaysOf", name)
	}
	way := reflect.TypeOf(tableplay.WayDef{})
	for _, to := range mapped {
		_, ok := way.FieldByName(to)
		require.True(t, ok, "tableplay.WayDef has %s", to)
	}
	// and a way with every mapped field set arrives with every one.
	s := deciderSceneWithGame(t, routineYAML("plays", "{ play: only-threes }"), "plays", "",
		onlyThrees+"      steady: { keep: careful }\n", nil)
	ways := s.sitting().Settings.Game.Ways
	require.Equal(t, tableplay.WayDef{KeepFaces: []int{3}}, ways["only-threes"])
	require.Equal(t, tableplay.WayDef{Keep: tableplay.WayCareful}, ways["steady"])
}

// potRows plays reckless once the pot is at least n, careful below it.
func potRows(n int) string {
	return "{ when: [{ number: { name: pot, at_least: " + itoa(n) + " } }], play: reckless }, " +
		"{ when: [{ not: { number: { name: pot, at_least: " + itoa(n) + " } } }], play: careful }"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	out := ""
	for ; n > 0; n /= 10 {
		out = string(rune('0'+n%10)) + out
	}

	return out
}

// dealWith sits the members given and has alice deal.
func (s *tableScene) dealWith(members ...string) error {
	s.t.Helper()
	for _, who := range members {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(s.t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)

	return err
}

// THE NUMBERS REACH THE GUARD'S MACHINE: a guard whose rows say `number: pot
// at_least 100` plays careful on the pot of two players and two guards (4 x 20
// copper) and reckless on the pot of three players (5 x 20).
func TestAGuardPlaysByThePotTheTableHands(t *testing.T) {
	small := deciderScene(t, routineYAML("plays", potRows(100)), "plays", "", nil)
	small.script(asked(1)...)
	require.NoError(t, small.dealWith("alice", "bob"))
	require.Equal(t, 3, firstKept(t, small, "guard-1", 0), "a pot of 80: careful, three dice")

	big := deciderScene(t, routineYAML("plays", potRows(100)), "plays", "", nil)
	big.script(asked(1)...)
	require.NoError(t, big.dealWith("alice", "bob", "carol"))
	require.Equal(t, 1, firstKept(t, big, "guard-1", 0), "a pot of 100, at the bound: reckless, one die")

	edge := deciderScene(t, routineYAML("plays", potRows(101)), "plays", "", nil)
	edge.script(asked(1)...)
	require.NoError(t, edge.dealWith("alice", "bob", "carol"))
	require.Equal(t, 3, firstKept(t, edge, "guard-1", 0), "one copper short of 101: careful")
}

// THE DECIDER PASSES EXACTLY WHAT THE TABLE HANDS: for each name
// tableplay.HandedNumbers lists, a guard whose row reads that number plays
// reckless (it was handed); for names the table does not hand (a purse, a
// stake of the table next door, anything) he plays careful, as for a number
// nobody handed.
func TestTheDeciderPassesAllTheNumbersTheTableHandsAndNothingElse(t *testing.T) {
	asks := func(name string) int {
		rows := "{ when: [{ number: { name: " + name + ", at_least: 0 } }], play: reckless }, " +
			"{ when: [{ not: { number: { name: " + name + ", at_least: 0 } } }], play: careful }"
		s := deciderScene(t, routineYAML("plays", rows), "plays", "", nil)
		s.script(asked(1)...)
		require.NoError(t, s.deal())

		return firstKept(t, s, "guard-1", 0)
	}
	require.NotEmpty(t, tableplay.HandedNumbers())
	for _, name := range tableplay.HandedNumbers() {
		require.Equal(t, 1, asks(name), "%s is handed: his row reads it (reckless keeps one)", name)
	}
	for _, name := range []string{"purse", "wallet", "hand", "bet"} {
		require.NotContains(t, tableplay.HandedNumbers(), name)
		require.Equal(t, 3, asks(name), "%s is not handed: his row is false (careful keeps three)", name)
	}
}

// EVERY GUARD'S ROLL IS TOLD TO THE TABLE AS A PLAYER'S IS: no human is told a
// guard's faces before they are shown, each is told a roll is down and then the
// faces shown, and a player's own rolled step still reaches that player.
func TestAGuardsRolledStepReachesNoHuman(t *testing.T) {
	s := deciderScene(t, routineYAML("quiet", ""), "quiet", "", nil)
	s.script(aRoll...)
	require.NoError(t, s.deal())
	_, err := s.rawMove("alice", session.TableMoveRoll)
	require.NoError(t, err)

	own, ok := actOf(t, s, "alice", tableplay.StepRolled)
	require.True(t, ok, "positive first: a player's own rolled step reaches her")
	require.Equal(t, "alice", own.Step.Seat)

	for _, who := range []string{"alice", "bob", "carol"} {
		var cupped, shown int
		for _, act := range tableActs(t, s.mgr, who) {
			if !strings.HasPrefix(act.Step.Seat, "guard-") {
				continue
			}
			require.NotEqual(t, tableplay.StepRolled, act.Step.Kind, "%s: a guard's rolled step is told to the guard alone", who)
			switch act.Step.Kind {
			case tableplay.StepCupped:
				cupped++
				require.Empty(t, act.Step.Faces)
			case tableplay.StepShown:
				shown++
				require.NotEmpty(t, act.Step.Faces)
			}
		}
		if who == "carol" { // not seated: she is shown what she can see, never told a roll is down
			require.Positive(t, shown, "carol is shown the guards' rolls she can see")
			continue
		}
		require.Positive(t, cupped, "%s is told rolls are down", who)
		require.Equal(t, cupped, shown, "%s is shown each roll", who)
	}
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	seen := 0
	for _, entry := range all.Entries {
		var beat struct {
			Data struct {
				Kind string `json:"kind"`
				Seat string `json:"seat"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat.Data.Kind == string(tableplay.StepRolled) && strings.HasPrefix(beat.Data.Seat, "guard-") {
			seen++
			require.Equal(t, []encounter.MemberID{encounter.MemberID(beat.Data.Seat)}, entry.Audience,
				"the record holds the guard's rolled step, told to him alone")
		}
	}
	require.Positive(t, seen, "the record holds guards' rolled steps")
}

// armWatch makes the game's `eyes` way watch every hand. The compiler here has
// no `watch:` key yet (rpg-toolkit#2812), so the stored sitting is edited, as
// the host would have it after that key lands.
func armWatch(s *tableScene) {
	for i := range s.sess.byID["sess"].Tables {
		ways := s.sess.byID["sess"].Tables[i].Settings.Game.Ways
		if def, ok := ways["eyes"]; ok {
			def.Watch = &tableplay.WatchDef{Always: true}
			ways["eyes"] = def
		}
	}
}

func watchedBy(t *testing.T, s *tableScene, seat string, skip int) bool {
	t.Helper()
	for _, st := range recordSteps(t, s)[skip:] {
		if st.Kind == tableplay.StepWatched && st.Seat == seat {
			return true
		}
	}

	return false
}

// THE CHECKER every verb that plays guards on takes: a watching guard plays at
// the deal and after a player's keep through the session's table checker.
// Dropping the Checker from the Deal call or the Keep call refuses the move.
func TestAWatchingGuardPlaysThroughTheSessionsChecker(t *testing.T) {
	s := deciderSceneWithGame(t, routineYAML("plays", "{ play: eyes }"), "plays", "", eyesWay, nil)
	armWatch(s)
	// the ask's die, the watch's d20, then his roll.
	s.script(append([]int{1, 15}, aRoll...)...)
	require.NoError(t, s.deal(), "the control: a watching way plays")
	require.True(t, watchedBy(t, s, "guard-1", 0), "he watched, through the checker, and the record holds it")

	finish := func(member string) {
		for _, kind := range []session.TableMoveKind{session.TableMoveRoll, session.TableMoveShow} {
			_, err := s.rawMove(member, kind)
			require.NoError(t, err)
		}
		_, err := s.rawMove(member, session.TableMoveKeep, 0, 1, 2, 3, 4)
		require.NoError(t, err)
	}
	finish("alice")
	finish("bob")
	played := len(recordSteps(t, s))
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	finish("alice")
	s.script(append([]int{1, 15}, aRoll...)...)
	for _, kind := range []session.TableMoveKind{session.TableMoveRoll, session.TableMoveShow} {
		_, err := s.rawMove("bob", kind)
		require.NoError(t, err)
	}
	s.script(append([]int{1, 15}, aRoll...)...)
	_, err = s.rawMove("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.NoError(t, err, "a Keep that plays the watching guard on has the Checker")
	require.True(t, watchedBy(t, s, "guard-1", played), "he watched on his second hand too")
}

// A leave (the Leave move) takes the Checker too, whether or not a guard plays
// on: the game defines a watching way, so a verb without one is refused.
func TestALeaveOnAGameWithAWatchingWayHasTheChecker(t *testing.T) {
	s := deciderSceneWithGame(t, routineYAML("plays", "{ play: eyes }"), "plays", "", eyesWay, nil)
	armWatch(s)
	s.script(append([]int{1, 15}, aRoll...)...)
	require.NoError(t, s.deal())
	_, err := s.rawMove("alice", session.TableMoveLeave)
	require.NoError(t, err)
}

// The leave an Exit or End makes takes the Checker as well, and a closed run's
// leave asks no guard how he plays, so it records no beat (the door writes two
// record-only `answered` beats per ask): guards finish as best-two.
func TestAClosedRunsLeaveHasTheCheckerAndRecordsNoBeat(t *testing.T) {
	ctx := context.Background()
	probe := deciderScene(t, routineYAML("plays", "{ play: careful }"), "plays", "", nil)
	start := aliceAt(ctx, t, probe.mgr)
	exit := spatial.Position{X: start.X + 1, Y: start.Y}
	authored := spatial.Position{}
	for col := -30; col <= 30; col++ {
		if cell := hexCell(col, int(exit.Y)); cell == exit {
			authored = spatial.Position{X: float64(col), Y: exit.Y}
		}
	}
	require.NotZero(t, authored.Y, "the exit has an authored cell")

	s := deciderSceneWithGame(t, routineYAML("plays", "{ play: eyes }"), "plays", "", eyesWay, func(c *dungeonspec.Compiled) {
		c.Endings = append(c.Endings, encounter.EndingInput{
			Key: "out", Trigger: encounter.TriggerReachedPosition{Position: authored, Member: "alice"},
		})
	})
	armWatch(s)
	s.script(append([]int{1, 15}, aRoll...)...)
	require.NoError(t, s.deal())
	finish := func(member string) {
		for _, kind := range []session.TableMoveKind{session.TableMoveRoll, session.TableMoveShow} {
			_, err := s.rawMove(member, kind)
			require.NoError(t, err)
		}
		_, err := s.rawMove(member, session.TableMoveKeep, 0, 1, 2, 3, 4)
		require.NoError(t, err)
	}
	finish("alice")
	finish("bob")
	// the second hand: guard-1 plays after bob, so the leaves below would ask him.
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	before := answeredBeats(t, s)
	require.Positive(t, before, "precondition: an asked guard writes beats")

	moved, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{exit}})
	require.NoError(t, err)
	require.NotNil(t, moved)
	status, err := s.mgr.Status(ctx, &session.StatusInput{Session: "sess"})
	require.NoError(t, err)
	require.False(t, status.Open, "precondition: the move closed the run")
	require.Equal(t, before, answeredBeats(t, s), "a closed run's leave records no beat")
}

// answeredBeats is how many `answered` beats the record holds.
func answeredBeats(t *testing.T, s *tableScene) int {
	t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	n := 0
	for _, e := range all.Entries {
		if strings.Contains(string(e.Payload), `"beat":"answered"`) {
			n++
		}
	}

	return n
}
