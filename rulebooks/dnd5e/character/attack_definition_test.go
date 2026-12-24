// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

type CharacterAttackTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestAssembleAttackSuite(t *testing.T) {
	suite.Run(t, new(CharacterAttackTestSuite))
}

func (s *CharacterAttackTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *CharacterAttackTestSuite) heroSheet(
	profs []proficiencies.Weapon, equipped map[InventorySlot]string,
) *Data {
	inventory := make([]InventoryItemData, 0, len(equipped))
	slots := EquipmentSlots{}
	for slot, id := range equipped {
		inventory = append(inventory, InventoryItemData{
			Type: shared.EquipmentTypeWeapon, ID: id, Quantity: 1,
		})
		slots[slot] = id
	}

	return &Data{
		ID:       "hero",
		PlayerID: "player-1",
		Name:     "Grog",
		Level:    1,
		ClassID:  classes.Fighter,
		RaceID:   races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16,
			abilities.DEX: 14,
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 12,
			abilities.CHA: 8,
		},
		HitPoints:           14,
		MaxHitPoints:        14,
		ProficiencyBonus:    2,
		WeaponProficiencies: profs,
		Inventory:           inventory,
		EquipmentSlots:      slots,
	}
}

func (s *CharacterAttackTestSuite) martialHero() *Data {
	return s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		map[InventorySlot]string{SlotMainHand: string(weapons.Longsword)},
	)
}

func (s *CharacterAttackTestSuite) load(data *Data) *Character {
	character, err := Load(s.ctx, data)
	s.Require().NoError(err)
	return character
}

func (s *CharacterAttackTestSuite) assemble(data *Data, in *AssembleAttackInput) combatActions.Definition {
	definition, err := AssembleAttack(s.load(data), in)
	s.Require().NoError(err)
	return definition
}

