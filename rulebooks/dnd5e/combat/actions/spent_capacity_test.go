package actions_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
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
		spent, err := definition.SpentCapacity()
		require.NoError(t, err, key)
		require.Equal(t, key, spent)
	}
}

// An action that spends no action-banked capacity says none, truly: no
// cost, a cost of slots only, or movement alone.
func TestSpentCapacityIsNoneWhenNoBankedCapacityIsSpent(t *testing.T) {
	for name, cost := range map[string]*combat.SpendProfile{
		"no cost":    nil,
		"slots only": {Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		"movement":   {Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 5}},
	} {
		definition := validDefinition()
		definition.Cost = cost
		spent, err := definition.SpentCapacity()
		require.NoError(t, err, name)
		require.Equal(t, combat.CapacityNone, spent, name)
	}
}

// Two banked keys at once is not "none" (rpg-toolkit#3239's review): no
// attack spends two, so the answer is an error naming both, and a reader
// (resolution's FacetSpends) leaves the fact out rather than say "none".
func TestSpentCapacityRefusesTwoBankedKeys(t *testing.T) {
	definition := validDefinition()
	definition.Cost = &combat.SpendProfile{Capacity: map[combat.CapacityType]int{
		combat.CapacityFlurryStrike: 1, combat.CapacityAttack: 1,
	}}

	spent, err := definition.SpentCapacity()

	require.Error(t, err)
	require.Equal(t, rpgerr.CodeInvalidArgument, rpgerr.GetCode(err))
	require.EqualError(t, err, "the price spends 1 attack and 1 flurry strike; an attack spends one banked capacity")
	require.Equal(t, combat.CapacityNone, spent)
}

// A swing that spends movement as well as its attack still says the attack.
func TestSpentCapacityIgnoresCapacityThatIsNotActionBanked(t *testing.T) {
	definition := combatActions.Definition{Cost: &combat.SpendProfile{Capacity: map[combat.CapacityType]int{
		combat.CapacityAttack: 1, combat.CapacityMovement: 5,
	}}}
	spent, err := definition.SpentCapacity()
	require.NoError(t, err)
	require.Equal(t, combat.CapacityAttack, spent)
}
