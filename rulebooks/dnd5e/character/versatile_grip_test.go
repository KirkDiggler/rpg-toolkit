// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// versatileTable2014 is the 2014 Player's Handbook weapon table's versatile
// weapons, each with its one-handed die and its versatile (two-handed) die.
var versatileTable2014 = map[weapons.WeaponID][2]string{
	weapons.Quarterstaff: {"1d6", "1d8"},
	weapons.Spear:        {"1d6", "1d8"},
	weapons.Battleaxe:    {"1d8", "1d10"},
	weapons.Longsword:    {"1d8", "1d10"},
	weapons.Trident:      {"1d6", "1d8"},
	weapons.Warhammer:    {"1d8", "1d10"},
}

// armedWith is a sheet trained in every weapon holding main in the main hand
// and off (a weapon id, armor.Shield, or "" for nothing) in the off hand.
func (s *CharacterAttackTestSuite) armedWith(main, off string) *Data {
	equipped := map[InventorySlot]string{}
	if main != "" {
		equipped[SlotMainHand] = main
	}
	if off != "" && off != string(armor.Shield) {
		equipped[SlotOffHand] = off
	}
	data := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial}, equipped)
	if off == string(armor.Shield) {
		data.Inventory = append(data.Inventory, InventoryItemData{
			Type: shared.EquipmentTypeArmor, ID: string(armor.Shield), Quantity: 1,
		})
		data.EquipmentSlots[SlotOffHand] = string(armor.Shield)
	}
	return data
}

// grip is what the attack row says of how the weapon is held, from the same
// definition the strike rolls.
func (s *CharacterAttackTestSuite) grip(definition combatActions.Definition) combatActions.Grip {
	out, err := combatActions.Describe(&combatActions.DescribeInput{Definition: definition})
	s.Require().NoError(err)
	return out.Facts.Grip
}

// Door: AssembleAttack, main hand. Every versatile weapon in the catalogue is
// on the 2014 table, and with the other hand empty it is wielded in two hands:
// it rolls its versatile die, and the row says two-handed.
func (s *CharacterAttackTestSuite) TestVersatile_AnEmptyOtherHandRollsTheVersatileDie() {
	for id, weapon := range weapons.All {
		if !weapon.HasProperty(weapons.PropertyVersatile) {
			continue
		}
		dice, ok := versatileTable2014[id]
		s.Require().True(ok, "%s is versatile but not on the 2014 table", id)

		definition := s.assemble(s.armedWith(string(id), ""), s.mainHand())

		s.Equal(dice[1], definition.Attack.Damage[0].Dice, id)
		s.True(definition.Attack.Weapon.TwoHanded, id)
		s.Equal(combatActions.GripTwoHanded, s.grip(definition), id)
	}
}

// Door: AssembleAttack, main hand. Anything in the other hand (a shield, a
// weapon) leaves a versatile weapon in one hand, rolling its one-handed die.
func (s *CharacterAttackTestSuite) TestVersatile_AnythingInTheOtherHandRollsTheOneHandedDie() {
	for _, off := range []string{string(armor.Shield), string(weapons.Dagger)} {
		for id, dice := range versatileTable2014 {
			definition := s.assemble(s.armedWith(string(id), off), s.mainHand())

			s.Equal(dice[0], definition.Attack.Damage[0].Dice, "%s beside %s", id, off)
			s.False(definition.Attack.Weapon.TwoHanded, "%s beside %s", id, off)
			s.Equal(combatActions.GripOneHanded, s.grip(definition), "%s beside %s", id, off)
		}
	}
}

// Door: AssembleAttack, off hand. The same one reading answers for the
// weapon in the off hand: an empty main hand puts both hands on it, and a
// weapon in the main hand leaves it in one.
func (s *CharacterAttackTestSuite) TestVersatile_TheOffHandGetsTheSameAnswer() {
	alone := s.heroSheet(
		[]proficiencies.Weapon{proficiencies.WeaponSimple},
		map[InventorySlot]string{SlotOffHand: string(weapons.Spear)},
	)
	beside := s.armedWith(string(weapons.Dagger), string(weapons.Spear))
	offHand := &AssembleAttackInput{Slot: SlotOffHand}

	s.Equal("1d8", s.assemble(alone, offHand).Attack.Damage[0].Dice)
	s.Equal("1d6", s.assemble(beside, offHand).Attack.Damage[0].Dice)
}

