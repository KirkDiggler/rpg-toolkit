package actions_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// Which capacity an attack spends is read from its own price: the one
// action-banked key of Cost.Capacity (rpg-project#2060). A flurry strike, a
// Martial Arts bonus strike, a bonus melee attack and an off-hand attack
// each say theirs; the Attack action's own swing says "attack".
func TestSpentCapacityIsTheCostsOneActionBankedKey(t *testing.T) {
	for _, key := range []combat.CapacityType{
		combat.CapacityAttack, combat.CapacityOffHandAttack, combat.CapacityMartialArtsBonusAttack,
		combat.CapacityFlurryStrike, combat.CapacityBonusMeleeAttack,
	} {
		definition := validDefinition()
		definition.Cost = &combat.SpendProfile{
			Slots:    map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Capacity: map[combat.CapacityType]int{key: 1},
		}
		spent, ok := definition.SpentCapacity()
		require.True(t, ok, key)
		require.Equal(t, key, spent)
	}
}

// An action that spends no action-banked capacity says none: no cost, a
// cost of slots only, movement alone, or two banked keys at once (which no
// attack spends, so it is not read as either).
func TestSpentCapacityIsNoneWithoutExactlyOneActionBankedKey(t *testing.T) {
	for name, cost := range map[string]*combat.SpendProfile{
		"no cost":    nil,
		"slots only": {Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		"movement":   {Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 5}},
		"two keys": {Capacity: map[combat.CapacityType]int{
			combat.CapacityFlurryStrike: 1, combat.CapacityAttack: 1,
		}},
	} {
		definition := validDefinition()
		definition.Cost = cost
		spent, ok := definition.SpentCapacity()
		require.False(t, ok, name)
		require.Equal(t, combat.CapacityNone, spent, name)
	}
}

// A swing that spends movement as well as its attack still says the attack.
func TestSpentCapacityIgnoresCapacityThatIsNotActionBanked(t *testing.T) {
	definition := combatActions.Definition{Cost: &combat.SpendProfile{Capacity: map[combat.CapacityType]int{
		combat.CapacityAttack: 1, combat.CapacityMovement: 5,
	}}}
	spent, ok := definition.SpentCapacity()
	require.True(t, ok)
	require.Equal(t, combat.CapacityAttack, spent)
}