func (s *CharacterAttackTestSuite) mainHand() *AssembleAttackInput {
	return &AssembleAttackInput{Slot: SlotMainHand}
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_LongswordCarriesStaticEvidence() {
	cost := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1}}
	definition := s.assemble(s.martialHero(), &AssembleAttackInput{Slot: SlotMainHand, Cost: cost})

	s.Equal(*refs.Weapons.Longsword(), definition.Ref)
	s.Equal("Longsword", definition.Name)
	s.Equal(cost, definition.Cost)
	s.Require().NotNil(definition.Attack)
	s.Equal(combatActions.AttackCategoryWeapon, definition.Attack.Category)
	s.Equal(&combatActions.MeleeDelivery{ReachFeet: 5}, definition.Attack.Delivery.Melee)
	s.Equal(5, definition.Attack.AttackBonus)
	s.Equal(&combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 3}, definition.Attack.Ability)
	s.Equal(refs.Weapons.Longsword(), definition.Attack.Weapon.Ref)
	s.Equal([]damage.Damage{{
		Dice:       "1d8",
		Type:       damage.Slashing,
		Properties: []damage.Property{damage.AddsAttackAbilityModifier},
	}}, definition.Attack.Damage)
	s.Require().NoError(definition.Validate())
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_LongbowIsRanged() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponMartial},
		map[InventorySlot]string{SlotMainHand: string(weapons.Longbow)},
	)
	cost := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1}}

	definition := s.assemble(data, &AssembleAttackInput{Slot: SlotMainHand, Cost: cost})

	s.Require().NotNil(definition.Attack)
	s.Equal(combatActions.AttackCategoryWeapon, definition.Attack.Category)
	s.Equal(&combatActions.RangedDelivery{NormalFeet: 150, LongFeet: 600}, definition.Attack.Delivery.Ranged)
	s.Equal(abilities.DEX, definition.Attack.Ability.Ability)
	s.Equal(refs.Weapons.Longbow(), definition.Attack.Weapon.Ref)
	s.Equal(cost, definition.Cost)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_ThrownMeleeWeaponRemainsMelee() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple},
		map[InventorySlot]string{SlotMainHand: string(weapons.Dagger)},
	)

	definition := s.assemble(data, s.mainHand())

	s.Equal(&combatActions.MeleeDelivery{ReachFeet: 5}, definition.Attack.Delivery.Melee)
	s.Nil(definition.Attack.Delivery.Ranged)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_FinesseUsesTheBetterAbility() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple},
		map[InventorySlot]string{SlotMainHand: string(weapons.Dagger)},
	)
	data.AbilityScores[abilities.STR] = 10
	data.AbilityScores[abilities.DEX] = 18

	dexterity := s.assemble(data, s.mainHand())
	s.Equal(&combatActions.AbilityContribution{Ability: abilities.DEX, Modifier: 4}, dexterity.Attack.Ability)
	s.Equal(6, dexterity.Attack.AttackBonus)

	data.AbilityScores[abilities.STR] = 18
	data.AbilityScores[abilities.DEX] = 10
	strength := s.assemble(data, s.mainHand())
	s.Equal(&combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 4}, strength.Attack.Ability)
	s.Equal(6, strength.Attack.AttackBonus)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_RangedFinesseMayUseStrength() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple},
		map[InventorySlot]string{SlotMainHand: string(weapons.Dart)},
	)
	data.AbilityScores[abilities.STR] = 18
	data.AbilityScores[abilities.DEX] = 10

	definition := s.assemble(data, s.mainHand())

	s.Equal(&combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 4}, definition.Attack.Ability)
	s.Equal(6, definition.Attack.AttackBonus)
	s.Require().NotNil(definition.Attack.Delivery.Ranged)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_ProficiencyChangesAccuracyOnly() {
	equipped := map[InventorySlot]string{SlotMainHand: string(weapons.Longsword)}
	trained := s.assemble(s.heroSheet([]proficiencies.Weapon{proficiencies.WeaponMartial}, equipped), s.mainHand())
	untrained := s.assemble(s.heroSheet([]proficiencies.Weapon{proficiencies.WeaponSimple}, equipped), s.mainHand())

	s.Equal(2, trained.Attack.AttackBonus-untrained.Attack.AttackBonus)
	s.Equal(trained.Attack.Damage, untrained.Attack.Damage)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_VersatileGripChangesOnlyTheDie() {
	oneHanded := s.assemble(s.martialHero(), s.mainHand())
	twoHanded := s.assemble(s.martialHero(), &AssembleAttackInput{Slot: SlotMainHand, TwoHanded: true})

	s.Equal("1d8", oneHanded.Attack.Damage[0].Dice)
	s.Equal("1d10", twoHanded.Attack.Damage[0].Dice)
	s.Equal(oneHanded.Attack.AttackBonus, twoHanded.Attack.AttackBonus)
	s.False(oneHanded.Attack.Weapon.TwoHanded)
	s.True(twoHanded.Attack.Weapon.TwoHanded)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_TwoHandedPropertyIsStaticEvidence() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponMartial},
		map[InventorySlot]string{SlotMainHand: string(weapons.Greatsword)},
	)

	definition := s.assemble(data, s.mainHand())

	s.True(definition.Attack.Weapon.TwoHanded)
	s.Equal("2d6", definition.Attack.Damage[0].Dice)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_ReachPropertyChangesMeleeReach() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponMartial},
		map[InventorySlot]string{SlotMainHand: string(weapons.Glaive)},
	)

	definition := s.assemble(data, s.mainHand())

	s.Equal(&combatActions.MeleeDelivery{ReachFeet: 10}, definition.Attack.Delivery.Melee)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_EmptyHandIsAnUnarmedStrike() {
	definition := s.assemble(s.heroSheet(nil, nil), s.mainHand())

	s.Equal(*refs.Weapons.UnarmedStrike(), definition.Ref)
	s.Equal("Unarmed Strike", definition.Name)
	s.Equal(5, definition.Attack.AttackBonus, "every character is proficient with unarmed strikes")
	s.Equal(&combatActions.MeleeDelivery{ReachFeet: 5}, definition.Attack.Delivery.Melee)
	s.Equal("1d1", definition.Attack.Damage[0].Dice)
	s.Equal(damage.Bludgeoning, definition.Attack.Damage[0].Type)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_OffHandSwingMayAlsoBeUnarmed() {
	definition := s.assemble(s.heroSheet(nil, nil), &AssembleAttackInput{Slot: SlotOffHand})

	s.Equal(*refs.Weapons.UnarmedStrike(), definition.Ref)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_RecordsTheOtherHandWeapon() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		map[InventorySlot]string{
			SlotMainHand: string(weapons.Longsword),
			SlotOffHand:  string(weapons.Dagger),
		},
	)

	definition := s.assemble(data, s.mainHand())

	s.Equal(refs.Weapons.Dagger(), definition.Attack.Weapon.OffHandWeaponRef)
}

