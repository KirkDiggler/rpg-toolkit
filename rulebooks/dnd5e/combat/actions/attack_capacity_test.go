package actions_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// An assembled attack names the capacity it spends (rpg-project#2058), one
// field for every capacity attack in place of a flag per feature. It
// travels with the profile.
func TestAttackProfileCarriesTheCapacityItSpends(t *testing.T) {
	profile := validAttackProfile()
	profile.Capacity = combat.CapacityBonusMeleeAttack
	require.NoError(t, profile.Validate())

	raw, err := json.Marshal(profile)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"capacity":"bonus_melee_attack"`)
	var back combatActions.AttackProfile
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, combat.CapacityBonusMeleeAttack, back.Capacity)
}

// An attack that spends no capacity says nothing about one: the field is
// left out.
func TestAttackProfileWithNoCapacityLeavesItOut(t *testing.T) {
	raw, err := json.Marshal(validAttackProfile())
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"capacity"`)
}

// The off-hand flag and the capacity say one thing when both are set: an
// off-hand attack spends the off-hand capacity, and an attack spending it
// is an off-hand attack.
func TestAttackProfileRefusesAnOffHandFlagTheCapacityContradicts(t *testing.T) {
	offHandSpendingBonusMelee := validAttackProfile()
	offHandSpendingBonusMelee.IsOffHandAttack = true
	offHandSpendingBonusMelee.Capacity = combat.CapacityBonusMeleeAttack
	require.ErrorContains(t, offHandSpendingBonusMelee.Validate(), "off-hand")

	offHandCapacityWithoutFlag := validAttackProfile()
	offHandCapacityWithoutFlag.Capacity = combat.CapacityOffHandAttack
	require.ErrorContains(t, offHandCapacityWithoutFlag.Validate(), "off-hand")

	agreeing := validAttackProfile()
	agreeing.IsOffHandAttack = true
	agreeing.Capacity = combat.CapacityOffHandAttack
	require.NoError(t, agreeing.Validate())
}
