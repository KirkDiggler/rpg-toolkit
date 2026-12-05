// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_guard_cup_test.go is EVERY GUARD'S ROLL UNDER THE CUP, through the
// session (rpg-project#1562, ruling 18: "Yes they should look identical"): the
// first session version where a guard's roll is told as two lines.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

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

// A GUARD WHOSE WAY SAYS `turn: worst`, at a table whose game has a turn cheat,
// turns the worst die under his cup. Through the dialect, end to end:
//   - when nobody beats the cheat, every seat's story is byte-identical to an
//     honest guard's who rolled the same final faces (the ruling);
//   - a player who beats it is told which guard, and the others are not.
func TestAGuardWhoTurnsLooksLikeOneWhoDoesNot(t *testing.T) {
	const game = "    cheats:\n      - { name: palm, kind: turn }\n" +
		"    ways:\n      sly: { keep: careful, turn: worst }\n      honest: { keep: careful }\n"
	allow := func(c *dungeonspec.Compiled) { c.GameTables[0].Cheats = []string{"palm"} }
	play := func(way string, roll []int, d20 int, ds ...int) *tableScene {
		s := deciderSceneWithGame(t, routineYAML("plays", "{ play: "+way+" }"), "plays", "", game, allow)
		stream := append([]int{1}, roll...)
		if way == "sly" {
			stream = append(stream, d20)
		}
		s.script(append(stream, ds...)...)
		require.NoError(t, s.deal())

		return s
	}
	// the turner rolls a 6 that turns to a 3; the honest guard rolls the 3.
	turner := play("sly", []int{3, 3, 1, 2, 6}, 20, 3)
	honest := play("honest", []int{3, 3, 1, 2, 3}, 0, 3)
	var sawTurn bool
	for _, st := range recordSteps(t, turner) {
		sawTurn = sawTurn || st.Kind == tableplay.StepTurned
	}
	require.True(t, sawTurn, "positive first: the guard turned (the record holds his turned step)")
	for _, who := range []string{"alice", "bob", "carol"} {
		require.Equal(t, asJSON(t, tableActs(t, honest.mgr, who)), asJSON(t, tableActs(t, turner.mgr, who)),
			"%s: nobody beat the cheat, so the story is the honest guard's", who)
		for _, act := range tableActs(t, turner.mgr, who) {
			require.NotContains(t, []tableplay.StepKind{tableplay.StepTurned, tableplay.StepSpotted, tableplay.StepCompared}, act.Step.Kind)
		}
	}

	// the same turn, caught: a low cheat roll is beaten by the players' passive Perception.
	caught := play("sly", []int{3, 3, 1, 2, 6}, 1, 3)
	told := 0
	for _, who := range []string{"alice", "bob"} {
		for _, act := range tableActs(t, caught.mgr, who) {
			if act.Step.Kind == tableplay.StepSpotted {
				told++
				require.Equal(t, "guard-1", act.Step.Seat, "%s is told WHICH guard", who)
			}
			require.NotEqual(t, tableplay.StepTurned, act.Step.Kind)
		}
	}
	require.Positive(t, told, "a player who beat the cheat is told")
	// carol is not seated; the party's sharing may tell her what a friend was told,
	// and then it names the same guard.
	for _, act := range tableActs(t, caught.mgr, "carol") {
		if act.Step.Kind == tableplay.StepSpotted {
			require.Equal(t, "guard-1", act.Step.Seat)
		}
		require.NotEqual(t, tableplay.StepTurned, act.Step.Kind)
		require.NotEqual(t, tableplay.StepCompared, act.Step.Kind)
	}
}
