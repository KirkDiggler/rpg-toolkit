// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_decider_test.go is THE TABLE ASKING A GUARD'S MACHINE HOW HE PLAYS
// (rpg-project#1560): before a guard keeps, the session asks his answer table
// under the `table` key, with the session's own dice, and tells nobody. The
// small table site, with routines and a status written here as fixtures; the
// dice are the scene's all-ones, so a way shows in how many times a guard keeps
// (best-two keeps two dice at a time, careful keeps all five alike at once,
// reckless keeps one).

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// routineYAML is one behavior definition whose `table` key holds rows (empty
// rows write no `table` key at all).
func routineYAML(id, rows string) string {
	out := "  " + id + ":\n    recipe:\n      ref: site:behaviors:" + id + "\n      initial: ready\n" +
		"      states:\n        ready:\n          transitions:\n            - on: time\n              do:\n                - pick: time\n" +
		"    table:\n      time: [ { hold: {} } ]\n"
	if rows != "" {
		out += "      table: [ " + rows + " ]\n"
	}

	return out
}

const (
	pourLine = `  the-rounds:
    lines:
      - id: pour
        say: Have one on the house.
        success:
          - say: Cheers.
            apply_status: { status: drunk, to: spoken_to }
`
	drunkStatus = `statuses:
  drunk:
    name: Drunk
    changes:
      - disadvantage: attacks
    maintenance: [ { ends_on: rest } ]
    again: ignored
`
	guard1Own = "      guard-1:\n        faction: garrison\n        options:\n          - use: the-gifts\n"
	guard2Own = "      guard-2:\n        faction: garrison\n        options:\n          - use: the-gifts\n"
)

// deciderScene launches the small table site for alice, bob and carol with the
// routines given, bound to guard-1 and guard-2 (empty is none). hook may change
// the compiled site first.
func deciderScene(t *testing.T, routines, guard1, guard2 string, hook func(*dungeonspec.Compiled)) *tableScene {
	t.Helper()

	return deciderSceneWithGame(t, routines, guard1, guard2, "", hook)
}

// deciderSiteText is the site deciderSceneWithGame launches, as text.
func deciderSiteText(t *testing.T, routines, guard1, guard2, gameLines string) string {
	t.Helper()
	bind := func(own, id string, rounds bool) string {
		out := own
		if rounds {
			out += "          - use: the-rounds\n"
		}
		if id != "" {
			out += "        behaviors: [ { id: " + id + ", use: " + id + " } ]\n"
		}

		return out
	}
	return tableSiteText(t,
		"conversations:\n  the-gifts:\n", "conversations:\n"+pourLine+"  the-gifts:\n",
		"games:\n  ladys-favor:", "behaviorDefinitions:\n"+routines+drunkStatus+"games:\n  ladys-favor:",
		guard1Own, bind(guard1Own, guard1, true),
		guard2Own, bind(guard2Own, guard2, false),
		"    slots: [Wish, Wager, Leap, Favor, Fortune]\n", "    slots: [Wish, Wager, Leap, Favor, Fortune]\n"+gameLines,
	)
}

// deciderSceneWithGame is deciderScene with the lines given added to the game
// (after its slots): the authored ways, for instance (rpg-project#1562).
func deciderSceneWithGame(t *testing.T, routines, guard1, guard2, gameLines string, hook func(*dungeonspec.Compiled)) *tableScene {
	t.Helper()
	text := deciderSiteText(t, routines, guard1, guard2, gameLines)
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{},
		now: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)}
	people := []string{"alice", "bob", "carol"}
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(1000)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	if hook != nil {
		hook(&compiled)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: &compiled, Party: people,
	})
	require.NoError(t, err)

	return s
}

// deal sits alice and bob and has alice deal.
func (s *tableScene) deal() error {
	s.t.Helper()
	for _, who := range []string{"alice", "bob"} {
		_, err := s.rawMove(who, session.TableMoveSit)
		require.NoError(s.t, err)
	}
	_, err := s.rawMove("alice", session.TableMoveDeal)

	return err
}

// firstKept is how many dice a guard kept the first time he kept, among the
// table steps after the first skip of the record: 3 is careful on a roll of
// 3 1 2 5 6, 2 is best-two, 1 is reckless.
func firstKept(t *testing.T, s *tableScene, guard string, skip int) int {
	t.Helper()
	steps := recordSteps(t, s)
	for _, st := range steps[skip:] {
		if st.Kind == tableplay.StepKept && st.Seat == guard {
			return len(st.Faces)
		}
	}
	require.Fail(t, "the guard never kept", guard)

	return 0
}

