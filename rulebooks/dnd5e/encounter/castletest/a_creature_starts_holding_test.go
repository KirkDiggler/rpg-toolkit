// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// a_creature_starts_holding_test.go is A CREATURE STARTS THE RUN HOLDING A THING
// (rpg-project#1494, story #1448), the trip through the compiler and the running
// encounter on the small site (testdata/a-creature-starts-holding-site.yaml),
// never the castle: the guard's `holds:` lists the brass key, so it is in his
// hands from the first moment and on no map; felled and looted, it is the
// looter's, who opens the gate it is the only key to.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func openTheHoldingSite(t *testing.T) *kingScene {
	t.Helper()

	return openTheHoldingSiteAt(t, besideTheRowGuards)
}

// openTheHoldingSiteAt opens it with the hero where the test wants them.
func openTheHoldingSiteAt(t *testing.T, at spatial.Position) *kingScene {
	t.Helper()

	return openTheCastleAs(t, castleHost{at: at, fixture: "testdata/a-creature-starts-holding-site.yaml"})
}

func (s *kingScene) gate() encounter.DoorID {
	s.t.Helper()
	for _, d := range s.enc.Doors() {
		if strings.HasSuffix(string(d.ID), "gate-wall-door") {
			return d.ID
		}
	}
	require.FailNow(s.t, "the site has its gate")

	return ""
}

// TEST 3 (compiled): the guard holds the key from the first moment and the
// lantern lies on the floor; the key is on no map.
func TestTheGuardHoldsTheKeyFromTheFirstMoment(t *testing.T) {
	t.Parallel()
	s := openTheHoldingSite(t)

	held, err := s.enc.HeldProps(&encounter.ViewInput{Member: rowGuard1})
	require.NoError(t, err)
	require.Equal(t, []encounter.PropID{"brass-key"}, held)
	atlas, err := s.enc.Atlas()
	require.NoError(t, err)
	onTheMap := []encounter.PropID{}
	for _, p := range atlas.Props {
		onTheMap = append(onTheMap, p.ID)
	}
	for _, p := range atlas.Placed {
		onTheMap = append(onTheMap, p.ID)
	}
	require.Contains(t, onTheMap, encounter.PropID("lantern"), "the lantern lies on the floor")
	require.NotContains(t, onTheMap, encounter.PropID("brass-key"), "and the key in the guard's hands is on no map")
	_, err = s.enc.Hold(&encounter.HoldInput{Member: hero, Target: "brass-key", Range: 30})
	require.ErrorIs(t, err, encounter.ErrAlreadyHeld)
}

// TEST 6: the guard falls, a member loots him, and the key is the member's: the
// scene answers for it and the member's Unlock opens the gate.
func TestAFelledGuardsKeyOpensTheGateForWhoeverLootsIt(t *testing.T) {
	t.Parallel()
	s := openTheHoldingSiteAt(t, spatial.Position{X: 0, Y: 7}) // beside the gate
	gate := s.gate()
	_, ok := s.enc.HeldKeyFor(hero, gate)
	require.False(t, ok, "precondition: the hero does not hold it")
	s.standing.down[rowGuard1] = true

	_, err := s.enc.Loot(&encounter.LootInput{Member: hero, Target: rowGuard1, Range: 30})
	require.NoError(t, err)

	got, ok := s.enc.HeldKeyFor(hero, gate)
	require.True(t, ok, "the looter holds the key now")
	require.Equal(t, encounter.HeldKey{Key: "brass-key", Label: "Brass key"}, got)
	_, err = s.enc.Unlock(&encounter.UnlockInput{Door: gate, Actor: hero, Beaten: true, Applied: encounter.CheckApproach{Key: "brass-key"}})
	require.NoError(t, err, "and the gate opens to it")
}
