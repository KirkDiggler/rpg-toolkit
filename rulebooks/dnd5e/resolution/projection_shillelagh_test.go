// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// TestAShillelaghWeaponProjectsItsDieAndAbility: a character with WIS 18
// (+4) and STR 16 (+3) holding a club, or a quarterstaff, under Shillelagh
// sees on the projection what the strike swings: the weapon's die becomes
// 1d8 and it swings with Wisdom, the bonus following the modifier. The
// same weapon without the status projects as the sheet has it.
func (s *ProjectionTestSuite) TestAShillelaghWeaponProjectsItsDieAndAbility() {
	for _, item := range []weapons.WeaponID{weapons.Club, weapons.Quarterstaff} {
		s.Run(string(item), func() {
			holding := func(held ...status.Data) *character.Data {
				record := s.barbarian(held...)
				record.AbilityScores[abilities.WIS] = 18
				record.WeaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponSimple}
				// A dagger in the other hand keeps the staff one-handed, so its
				// own die is its one-handed die (a quarterstaff with the other
				// hand empty rolls its versatile d8, which is the spell's).
				record.Inventory = []character.InventoryItemData{
					{Type: shared.EquipmentTypeWeapon, ID: item, Quantity: 1},
					{Type: shared.EquipmentTypeWeapon, ID: weapons.Dagger, Quantity: 1},
				}
				record.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: item, character.SlotOffHand: weapons.Dagger}
				return record
			}
			project := func(record *character.Data) (ability abilities.Ability, bonus int, dice string) {
				out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
				s.Require().NoError(err)
				s.Require().NotEmpty(out.Actions)
				attack := out.Actions[0].Attack
				s.Require().NotNil(attack.Ability)
				s.Require().NotEmpty(attack.Damage)
				return attack.Ability.Ability, attack.AttackBonus, attack.Damage[0].Dice
			}

			plainAbility, plainBonus, plainDice := project(holding())
			s.Equal(abilities.STR, plainAbility, "without the status the weapon swings with Strength")
			s.NotEqual("1d8", plainDice, "precondition: the sheet's die is not the spell's")

			shillelagh := status.Data{ID: "shillelagh", With: map[string]any{
				"slot": string(character.SlotMainHand), "item": item, "ability": "wis"}}
			ability, bonus, dice := project(holding(shillelagh))
			s.Equal(abilities.WIS, ability, "under Shillelagh it swings with Wisdom")
			s.Equal(plainBonus+1, bonus, "the bonus follows the modifier: +4 for +3")
			s.Equal("1d8", dice, "and its die is the spell's")
		})
	}
}
