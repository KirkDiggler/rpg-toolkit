// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// removeReleasedEquipmentConditions is shared by both equipment mutations.
// Removal happens immediately, so putting the same weapon back cannot revive
// an expired enchantment. It works on pure loaded sheets as well as attached
// sheets; only the latter have an event audience to publish to.
func (c *Character) removeReleasedEquipmentConditions(previous EquipmentSlots) error {
	current := append([]dnd5eEvents.ConditionBehavior(nil), c.conditions...)
	for _, condition := range current {
		bound, ok := condition.(interface{ EquipmentBinding() (string, string) })
		if !ok {
			continue
		}
		slot, itemID := bound.EquipmentBinding()
		if c.equipmentSlots.Get(InventorySlot(slot)) == itemID {
			continue
		}
		// EquipItem can move a single owned copy directly between hands.
		// Preserve that known identity; an explicit UnequipItem supplies no
		// previous slots and is always a release, even if later re-equipped.
		if mover, ok := condition.(interface{ MoveEquipmentBinding(string) }); ok && previous != nil {
			moved := false
			for _, hand := range []InventorySlot{SlotMainHand, SlotOffHand} {
				if c.equipmentSlots.Get(hand) == itemID && previous.Get(hand) != itemID {
					mover.MoveEquipmentBinding(string(hand))
					c.dirty = true
					if c.bus != nil {
						if err := dnd5eEvents.ConditionStateChangedTopic.On(c.bus).Publish(context.Background(), dnd5eEvents.ConditionStateChangedEvent{MemberID: c.id, ConditionRef: condition.Ref()}); err != nil {
							return err
						}
					}
					moved = true
					break
				}
			}
			if moved {
				continue
			}
		}
		address := conditions.ConditionAddressOf(c.id, condition)
		removed := dnd5eEvents.ConditionRemovedEvent{MemberID: c.id, ConditionRef: address.ConditionRef, SourceID: address.SourceID, Reason: "weapon released"}
		if c.bus != nil {
			if err := dnd5eEvents.ConditionRemovedTopic.On(c.bus).Publish(context.Background(), removed); err != nil {
				return err
			}
		} else if err := c.onConditionRemoved(context.Background(), nil, removed); err != nil {
			return err
		}
	}
	return nil
}

// shillelaghStatus is the id of the one rulebook status bound to a held
// weapon: Shillelagh, given with its hand as With["slot"] and the weapon's
// item id as With["item"].
const shillelaghStatus = "shillelagh"

// removeReleasedEquipmentStatuses is removeReleasedEquipmentConditions'
// twin for statuses: a held Shillelagh status whose hand no longer holds its
// item is removed at once, on a pure loaded sheet as on an attached one, so
// putting the weapon back cannot revive it. It stands beside the condition's
// removal while a creature holds both.
//
// One case differs from the condition. When EquipItem moves the one owned
// copy straight into the other hand (previous is non-nil), the condition
// moves its binding; the status cannot, since its hand is a filled hole (the
// status's own rule: it stays on the hand it was given for, and that hand
// cannot put the weapon away, which a caller holding a game asks). The status
// is kept unchanged, so it ends when the weapon leaves the other hand too.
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