// aRoll is the faces a guard rolls first: scores 0 1 2 5 6 on Lady's Favor, so
// the three ways keep three, two and one die.
var aRoll = []int{3, 1, 2, 5, 6}

// asked is the stream a guard with an answer table is handed: the die the door
// rolls first, then his roll.
func asked(die int) []int { return append([]int{die}, aRoll...) }

const (
	carefulRow  = "{ play: careful }"
	recklessRow = "{ play: reckless }"
)

func TestAGuardWithNoAnswerPlaysBestTwo(t *testing.T) {
	// The reading: no `table` key on his routine; none on guard-2 at all.
	s := deciderScene(t, routineYAML("quiet", ""), "quiet", "", nil)
	s.script(aRoll...)
	require.NoError(t, s.deal())
	require.Equal(t, 2, firstKept(t, s, "guard-1", 0), "no answer: best-two keeps two")

	none := deciderScene(t, routineYAML("quiet", ""), "", "", nil)
	none.script(aRoll...)
	require.NoError(t, none.deal())
	require.Equal(t, 2, firstKept(t, none, "guard-1", 0), "a guard bound to nothing plays the same")

	// The control that makes the count mean something: careful keeps three.
	careful := deciderScene(t, routineYAML("plays", carefulRow), "plays", "", nil)
	careful.script(asked(1)...)
	require.NoError(t, careful.deal())
	require.Equal(t, 3, firstKept(t, careful, "guard-1", 0))
}

func TestAGuardWhoseTableSaysCarefulKeepsCarefully(t *testing.T) {
	s := deciderScene(t, routineYAML("plays", carefulRow), "plays", "", nil)
	s.script(asked(1)...)
	require.NoError(t, s.deal())
	require.Equal(t, 3, firstKept(t, s, "guard-1", 0), "careful keeps every die in the best three scores")

	reckless := deciderScene(t, routineYAML("plays", recklessRow), "plays", "", nil)
	reckless.script(asked(1)...)
	require.NoError(t, reckless.deal())
	require.Equal(t, 1, firstKept(t, reckless, "guard-1", 0), "reckless keeps the one best die")
}

func TestTwoGuardsAtOneTableEachPlayTheirOwnWay(t *testing.T) {
	s := deciderScene(t, routineYAML("careful-one", carefulRow)+routineYAML("reckless-one", recklessRow),
		"careful-one", "reckless-one", nil)
	// guard-1 asks (1) and rolls; guard-2 asks (1) and rolls the same roll.
	s.script(append(asked(1), asked(1)...)...)
	require.NoError(t, s.deal())
	require.Equal(t, 3, firstKept(t, s, "guard-1", 0), "guard-1's machine says careful")
	require.Equal(t, 1, firstKept(t, s, "guard-2", 0), "guard-2's says reckless")
}

func TestAWayTheTableDoesNotKnowRefusesTheMoveWithItsSentence(t *testing.T) {
	good := deciderScene(t, routineYAML("plays", carefulRow), "plays", "", nil)
	require.NoError(t, good.deal(), "the control: a known way deals")

	bad := deciderScene(t, routineYAML("plays", carefulRow), "plays", "", func(c *dungeonspec.Compiled) {
		for i := range c.Monsters {
			if c.Monsters[i].ID != "guard-1" {
				continue
			}
			rows := c.Monsters[i].Behaviors.Instances[0].Instance.Table[encounter.AnswerTable]
			rows[0].Play = "wild"
		}
	})
	for _, who := range []string{"alice", "bob"} {
		_, err := bad.rawMove(who, session.TableMoveSit)
		require.NoError(t, err)
	}
	_, err := bad.rawMove("alice", session.TableMoveDeal)
	require.ErrorIs(t, err, session.ErrUnknownContent)
	require.NotErrorIs(t, err, tableplay.ErrUnknownWay, "the inner sentinel does not cross the boundary")
	require.Contains(t, err.Error(), "This table's guard names a way of playing the game does not have.")
	for _, st := range recordSteps(t, bad) {
		require.NotEqual(t, tableplay.StepKept, st.Kind, "no guard played: the move changed nothing")
	}
}

