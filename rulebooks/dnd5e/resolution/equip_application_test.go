// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// casterWithASword is the bard, after a real Guidance cast on the hero, handed
// a longsword to put in her main hand.
func (s *CheckApplicationTestSuite) casterWithASword() (caster, hero *character.Data) {
	caster, hero = s.cast(heroID)
	caster.Inventory = append(caster.Inventory,
		character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: eqLongsword, Quantity: 1})

	return caster, hero
}

// TestACasterKeepingGuidanceOnAnotherEquips: with the hero handed in, the
// caster's equip succeeds and both sheets attach together afterwards.
func (s *CheckApplicationTestSuite) TestACasterKeepingGuidanceOnAnotherEquips() {
	caster, hero := s.casterWithASword()

	out, err := Equip(s.ctx, &EquipInput{
		Character: caster, Others: participantsOf([]*character.Data{hero}),
		Slot: character.SlotMainHand, ItemID: eqLongsword,
	})
	s.Require().NoError(err)

	s.Equal(eqLongsword, out.Character.EquipmentSlots.Get(character.SlotMainHand))
	s.bindsTogether(out.Character, hero)
}

// TestEquippingChangesNothingOfTheOthers: the hero is attached but untouched,
// so only the equipper comes back to be saved.
func (s *CheckApplicationTestSuite) TestEquippingChangesNothingOfTheOthers() {
	caster, hero := s.casterWithASword()

	out, err := Equip(s.ctx, &EquipInput{
		Character: caster, Others: participantsOf([]*character.Data{hero}),
		Slot: character.SlotMainHand, ItemID: eqLongsword,
	})
	s.Require().NoError(err)

	s.Require().Len(out.DirtyCharacters, 1)
	s.Equal(bardID, out.DirtyCharacters[0].ID)
	s.True(s.holds(out.DirtyCharacters[0], refs.Conditions.LinkedEffects().String()),
		"the equipper's cast is still on her sheet")
}