// TestAssembleAttack_WeaponRefIDIsTheEquippedItemID pins the invariant
// Shillelagh's binding rests on: the item ID a hand holds — what attack
// assembly hands WeaponAttackOverride and what a cast stores as the enchanted
// item — is the assembled weapon ref's ID, which is what the frame carries.
// If inventory ever keys a weapon by instance, this fails before the tooltip
// and the swing can disagree.
func (s *CharacterAttackTestSuite) TestAssembleAttack_WeaponRefIDIsTheEquippedItemID() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		map[InventorySlot]string{
			SlotMainHand: string(weapons.Club),
			SlotOffHand:  string(weapons.Dagger),
		},
	)
	hero := s.load(data)

	for _, slot := range []InventorySlot{SlotMainHand, SlotOffHand} {
		definition, err := AssembleAttack(hero, &AssembleAttackInput{Slot: slot})
		s.Require().NoError(err)
		s.Equal(hero.equipmentSlots.Get(slot), definition.Attack.Weapon.Ref.ID, slot)
	}
}

// TestAssembleAttack_RecordsTheSwingingHand: the weapon context names the hand
// the weapon is held in, so a rule bound to one hand can tell them apart.
func (s *CharacterAttackTestSuite) TestAssembleAttack_RecordsTheSwingingHand() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		map[InventorySlot]string{
			SlotMainHand: string(weapons.Longsword),
			SlotOffHand:  string(weapons.Dagger),
		},
	)

	s.Equal(string(SlotMainHand), s.assemble(data, s.mainHand()).Attack.Weapon.Slot)
	s.Equal(string(SlotOffHand), s.assemble(data, &AssembleAttackInput{Slot: SlotOffHand}).Attack.Weapon.Slot)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_PreservesEveryDamagePool() {
	original := weapons.All[weapons.Longsword]
	modified := original
	modified.Damage = []damage.Damage{
		{Dice: "1d8", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}},
		{Dice: "1d4", Type: damage.Fire, Properties: []damage.Property{damage.DoesNotCrit}},
	}
	weapons.All[weapons.Longsword] = modified
	s.T().Cleanup(func() { weapons.All[weapons.Longsword] = original })

	definition := s.assemble(s.martialHero(), s.mainHand())

	s.Equal(modified.Damage, definition.Attack.Damage)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_DoesNotAliasCostOrCatalogDamage() {
	cost := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1}}
	definition := s.assemble(s.martialHero(), &AssembleAttackInput{Slot: SlotMainHand, Cost: cost})

	cost.Capacity[combat.CapacityAttack] = 9
	definition.Attack.Damage[0].Properties[0] = damage.DoesNotCrit
	definition.Attack.Weapon.Ref.ID = "changed"

	s.Equal(1, definition.Cost.Capacity[combat.CapacityAttack])
	fresh := s.assemble(s.martialHero(), s.mainHand())
	s.Equal([]damage.Property{damage.AddsAttackAbilityModifier}, fresh.Attack.Damage[0].Properties)
	s.Equal("longsword", refs.Weapons.Longsword().ID)
}

