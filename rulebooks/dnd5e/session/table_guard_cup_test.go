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
