// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// TestFindingAHiddenHerosFightNeverEnds is a FINDING, not a rule
// (rpg-project#2066): it pins what is true, and goes red the day it changes.
//
// The pursuit of #668 runs to its end — the hero hides, gate-1 searches six
// on and gives up (Unknown) — and the fight still never ends. A fight ends
// unseen ([encounter.ByUnseen]) only when nobody in it holds a place for an
// opponent, and the hero's own sight testimony of gate-1 stays Known for
// good: nothing rewrites a player's memory (encounter memory.go — only a
// driven creature's `toward` loses one). Whether a pursuer's give-up should
// end the fight is Kirk's question on #2066; when it is answered, this test
// is the one to change.
func TestFindingAHiddenHerosFightNeverEnds(t *testing.T) {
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

	for round := 0; round < 8; round++ {
		s.endTurn()
	}

	h := s.holding(hero, kingGate1)
	require.NotNil(t, h, "the hero holds gate-1")
	remembered, ok := encounter.DecodeSightTestimony(h.Payload)
	require.True(t, ok)
	require.Equal(t, encounter.LocationKnown, remembered.State, "the hero still places gate-1, eight rounds on")
	require.Equal(t, encounter.ClockTurn, clockKind(t, s.enc, hero), "so the fight never ends")
}