func (s *CharacterAttackTestSuite) TestAssembleAttack_RefusesUnreadableEquipment() {
	s.Run("corrupt slot", func() {
		data := s.heroSheet(nil, nil)
		data.EquipmentSlots = EquipmentSlots{SlotMainHand: "phantom-blade"}

		_, err := AssembleAttack(s.load(data), s.mainHand())

		s.Require().Error(err)
		s.Contains(err.Error(), "phantom-blade")
		s.Contains(err.Error(), "not in the inventory")
	})

	s.Run("empty non-hand slot", func() {
		_, err := AssembleAttack(s.load(s.heroSheet(nil, nil)), &AssembleAttackInput{Slot: SlotArmor})

		s.Require().Error(err)
		s.Contains(err.Error(), "holds no weapon")
	})

	s.Run("armor in requested slot", func() {
		data := s.heroSheet(nil, nil)
		data.Inventory = append(data.Inventory, InventoryItemData{
			Type: shared.EquipmentTypeArmor, ID: string(armor.Leather), Quantity: 1,
		})
		data.EquipmentSlots[SlotArmor] = string(armor.Leather)

		_, err := AssembleAttack(s.load(data), &AssembleAttackInput{Slot: SlotArmor})

		s.Require().Error(err)
		s.Contains(err.Error(), "holds no weapon")
	})

	s.Run("no slot", func() {
		_, err := AssembleAttack(s.load(s.martialHero()), &AssembleAttackInput{})
		s.Require().Error(err)
	})

	s.Run("nil inputs", func() {
		_, err := AssembleAttack(nil, s.mainHand())
		s.Require().Error(err)
		_, err = AssembleAttack(s.load(s.martialHero()), nil)
		s.Require().Error(err)
	})
}

func (s *CharacterAttackTestSuite) TestOffHandAttackEligibilityRequiresTwoLightMeleeWeapons() {
	tests := []struct {
		name string
		data *Data
		want bool
	}{
		{
			name: "shortsword and scimitar",
			data: s.heroSheet(nil, map[InventorySlot]string{
				SlotMainHand: string(weapons.Shortsword),
				SlotOffHand:  string(weapons.Scimitar),
			}),
			want: true,
		},
		{
			name: "missing off hand",
			data: s.heroSheet(nil, map[InventorySlot]string{
				SlotMainHand: string(weapons.Shortsword),
			}),
		},
		{
			name: "non-light main hand",
			data: s.heroSheet(nil, map[InventorySlot]string{
				SlotMainHand: string(weapons.Rapier),
				SlotOffHand:  string(weapons.Scimitar),
			}),
		},
		{
			name: "light ranged off hand",
			data: s.heroSheet(nil, map[InventorySlot]string{
				SlotMainHand: string(weapons.Shortsword),
				SlotOffHand:  string(weapons.HandCrossbow),
			}),
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			s.Equal(tc.want, CanMakeOffHandAttack(s.load(tc.data)))
		})
	}
}

func (s *CharacterAttackTestSuite) TestOffHandAttackEligibilityRequiresTwoOwnedWeaponUnits() {
	tests := []struct {
		name      string
		inventory []InventoryItemData
		slots     EquipmentSlots
		want      bool
	}{
		{
			name: "one shortsword mapped to both hands",
			inventory: []InventoryItemData{
				{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Shortsword), Quantity: 1},
			},
			slots: EquipmentSlots{
				SlotMainHand: string(weapons.Shortsword),
				SlotOffHand:  string(weapons.Shortsword),
			},
		},
		{
			name: "two shortswords mapped to both hands",
			inventory: []InventoryItemData{
				{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Shortsword), Quantity: 2},
			},
			slots: EquipmentSlots{
				SlotMainHand: string(weapons.Shortsword),
				SlotOffHand:  string(weapons.Shortsword),
			},
			want: true,
		},
		{
			name: "off-hand mapping absent from inventory",
			inventory: []InventoryItemData{
				{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Shortsword), Quantity: 1},
			},
			slots: EquipmentSlots{
				SlotMainHand: string(weapons.Shortsword),
				SlotOffHand:  string(weapons.Scimitar),
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			data := s.heroSheet(nil, nil)
			data.Inventory = tc.inventory
			data.EquipmentSlots = tc.slots

			s.Equal(tc.want, CanMakeOffHandAttack(s.load(data)))
		})
	}
}

