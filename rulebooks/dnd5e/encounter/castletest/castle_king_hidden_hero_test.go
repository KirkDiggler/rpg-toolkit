// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// TestAHiddenHerosFightEndsWhenTheGuardGivesUp is the hidden hero after the
// pursuit of #668 (rpg-project#2066, Kirk: "combat is over when they go back
// to their patrol" and "seeing an enemy can start a fight").
//
// The hero hides up the west side; gate-1 searches six on and gives up
// (Unknown). The hero still holds gate-1 Known where she last saw him,
// beside the doorway: a ghost, because from her hiding place she never sees
// that cell — her own look would correct it (Unknown) the moment it showed
// her the cell empty. That is geometry, and it no longer holds the fight:
// the hunt is the guard's, and with it given up the fight ends a round on.
//
// Then she walks round toward the gate. When the guard is in her plain sight
// and she in his, that is contact again, and a fight forms.
func TestAHiddenHerosFightEndsWhenTheGuardGivesUp(t *testing.T) {
	t.Parallel()
	s := openThePursuit(t, pursuitStart)
	s.struck(kingGate1, false)
	require.Equal(t, encounter.ClockTurn, clockKind(t, s.enc, hero), "precondition: the fight forms")
	route, err := s.enc.Route(encounter.RouteInput{
		Mover: hero, Policy: encounter.MoveToward, Anchor: castleCell(-6, 6), Budget: 40,
	})
	require.NoError(t, err)
	run := encounter.CellsFromFeet(60)
	s.runLeg(route.Path[:run])
	s.endTurn()
	s.runLeg(route.Path[run:])
	s.endTurn()
	given, held := s.sightState(kingGate1)
	require.True(t, held)
	require.Equal(t, encounter.LocationUnknown, given.State, "precondition: gate-1 has given the hero up")

	s.endTurn()

	require.Equal(t, encounter.ClockWorld, clockKind(t, s.enc, hero), "the hunt given up, the fight is over")
	h := s.holding(hero, kingGate1)
	require.NotNil(t, h, "the hero holds gate-1")
	remembered, ok := encounter.DecodeSightTestimony(h.Payload)
	require.True(t, ok)
	require.Equal(t, encounter.LocationKnown, remembered.State, "she still places him where she saw him")
	require.False(t, h.CurrentOn("sight"), "a ghost: she does not see him")

	// He goes home to the crossing while she waits in hiding.
	for round := 0; round < 8 && s.at(kingGate1) != beneathTheGate; round++ {
		_, err := s.enc.Wait(&encounter.WaitInput{Member: hero})
		require.NoError(t, err)
		s.reload()
	}
	require.Equal(t, beneathTheGate, s.at(kingGate1), "precondition: he holds the crossing")
	require.Equal(t, encounter.ClockWorld, clockKind(t, s.enc, hero), "hidden, she starts nothing")

	// She walks round toward the gate until they see each other.
	toward, err := s.enc.Route(encounter.RouteInput{
		Mover: hero, Policy: encounter.MoveToward, Anchor: beneathTheGate, Budget: 40,
	})
	require.NoError(t, err)
	for _, cell := range toward.Path {
		if clockKind(t, s.enc, hero) == encounter.ClockTurn {
			break
		}
		require.False(t, s.seesLive(kingGate1, hero), "no fight while he does not see her")
		_, err := s.enc.Step(&encounter.StepInput{Member: hero, To: cell})
		require.NoError(t, err)
		s.reload()
	}
	require.True(t, s.seesLive(kingGate1, hero), "he sees her")
	require.True(t, s.seesLive(hero, kingGate1), "and she him")
	require.Equal(t, encounter.ClockTurn, clockKind(t, s.enc, hero), "seeing an enemy again starts a fight")
	require.Equal(t, encounter.ClockTurn, clockKind(t, s.enc, kingGate1))
}
