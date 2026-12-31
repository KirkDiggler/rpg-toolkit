// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// dashPrice is a Dash as a feature describes it: a bonus action, banking
// one of its payer's speed in movement.
func dashPrice() *combat.SpendProfile {
	return &combat.SpendProfile{
		Slots:          map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		GrantsInSpeeds: map[combat.CapacityType]int{combat.CapacityMovement: 1},
	}
}

// Door: SpendProfile.AtSpeed (rpg-project#2072). A grant measured in speeds
// is filled from the payer's speed now, added to what the price banks in
// feet already; the measure is gone, the price is otherwise the same, and
// the original is untouched.
func TestAGrantMeasuredInSpeedsIsFilledFromThePayersSpeed(t *testing.T) {
	for _, c := range []struct {
		name  string
		feet  int
		banks map[combat.CapacityType]int
	}{
		{"a monk 2 unarmored", 40, map[combat.CapacityType]int{combat.CapacityMovement: 40}},
		{"exhaustion 2", 15, map[combat.CapacityType]int{combat.CapacityMovement: 15}},
		{"speed 0 banks nothing", 0, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			price := dashPrice()
			measured, err := price.AtSpeed(c.feet)
			require.NoError(t, err)
			require.Equal(t, &combat.SpendProfile{
				Slots:  map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
				Grants: c.banks,
			}, measured)
			require.Equal(t, dashPrice(), price, "the described price is not changed")
			require.NoError(t, measured.Validate())
		})
	}

	twice := &combat.SpendProfile{
		Grants:         map[combat.CapacityType]int{combat.CapacityMovement: 5},
		GrantsInSpeeds: map[combat.CapacityType]int{combat.CapacityMovement: 2},
	}
	measured, err := twice.AtSpeed(30)
	require.NoError(t, err)
	require.Equal(t, map[combat.CapacityType]int{combat.CapacityMovement: 65}, measured.Grants, "added to the feet it banks")
	require.Equal(t, map[combat.CapacityType]int{combat.CapacityMovement: 5}, twice.Grants, "the measured price's map is its own")

	measured, err = (*combat.SpendProfile)(nil).AtSpeed(30)
	require.NoError(t, err)
	require.Equal(t, &combat.SpendProfile{}, measured, "a free action measured is a free action")

	_, err = dashPrice().AtSpeed(-5)
	require.ErrorContains(t, err, "a speed of -5 feet is no speed to measure a grant in")
}

// Door: SpendProfile.Validate. Movement is the one capacity measured in
// speeds, and a measure of zero is no gift.
func TestOnlyMovementIsMeasuredInSpeeds(t *testing.T) {
	require.NoError(t, dashPrice().Validate())
	attacks := &combat.SpendProfile{GrantsInSpeeds: map[combat.CapacityType]int{combat.CapacityAttack: 1}}
	require.ErrorContains(t, attacks.Validate(), `grant in speeds keyed to "attack": only movement is measured in speeds`)
	zero := &combat.SpendProfile{GrantsInSpeeds: map[combat.CapacityType]int{combat.CapacityMovement: 0}}
	require.ErrorContains(t, zero.Validate(), "grant in speeds of 0")
}

// Door: GrantedWords and Differs. A grant measured in speeds reads as the
// payer's speed, and two prices that differ in it say so.
func TestAGrantMeasuredInSpeedsIsSaidAsTheSpeed(t *testing.T) {
	require.Equal(t, "your speed in movement", combat.GrantedWords(dashPrice()))
	require.Equal(t, "2 times your speed in movement", combat.GrantedWords(&combat.SpendProfile{
		GrantsInSpeeds: map[combat.CapacityType]int{combat.CapacityMovement: 2},
	}))
	measured, err := dashPrice().AtSpeed(30)
	require.NoError(t, err)
	require.Equal(t, "banks nothing where the other banks 30 feet of movement; "+
		"banks your speed in movement where the other banks nothing", dashPrice().Differs(measured))
}