func (s *CharacterAttackTestSuite) TestOffHandAttackEligibilityRejectsAShield() {
	data := s.heroSheet(nil, map[InventorySlot]string{
		SlotMainHand: string(weapons.Shortsword),
	})
	data.Inventory = append(data.Inventory, InventoryItemData{
		Type: shared.EquipmentTypeArmor, ID: string(armor.Shield), Quantity: 1,
	})
	data.EquipmentSlots[SlotOffHand] = string(armor.Shield)

	s.False(CanMakeOffHandAttack(s.load(data)))
}

func (s *CharacterAttackTestSuite) TestMartialArtsBonusAttackIsUnarmedWhateverTheHandsHold() {
	const id = "armed-martial-artist"
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		map[InventorySlot]string{
			SlotMainHand: string(weapons.Quarterstaff),
			SlotOffHand:  string(weapons.Scimitar),
		},
	)
	data.ID = id
	data.ClassID = classes.Monk
	martialArts, err := conditions.NewMartialArtsCondition(conditions.MartialArtsInput{
		MemberID: id,
	}).ToJSON()
	s.Require().NoError(err)
	data.Conditions = append(data.Conditions, martialArts)
	// Held as a finalized monk holds it during the statuses wave.
	data.Statuses = append(data.Statuses, status.Data{ID: refs.Conditions.MartialArts().ID})
	monk := s.load(data)

	cost, err := CostOfMartialArtsBonusAttack(monk)
	s.Require().NoError(err)
	s.Require().NoError(cost.Validate())
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, cost.Slots)
	s.Equal(map[combat.CapacityType]int{combat.CapacityMartialArtsBonusAttack: 1}, cost.Capacity)

	definition, err := AssembleMartialArtsBonusAttack(
		monk, &AssembleMartialArtsBonusAttackInput{Cost: cost},
	)

	s.Require().NoError(err)
	s.Equal(*refs.Weapons.UnarmedStrike(), definition.Ref)
	s.Equal("Unarmed Strike", definition.Name)
	s.Equal(cost, definition.Cost)
	s.Require().NotNil(definition.Attack)
	s.Equal(refs.Weapons.UnarmedStrike(), definition.Attack.Weapon.Ref)
	s.False(definition.Attack.IsOffHandAttack,
		"Martial Arts is unarmed, not a two-weapon attack that drops the positive modifier")
	s.Equal([]damage.Property{damage.AddsAttackAbilityModifier}, definition.Attack.Damage[0].Properties)
	s.Require().NoError(definition.Validate())
}

func (s *CharacterAttackTestSuite) TestMartialArtsBonusAttackRevalidatesTheFeature() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple},
		map[InventorySlot]string{SlotMainHand: string(weapons.Quarterstaff)},
	)
	data.ClassID = classes.Monk
	monkWithoutMartialArts := s.load(data)

	_, err := CostOfMartialArtsBonusAttack(monkWithoutMartialArts)
	s.Require().Error(err)
	s.Contains(err.Error(), "Martial Arts")

	_, err = AssembleMartialArtsBonusAttack(
		monkWithoutMartialArts,
		&AssembleMartialArtsBonusAttackInput{Cost: &combat.SpendProfile{}},
	)
	s.Require().Error(err)
	s.Contains(err.Error(), "Martial Arts")
}

func (s *CharacterAttackTestSuite) TestAssembleOffHandAttackUsesTheOffHandWeapon() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponMartial},
		map[InventorySlot]string{
			SlotMainHand: string(weapons.Shortsword),
			SlotOffHand:  string(weapons.Scimitar),
		},
	)
	cost := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Capacity: map[combat.CapacityType]int{
			combat.CapacityOffHandAttack: 1,
		},
	}

	definition, err := AssembleOffHandAttack(s.load(data), &AssembleOffHandAttackInput{Cost: cost})

	s.Require().NoError(err)
	s.Equal(*refs.Weapons.Scimitar(), definition.Ref)
	s.Equal(cost, definition.Cost)
	s.True(definition.Attack.IsOffHandAttack)
	s.Equal(refs.Weapons.Scimitar(), definition.Attack.Weapon.Ref)
	s.Require().NotNil(definition.Attack.Delivery.Melee)
	s.Require().NoError(definition.Validate())
}

