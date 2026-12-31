// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// SheetFacts is what the character's sheet says for its held statuses'
// sheet questions ([status.ReadSheet], [status.RulebookSheet]), in one
// call:
//   - Armored: armor, not a shield, occupies the armor slot; always said;
//   - Shield: a shield is in either hand ([Character.HasShieldEquipped]);
//     always said;
//   - Sheet: the sheet's own armor class before any status or condition,
//     the total of [Character.SheetAC];
//   - Speed: the race's walking speed before any status
//     ([Character.GetSpeed]); the speed now is [status.SheetRead].Speed;
//   - Numbers: the character's own numbers ([Character.Numbers]).
//
// The sheet saves no game: for these questions the caller that holds one
// asks ([Character.ReadStatusesIn] is the runtime game the sheet's own
// limits are read in). What the hands wield, for [status.ReadWield], is
// [Character.Wielded]. It reads the sheet only and cannot fail; the Numbers
// map is the caller's.
func (c *Character) SheetFacts() status.SheetFacts {
	worn := c.GetEquippedSlot(SlotArmor).AsArmor()
	return status.SheetFacts{
		Armored: status.SaidOf(worn != nil && worn.Category != armor.CategoryShield),
		Shield:  status.SaidOf(c.HasShieldEquipped()),
		Sheet:   c.SheetAC().Total,
		Speed:   c.raceSpeed(),
		Numbers: c.Numbers(),
	}
}

// Wielded is one [status.WieldFacts] for each hand holding a weapon, main
// hand first: Slot is the hand ("main_hand", "off_hand"), Item the weapon's
// id as the slot names it, Unarmed false, and MonkWeapon whether the weapon
// is a monk weapon ([weapons.IsMonkWeapon]). A caller asking
// [status.ReadWield] for an attack takes the entry for the attack's hand.
//
// A hand that is empty, holds a shield, or names an item the inventory does
// not hold as a weapon has no entry. The unarmed strike is never in a hand:
// a caller asking for one builds WieldFacts{Unarmed: true} itself. Each call
// returns a new slice, nil when no hand holds a weapon.
func (c *Character) Wielded() []status.WieldFacts {
	var out []status.WieldFacts
	for _, slot := range [...]InventorySlot{SlotMainHand, SlotOffHand} {
		weapon := c.GetEquippedSlot(slot).AsWeapon()
		if weapon == nil {
			continue
		}
		out = append(out, status.WieldFacts{
			Slot:       string(slot),
			Item:       c.equipmentSlots.Get(slot),
			MonkWeapon: weapons.IsMonkWeapon(weapon.ID),
		})
	}
	return out
}

// raceSpeed is [Character.GetSpeed] for a sheet that may name no race the
// catalogue holds (one built in place, not by Load or Finalize): 0 then,
// so [Character.SheetFacts] still cannot fail. The 0 is silent, and making
// it loud is not cheap: SheetFacts is a cannot-fail read used by every
// sheet question in session, and a sheet from Load or Finalize always
// names a known race, since both refuse any other. Only a sheet built in
// place by a test can reach the 0.
func (c *Character) raceSpeed() int {
	if data := races.GetData(c.raceID); data != nil {
		return data.Speed
	}
	return 0
}
