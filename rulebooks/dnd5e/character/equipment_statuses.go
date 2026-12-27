// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// shillelaghStatus is the id of the one rulebook status bound to a held
// weapon: Shillelagh, given with its hand as With["slot"] and the weapon's
// item id as With["item"].
const shillelaghStatus = "shillelagh"

// removeReleasedEquipmentStatuses removes a held Shillelagh status whose
// hand no longer holds its item, at once, on a pure loaded sheet as on an
// attached one, so putting the weapon back cannot revive it.
//
// When EquipItem moves the one owned copy straight into the other hand
// (previous is non-nil) the status cannot move with it, since its hand is a
// filled hole (the status's own rule: it stays on the hand it was given for,
// and that hand cannot put the weapon away, which a caller holding a game
// asks). The status is kept unchanged, so it ends when the weapon leaves the
// other hand too.
func (c *Character) removeReleasedEquipmentStatuses(previous EquipmentSlots) {
	kept := c.statuses[:0:0]
	for _, held := range c.statuses {
		if held.ID != shillelaghStatus || !c.releasedFrom(held, previous) {
			kept = append(kept, held)
		}
	}
	if len(kept) != len(c.statuses) {
		c.statuses = kept
		c.dirty = true
	}
}

// releasedFrom says whether held's bound hand no longer holds its item and
// the item did not move straight into the other hand.
func (c *Character) releasedFrom(held status.Data, previous EquipmentSlots) bool {
	slot, _ := held.With["slot"].(string)
	item, _ := held.With["item"].(string)
	if c.equipmentSlots.Get(InventorySlot(slot)) == item {
		return false
	}
	if previous == nil {
		return true
	}
	for _, hand := range []InventorySlot{SlotMainHand, SlotOffHand} {
		if c.equipmentSlots.Get(hand) == item && previous.Get(hand) != item {
			return false
		}
	}
	return true
}