func (s *CharacterAttackTestSuite) TestAssembleOffHandAttackRevalidatesEquipment() {
	data := s.heroSheet(nil, map[InventorySlot]string{
		SlotMainHand: string(weapons.Rapier),
		SlotOffHand:  string(weapons.Scimitar),
	})

	_, err := AssembleOffHandAttack(s.load(data), &AssembleOffHandAttackInput{})

	s.Require().Error(err)
	s.Contains(err.Error(), "two light melee weapons")
}

func (s *CharacterAttackTestSuite) TestCostOfSwing_FirstSwingNetsTheAttackGrant() {
	fighter := s.load(s.martialHero())

	profile, err := CostOfSwing(fighter)

	s.Require().NoError(err)
	s.Equal(1, profile.Slots[coreCombat.ActionStandard])
	s.NotContains(profile.Capacity, combat.CapacityAttack)
	s.NotContains(profile.Grants, combat.CapacityAttack)
	s.Require().NoError(profile.Validate())
}

func (s *CharacterAttackTestSuite) TestCostOfSwing_ExtraAttackLeavesLaterCapacityBanked() {
	data := s.martialHero()
	data.Level = 5
	data.Levels = syntheticLevels(classes.Fighter, 5)
	fighter := s.load(data)

	profile, err := CostOfSwing(fighter)

	s.Require().NoError(err)
	s.Equal(1, profile.Slots[coreCombat.ActionStandard])
	s.Equal(1, profile.Grants[combat.CapacityAttack])
	s.NotContains(profile.Capacity, combat.CapacityAttack)
}

func (s *CharacterAttackTestSuite) TestCostOfSwing_AlreadyBankedAttackCostsOnlyCapacity() {
	fighter := s.load(s.martialHero())
	_, err := fighter.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	fighter.BankCapacity(combat.CapacityAttack, 1)

	profile, err := CostOfSwing(fighter)

	s.Require().NoError(err)
	s.Equal(1, profile.Capacity[combat.CapacityAttack])
	s.Empty(profile.Slots)
	s.Empty(profile.Grants)
}

func (s *CharacterAttackTestSuite) TestShillelaghBindingSurvivesReloadButNotReleaseOrRecast() {
	data := s.heroSheet([]proficiencies.Weapon{proficiencies.WeaponSimple}, map[InventorySlot]string{SlotMainHand: string(weapons.Club), SlotOffHand: string(weapons.Club)})
	data.AbilityScores[abilities.WIS] = 18
	c := s.load(data)
	bus := events.NewEventBus()
	s.Require().NoError(c.SheetKeeper().Apply(s.ctx, bus))
	cast := func(slot InventorySlot) {
		condition, err := conditions.NewShillelaghCondition(c.id, conditions.ShillelaghConfig{Weapons: []conditions.HeldWeapon{{Slot: string(slot), ItemID: string(weapons.Club)}}, WeaponSlot: string(slot), Ability: abilities.WIS})
		s.Require().NoError(err)
		s.Require().NoError(dnd5eEvents.ConditionAppliedTopic.On(bus).Publish(s.ctx, dnd5eEvents.ConditionAppliedEvent{Target: c, Condition: condition}))
	}
	cast(SlotMainHand)
	attack, err := AssembleAttack(c, &AssembleAttackInput{Slot: SlotMainHand})
	s.Require().NoError(err)
	s.Equal("1d8", attack.Attack.Damage[0].Dice)
	other, err := AssembleAttack(c, &AssembleAttackInput{Slot: SlotOffHand})
	s.Require().NoError(err)
	s.Equal("1d4", other.Attack.Damage[0].Dice)
	reloaded := s.load(mustToData(s.T(), c))
	attack, err = AssembleAttack(reloaded, &AssembleAttackInput{Slot: SlotMainHand})
	s.Require().NoError(err)
	s.Equal("1d8", attack.Attack.Damage[0].Dice)
	cast(SlotOffHand)
	s.Require().Equal(1, heldCount(c.conditions, refs.Conditions.Shillelagh().String()),
		"a recast replaces the binding rather than stacking a second")
	attack, err = AssembleAttack(c, &AssembleAttackInput{Slot: SlotMainHand})
	s.Require().NoError(err)
	s.Equal("1d4", attack.Attack.Damage[0].Dice)
	s.Require().NoError(c.UnequipItem(SlotOffHand))
	s.Empty(c.conditions)
	s.Require().NoError(c.EquipItem(SlotOffHand, string(weapons.Club)))
	other, err = AssembleAttack(c, &AssembleAttackInput{Slot: SlotOffHand})
	s.Require().NoError(err)
	s.Equal("1d4", other.Attack.Damage[0].Dice)
	s.Require().NoError(reloaded.UnequipItem(SlotMainHand))
	s.Empty(reloaded.conditions, "pure loaded sheets also lose the enchantment immediately")
}