// TestTheMachinesDieIsTheSessionsOwn: weighted rows are decided by the die the
// session hands the door, the same stream the rolls come from.
func TestTheMachinesDieIsTheSessionsOwn(t *testing.T) {
	rows := "{ weight: 3, play: careful }, { play: reckless }"
	play := func(die int) int {
		s := deciderScene(t, routineYAML("plays", rows), "plays", "", nil)
		s.script(asked(die)...)
		require.NoError(t, s.deal())

		return firstKept(t, s, "guard-1", 0)
	}
	require.Equal(t, 3, play(1), "a low die is the heavy row: careful")
	require.Equal(t, 1, play(350), "a high die is the light row: reckless")
	require.Equal(t, play(350), play(350), "the same stream, the same way: a replay picks alike")
}

// TestTheAskTellsNobody: the ask writes one record-only beat; every seat's acts
// and every table view are what they are with no ask at all.
func TestTheAskTellsNobody(t *testing.T) {
	asking := deciderScene(t, routineYAML("plays", "{ play: best-two }"), "plays", "", nil)
	plain := deciderScene(t, routineYAML("quiet", ""), "quiet", "", nil)
	asking.script(asked(1)...)
	plain.script(aRoll...)
	require.NoError(t, asking.deal())
	require.NoError(t, plain.deal())

	for _, who := range []string{"alice", "bob", "carol"} {
		acts := tableActs(t, asking.mgr, who)
		require.NotEmpty(t, acts, "the control: an ordinary table step IS told to %s", who)
		require.Equal(t, asJSON(t, tableActs(t, plain.mgr, who)), asJSON(t, acts), "%s is told what she is told with no ask", who)
		require.Equal(t, asJSON(t, everyViewOf(t, plain, who)), asJSON(t, everyViewOf(t, asking, who)), "and shown the same views")
	}

	answered := func(s *tableScene, audience string) int {
		enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
		require.NoError(t, err)
		n := 0
		if audience == "" {
			all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
			require.NoError(t, err)
			for _, e := range all.Entries {
				if strings.Contains(string(e.Payload), `"beat":"answered"`) {
					n++
				}
			}

			return n
		}
		story, err := enc.Story(&encounter.StoryInput{Audience: encounter.MemberID(audience)})
		require.NoError(t, err)
		for _, e := range story {
			if strings.Contains(string(e.Payload), `"beat":"answered"`) {
				n++
			}
		}

		return n
	}
	require.Positive(t, answered(asking, ""), "the record holds the ask")
	require.Zero(t, answered(plain, ""), "and holds none where no guard was asked")
	for _, who := range []string{"alice", "bob", "carol"} {
		require.Zero(t, answered(asking, who), "no story holds it: %s", who)
	}
}

// TestADrunkGuardPlaysRecklesslyOnceTheSessionGivesHimTheStatus is the reason
// for the slice, end to end: guard-1 plays careful in the first hand and, given
// the drunk status through a line said to him while the second hand is open,
// plays reckless on his next roll in it.
func TestADrunkGuardPlaysRecklesslyOnceTheSessionGivesHimTheStatus(t *testing.T) {
	rows := "{ when: { status: drunk }, play: reckless }, { when: { not: { status: drunk } }, play: careful }"
	s := deciderScene(t, routineYAML("plays", rows), "plays", "", nil)
	s.script(asked(1)...)
	require.NoError(t, s.deal())
	require.Equal(t, 3, firstKept(t, s, "guard-1", 0), "sober, he plays careful")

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

	// The second hand: guard-2 plays at the deal, and guard-1 plays after bob.
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	_, err = speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "pour",
	})
	require.NoError(t, err, "a real door gives him the status mid-hand")
	finish("alice")
	s.script(asked(1)...)
	for _, kind := range []session.TableMoveKind{session.TableMoveRoll, session.TableMoveShow} {
		_, err := s.rawMove("bob", kind)
		require.NoError(t, err)
	}
	s.script(asked(1)...)
	_, err = s.rawMove("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	require.NoError(t, err)

	require.Equal(t, 1, firstKept(t, s, "guard-1", played), "drunk, he kept the one best die on his next roll")
}

func TestTheCompilersWaysAreTheTablesWays(t *testing.T) {
	var ways []string
	for _, way := range tableplay.Ways() {
		ways = append(ways, string(way))
	}
	require.Equal(t, ways, dungeonspec.BuiltInWays)
}

// The compiler's numbers are the table's: what a `number:` row under `table`
// may name is exactly what the table hands the decider.
func TestTheCompilersNumbersAreTheTablesNumbers(t *testing.T) {
	require.Equal(t, tableplay.HandedNumbers(), dungeonspec.TableNumbers)
}
