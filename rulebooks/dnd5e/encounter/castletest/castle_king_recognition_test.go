// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// castle_king_recognition_test.go is ADMISSION IS RECOGNITION on the castle
// (rpg-project#928, ruled on #925 2026-11-11). The guest claim won, the
// front gate enters `admitted`, and its outcome makes the captain recognise
// the party he sees; gate-1 and gate-2, who witnessed it, recognise them
// having heard. Every gate guard holds the gate and lets through whom he
// recognises, so the recognised walk in and nobody else does: not a member
// on the road out of his sight, and not a listener who witnessed the answer
// from beyond his sight. The captain has a line for whom he recognises.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// listener is a party member who stands in earshot of the gate claim, sees
// it said, and stands beyond the captain's short sight.
const listener = encounter.MemberID("listener")

// gateGuards is every creature that holds the castle's gate.
var gateGuards = []encounter.MemberID{kingGate1, kingGate2, kingCaptain}

// joinListener seats the listener three cells from the hero, beyond the
// captain's sight and in plain view of the hero, with the hero's sight.
func (s *kingScene) joinListener() {
	s.t.Helper()
	captain := s.at(kingCaptain)
	for _, cell := range []spatial.Position{
		{X: captain.X - 1, Y: captain.Y + 4}, {X: captain.X, Y: captain.Y + 4}, {X: captain.X - 2, Y: captain.Y + 4},
		{X: captain.X + 1, Y: captain.Y + 3}, {X: captain.X - 3, Y: captain.Y + 3},
	} {
		if s.enc.Distance(cell, captain) <= 2 {
			continue
		}
		_, err := s.enc.Join(&encounter.JoinInput{Member: listener, Kind: encounter.KindPlayer, Cell: cell})
		if err == nil {
			return
		}
	}
	s.t.Fatal("no floor for the listener beyond the captain's sight")
}

func TestMadKingEveryGateGuardHoldsTheGate(t *testing.T) {
	t.Parallel()
	s := openTheHeldGate(t, castleHost{at: besideTheCrossingSeat})
	for _, id := range gateGuards {
		_, ok := s.heldDoorOf(id)
		require.True(t, ok, "precondition: %s holds the gate", id)
	}

	s.barred(pastTheGate)
	s.standing.down[kingGate1] = true
	s.barred(pastTheGate)
	s.standing.down[kingCaptain] = true
	s.barred(pastTheGate)
	s.standing.down[kingGate2] = true
	s.crosses(pastTheGate, "all three down, the gate is open")
}

// heldDoorOf is the door a gate guard holds against the hero, as the hero is
// told it.
func (s *kingScene) heldDoorOf(id encounter.MemberID) (encounter.DoorID, bool) {
	s.t.Helper()
	held, err := s.enc.ObservedHolds(&encounter.ViewInput{Member: hero})
	require.NoError(s.t, err)
	h, ok := held[id]

	return h.Door, ok
}