func (s *CharacterAttackTestSuite) TestShillelaghFollowsDirectTransferOfOneOwnedWeapon() {
	c := s.load(s.heroSheet([]proficiencies.Weapon{proficiencies.WeaponSimple}, map[InventorySlot]string{SlotMainHand: string(weapons.Club)}))
	condition, err := conditions.NewShillelaghCondition(c.id, conditions.ShillelaghConfig{Weapons: []conditions.HeldWeapon{{Slot: string(SlotMainHand), ItemID: string(weapons.Club)}}, WeaponSlot: string(SlotMainHand), Ability: abilities.WIS})
	s.Require().NoError(err)
	s.Require().NoError(c.addCondition(condition))
	s.Require().NoError(c.EquipItem(SlotOffHand, string(weapons.Club)))
	s.Equal(string(SlotOffHand), condition.Weapon.Slot)
	attack, err := AssembleAttack(c, &AssembleAttackInput{Slot: SlotOffHand})
	s.Require().NoError(err)
	s.Equal("1d8", attack.Attack.Damage[0].Dice)
	s.Require().NoError(c.UnequipItem(SlotOffHand))
	s.Empty(c.conditions)
}

// TestAssembleAttack_CompetingOffersFailClosed: a monk holding a Shillelagh
// club gets two offers for one swing — Martial Arts (the club is a monk
// weapon) and Shillelagh. R22 makes the pick the player's, so with no pick the
// assembly refuses instead of letting sheet order choose a die.
func (s *CharacterAttackTestSuite) TestAssembleAttack_CompetingOffersFailClosed() {
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple},
		map[InventorySlot]string{SlotMainHand: string(weapons.Club)},
	)
	data.ClassID = classes.Monk
	monk := s.load(data)
	martialArts := conditions.NewMartialArtsCondition(conditions.MartialArtsInput{MemberID: monk.id})
	shillelagh, err := conditions.NewShillelaghCondition(monk.id, conditions.ShillelaghConfig{
		Weapons:    []conditions.HeldWeapon{{Slot: string(SlotMainHand), ItemID: string(weapons.Club)}},
		WeaponSlot: string(SlotMainHand),
		Ability:    abilities.WIS,
	})
	s.Require().NoError(err)

	s.Run("one offer assembles", func() {
		s.Require().NoError(monk.addCondition(shillelagh))
		attack, err := AssembleAttack(monk, s.mainHand())
		s.Require().NoError(err)
		s.Equal("1d8", attack.Attack.Damage[0].Dice)
	})

	s.Run("two offers refuse whatever their order", func() {
		s.Require().NoError(monk.addCondition(martialArts))
		_, err := AssembleAttack(monk, s.mainHand())
		s.Require().Error(err)
		s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
		s.ErrorIs(err, ErrConflictingOffers)
		s.Contains(err.Error(), refs.Conditions.MartialArts().String())
		s.Contains(err.Error(), refs.Conditions.Shillelagh().String())

		monk.conditions[0], monk.conditions[1] = monk.conditions[1], monk.conditions[0]
		_, err = AssembleAttack(monk, s.mainHand())
		s.Require().ErrorIs(err, ErrConflictingOffers)
	})
}
