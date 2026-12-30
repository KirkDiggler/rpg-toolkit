package actions_test

import (
	"encoding/json"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

func validAttackProfile() combatActions.AttackProfile {
	return combatActions.AttackProfile{
		Category: combatActions.AttackCategoryWeapon,
		Delivery: combatActions.AttackDelivery{
			Melee: &combatActions.MeleeDelivery{ReachFeet: 5},
		},
		AttackBonus: 5,
		Ability: &combatActions.AbilityContribution{
			Ability:  abilities.STR,
			Modifier: 3,
		},
		Weapon: &combatActions.WeaponContext{Ref: refs.Weapons.Longsword()},
		Damage: []damage.Damage{{
			Dice:       "1d8",
			Type:       damage.Slashing,
			Properties: []damage.Property{damage.AddsAttackAbilityModifier},
		}},
	}
}

func validDefinition() combatActions.Definition {
	profile := validAttackProfile()
	return combatActions.Definition{
		Ref:    *refs.Weapons.Longsword(),
		Name:   "Longsword",
		Cost:   &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1}},
		Attack: &profile,
	}
}

func TestDefinitionRoundTrip(t *testing.T) {
	original := validDefinition()
	original.Attack.IsOffHandAttack = true
	original.Attack.OnHitStatuses = []combatActions.StatusGiving{{ID: "prone"}}
	original.Attack.OnHitSave = saves.NewSaveGate(abilities.STR, 11)

	raw, err := json.Marshal(original)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"capacity"`)
	assert.NotContains(t, string(raw), `"Capacity"`)

	var decoded combatActions.Definition
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.NoError(t, decoded.Validate())
	assert.Equal(t, original, decoded)
}

func TestDefinitionRoundTripUsesExplicitSpendProfileKeys(t *testing.T) {
	original := validDefinition()
	original.Cost = &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityMovement: 5},
		Pools:    map[coreResources.ResourceKey]int{"ki": 1},
		Requires: map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}

	raw, err := json.Marshal(original)
	require.NoError(t, err)
	for _, key := range []string{"slots", "capacity", "grants", "pools", "requires"} {
		assert.Contains(t, string(raw), `"`+key+`"`)
	}

	var decoded combatActions.Definition
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, original, decoded)
}

func TestDefinitionValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*combatActions.Definition)
		message string
	}{
		{
			name:    "invalid ref",
			mutate:  func(def *combatActions.Definition) { def.Ref.ID = "" },
			message: "ref",
		},
		{
			name:    "empty name",
			mutate:  func(def *combatActions.Definition) { def.Name = "" },
			message: "name",
		},
		{
			name:    "no profile",
			mutate:  func(def *combatActions.Definition) { def.Attack = nil },
			message: "exactly one profile",
		},
		{
			name: "invalid cost",
			mutate: func(def *combatActions.Definition) {
				def.Cost = &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityNone: 1}}
			},
			message: "cost",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			def := validDefinition()
			tc.mutate(&def)

			err := def.Validate()

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.message)
		})
	}
}

func TestDefinitionValidationAllowsNilCost(t *testing.T) {
	def := validDefinition()
	def.Cost = nil

	require.NoError(t, def.Validate())
}

func TestOffHandAttackValidation(t *testing.T) {
	t.Run("light-melee eligibility remains the producer's rule", func(t *testing.T) {
		def := validDefinition()
		def.Attack.IsOffHandAttack = true

		require.NoError(t, def.Validate())
	})

	t.Run("requires weapon context", func(t *testing.T) {
		def := validDefinition()
		def.Attack.IsOffHandAttack = true
		def.Attack.Weapon = nil

		err := def.Validate()

		require.Error(t, err)
		assert.Contains(t, err.Error(), "weapon context")
	})

	t.Run("requires melee delivery", func(t *testing.T) {
		def := validDefinition()
		def.Attack.IsOffHandAttack = true
		def.Attack.Delivery = combatActions.AttackDelivery{
			Ranged: &combatActions.RangedDelivery{NormalFeet: 30, LongFeet: 120},
		}

		err := def.Validate()

		require.Error(t, err)
		assert.Contains(t, err.Error(), "melee")
	})
}

func TestDefinitionCloneDoesNotAliasNestedData(t *testing.T) {
	original := validDefinition()
	original.Attack.IsOffHandAttack = true
	original.Cost = &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityMovement: 5},
		Pools:    map[coreResources.ResourceKey]int{"ki": 1},
		Requires: map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}
	original.Attack.Weapon.OffHandWeaponRef = refs.Weapons.Dagger()
	original.Attack.OnHitStatuses = []combatActions.StatusGiving{{ID: "prone", With: map[string]any{"duration": 1}}}
	original.Attack.OnHitSave = saves.NewSaveGate(abilities.STR, 11)

	clone := original.Clone()
	clone.Attack.IsOffHandAttack = false
	clone.Cost.Slots[coreCombat.ActionStandard] = 2
	clone.Cost.Capacity[combat.CapacityAttack] = 2
	clone.Cost.Grants[combat.CapacityMovement] = 10
	clone.Cost.Pools["ki"] = 2
	clone.Cost.Requires[combat.CapacityAttack] = 2
	clone.Attack.Ability.Ability = abilities.DEX
	clone.Attack.Weapon.Ref.ID = "rapier"
	clone.Attack.Weapon.OffHandWeaponRef.ID = "club"
	clone.Attack.Damage[0].Properties[0] = damage.DoesNotCrit
	clone.Attack.OnHitStatuses[0].ID = "blinded"
	clone.Attack.OnHitStatuses[0].With["duration"] = 2
	clone.Attack.OnHitSave.Abilities[0] = abilities.DEX

	assert.True(t, original.Attack.IsOffHandAttack)
	assert.Equal(t, 1, original.Cost.Slots[coreCombat.ActionStandard])
	assert.Equal(t, 1, original.Cost.Capacity[combat.CapacityAttack])
	assert.Equal(t, 5, original.Cost.Grants[combat.CapacityMovement])
	assert.Equal(t, 1, original.Cost.Pools["ki"])
	assert.Equal(t, 1, original.Cost.Requires[combat.CapacityAttack])
	assert.Equal(t, abilities.STR, original.Attack.Ability.Ability)
	assert.Equal(t, "longsword", original.Attack.Weapon.Ref.ID)
	assert.Equal(t, "dagger", original.Attack.Weapon.OffHandWeaponRef.ID)
	assert.Equal(t, damage.AddsAttackAbilityModifier, original.Attack.Damage[0].Properties[0])
	assert.Equal(t, "prone", original.Attack.OnHitStatuses[0].ID)
	assert.Equal(t, 1, original.Attack.OnHitStatuses[0].With["duration"])
	assert.Equal(t, abilities.STR, original.Attack.OnHitSave.Abilities[0])
}

// onlyItsPrice is the shape Action Surge takes: no profile, a price that
// gives a turn slot.
func onlyItsPrice() combatActions.Definition {
	return combatActions.Definition{
		Ref:  core.Ref{Module: "dnd5e", Type: "features", ID: "action-surge"},
		Name: "Action Surge",
		Cost: &combat.SpendProfile{
			Pools:      map[coreResources.ResourceKey]int{"action-surge": 1},
			GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		},
	}
}

func TestADescriptionMayBeOnlyItsPrice(t *testing.T) {
	t.Run("a price that charges and gives a slot", func(t *testing.T) {
		def := onlyItsPrice()

		require.NoError(t, def.Validate())
		assert.True(t, def.OnlyItsPrice())
	})

	t.Run("a gift that charges nothing is still only its price", func(t *testing.T) {
		// Whether a free gift may be RUN is the runner's rule; this type only
		// says what the description is.
		def := onlyItsPrice()
		def.Cost.Pools = nil

		require.NoError(t, def.Validate())
		assert.True(t, def.OnlyItsPrice())
	})
}

func TestADescriptionThatOnlyBanksMovementIsOnlyItsPrice(t *testing.T) {
	def := combatActions.Definition{
		Ref:  core.Ref{Module: "dnd5e", Type: "features", ID: "step_of_the_wind"},
		Name: "Step of the Wind: Dash",
		Cost: &combat.SpendProfile{
			Slots:  map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Grants: map[combat.CapacityType]int{combat.CapacityMovement: 30},
		},
	}

	require.NoError(t, def.Validate())
	assert.True(t, def.OnlyItsPrice())
}

func TestADescriptionWithAProfileIsNotOnlyItsPriceWhateverItBanks(t *testing.T) {
	def := validDefinition()
	def.Attack = nil
	def.Effect = &combatActions.EffectProfile{To: combatActions.EffectSelf, Status: &combatActions.StatusGiving{ID: "disengaging"}}
	def.Cost = &combat.SpendProfile{
		Slots:  map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Grants: map[combat.CapacityType]int{combat.CapacityMovement: 30},
	}

	require.NoError(t, def.Validate())
	assert.False(t, def.OnlyItsPrice(), "a profile runs it, whatever its cost banks")
}

func TestACostThatChargesAndGrantsNothingIsStillRefused(t *testing.T) {
	def := onlyItsPrice()
	def.Cost = &combat.SpendProfile{}

	err := def.Validate()

	require.EqualError(t, err, "action must populate exactly one profile, or give a turn slot or capacity as its price")
	assert.False(t, def.OnlyItsPrice())
}

func TestADescriptionWithNothingGivenIsRefused(t *testing.T) {
	const sentence = "action must populate exactly one profile, or give a turn slot or capacity as its price"
	costs := map[string]*combat.SpendProfile{
		"no cost": nil,
		"a cost that only charges": {
			Pools: map[coreResources.ResourceKey]int{"ki": 1},
		},
		"a cost that only spends capacity": {
			Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 5},
		},
	}
	for name, cost := range costs {
		t.Run(name, func(t *testing.T) {
			def := onlyItsPrice()
			def.Cost = cost

			err := def.Validate()

			require.Error(t, err)
			assert.Contains(t, err.Error(), sentence)
			assert.False(t, def.OnlyItsPrice())
		})
	}
}

func TestProfilesAreAsTheyWere(t *testing.T) {
	t.Run("one profile is valid and is not only its price, even when its cost gives a slot", func(t *testing.T) {
		def := validDefinition()
		def.Cost.GrantSlots = map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}

		require.NoError(t, def.Validate())
		assert.False(t, def.OnlyItsPrice())
	})

	t.Run("two profiles keep the old sentence", func(t *testing.T) {
		def := validDefinition()
		def.Effect = &combatActions.EffectProfile{}

		err := def.Validate()

		require.EqualError(t, err, "action must populate exactly one profile")
		assert.False(t, def.OnlyItsPrice())
	})

	t.Run("a profile does not make a gift only its price", func(t *testing.T) {
		def := onlyItsPrice()
		profile := validAttackProfile()
		def.Attack = &profile

		assert.False(t, def.OnlyItsPrice())
	})
}

func TestACloneIsStillOnlyItsPrice(t *testing.T) {
	original := onlyItsPrice()

	clone := original.Clone()

	require.NoError(t, clone.Validate())
	assert.True(t, clone.OnlyItsPrice())

	clone.Cost.GrantSlots[coreCombat.ActionStandard] = 2
	clone.Cost.GrantSlots[coreCombat.ActionBonus] = 1
	assert.Equal(t, map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}, original.Cost.GrantSlots)
}

func TestABadGiftIsTheCostsRefusal(t *testing.T) {
	// The profile rule runs first and a gift counts toward it, so a malformed
	// gift reaches the cost's own check and an author reads what is wrong with
	// the gift, not a complaint about a missing profile.
	def := onlyItsPrice()
	def.Cost.GrantSlots = map[coreCombat.ActionType]int{coreCombat.ActionMovement: 1}

	err := def.Validate()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "action cost is invalid")
	assert.Contains(t, err.Error(), "slot grant keyed to")
	assert.NotContains(t, err.Error(), "exactly one profile")
}