// Door: AssembleBonusMeleeAttack. The bonus melee attack swings the main
// hand through the same assembly, so it rolls the same die as the attack.
func (s *CharacterAttackTestSuite) TestVersatile_TheBonusMeleeAttackGetsTheSameAnswer() {
	for _, tc := range []struct {
		off  string
		dice string
	}{{"", "1d10"}, {string(armor.Shield), "1d8"}} {
		definition, err := AssembleBonusMeleeAttack(
			s.load(s.armedWith(string(weapons.Longsword), tc.off)), &AssembleBonusMeleeAttackInput{})
		s.Require().NoError(err)

		s.Equal(tc.dice, definition.Attack.Damage[0].Dice, "beside %q", tc.off)
	}
}

// Door: AssembleAttack. Two hands is the versatile die's question only: a
// one-handed weapon with an empty other hand is still held in one hand (so
// Dueling still reads one hand), and an unarmed strike is never held in two
// (so Great Weapon Fighting never rerolls a fist).
func (s *CharacterAttackTestSuite) TestVersatile_OnlyAVersatileWeaponTakesTheSecondHand() {
	rapier := s.assemble(s.armedWith(string(weapons.Rapier), ""), s.mainHand())
	unarmed := s.assemble(s.armedWith("", ""), s.mainHand())

	s.False(rapier.Attack.Weapon.TwoHanded)
	s.Equal("1d8", rapier.Attack.Damage[0].Dice)
	s.False(unarmed.Attack.Weapon.TwoHanded)
	s.Equal(combatActions.GripOneHanded, s.grip(unarmed))
}

// Door: AssembleAttack, main hand. An other hand whose slot names an item
// the inventory does not hold is not empty: something is said to be there,
// so the versatile weapon stays in one hand.
func (s *CharacterAttackTestSuite) TestVersatile_AnOtherHandNamingAMissingItemIsNotEmpty() {
	data := s.armedWith(string(weapons.Longsword), "")
	data.EquipmentSlots[SlotOffHand] = "phantom-buckler"

	definition := s.assemble(data, s.mainHand())

	s.Equal("1d8", definition.Attack.Damage[0].Dice)
	s.False(definition.Attack.Weapon.TwoHanded)
}

// Door: AssembleAttack, a monk's main hand. A monk's quarterstaff with the
// other hand empty rolls its versatile 1d8, above the level-1 Martial Arts
// die (1d4), so the weapon's own die is the higher.
func (s *CharacterAttackTestSuite) TestVersatile_AMonksQuarterstaffInTwoHands() {
	data := s.armedWith(string(weapons.Quarterstaff), "")
	data.ClassID = classes.Monk

	definition := s.assemble(data, s.mainHand())

	s.Equal("1d8", definition.Attack.Damage[0].Dice)
}

// Door: EquipmentView. The sheet's shown main-hand damage is the die the
// attack rolls, for every way the hands can be held.
func (s *CharacterAttackTestSuite) TestVersatile_TheSheetShowsWhatIsRolled() {
	for _, tc := range []struct{ main, off string }{
		{string(weapons.Longsword), ""},
		{string(weapons.Longsword), string(armor.Shield)},
		{string(weapons.Longsword), string(weapons.Dagger)},
		{string(weapons.Spear), ""},
		{string(weapons.Rapier), ""},
		{string(weapons.Greatsword), ""},
	} {
		hero := s.load(s.armedWith(tc.main, tc.off))
		definition, err := AssembleAttack(hero, s.mainHand())
		s.Require().NoError(err)

		shown := hero.EquipmentView().MainHandDamage
		rolled := definition.Attack.Damage[0].Dice
		s.True(strings.HasPrefix(shown, rolled+" "), "%s beside %q: shows %q, rolls %s", tc.main, tc.off, shown, rolled)
	}
}
