// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// WornSlots are the slots an item with its own record may name. The other
// three slots, the hands and the armour, are read as weapons and armour from
// the rulebook's catalogue, so an item's id there would read as nothing.
func WornSlots() []InventorySlot {
	return []InventorySlot{SlotCloak, SlotAmulet, SlotRingLeft, SlotRingRight, SlotBelt, SlotHelm, SlotBoots}
}

// acceptItem is what both AddItem and the load refuse beside
// [magicitems.Data.Validate]: a slot that is not a worn slot, and an id that
// is an id of the rulebook's catalogue.
func acceptItem(item magicitems.Data) error {
	if err := item.Validate(); err != nil {
		return rpgerr.Wrap(err, "item is not valid")
	}
	worn := WornSlots()
	for _, slot := range item.Description.Slots {
		if !slices.Contains(worn, InventorySlot(slot)) {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"item %q names slot %q, which is not a worn slot: the hands and the armour are read as weapons and armour from the equipment catalogue",
				item.ID, slot)
		}
	}
	if _, err := equipment.GetByID(item.ID); err == nil {
		return rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"item id %q is an id of the equipment catalogue: an item with its own record needs an id of its own", item.ID)
	}
	return nil
}

// AddItem puts an item with its own record on saved data, as
// [AddInventoryItem] puts a catalogue row there. The item is copied. It is
// refused when it is not valid, names a slot that is not a worn slot, has the
// id of an item already owned, or has an id of the equipment catalogue.
func AddItem(data *Data, item magicitems.Data) error {
	if data == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "character data is required")
	}
	if err := acceptItem(item); err != nil {
		return err
	}
	for _, row := range data.Inventory {
		if row.Authored != nil && row.Authored.ID == item.ID {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument, "item %q is already owned", item.ID)
		}
	}
	owned := item.Clone()
	data.Inventory = append(data.Inventory, InventoryItemData{Authored: &owned})
	return nil
}

// RemoveItem takes an item off saved data and returns it as it was, count and
// all. Any slot holding it is cleared. An id not owned is refused.
func RemoveItem(data *Data, id string) (magicitems.Data, error) {
	if data == nil {
		return magicitems.Data{}, rpgerr.New(rpgerr.CodeInvalidArgument, "character data is required")
	}
	for i, row := range data.Inventory {
		if row.Authored == nil || row.Authored.ID != id {
			continue
		}
		owned := *row.Authored
		data.Inventory = slices.Delete(slices.Clone(data.Inventory), i, i+1)
		for slot, held := range data.EquipmentSlots {
			if held == id {
				delete(data.EquipmentSlots, slot)
			}
		}
		return owned.Clone(), nil
	}
	return magicitems.Data{}, rpgerr.Newf(rpgerr.CodeNotFound, "item %q is not owned", id)
}

// Items returns the items this character owns that keep their own record, as
// copies in id order.
func (c *Character) Items() []magicitems.Data {
	out := make([]magicitems.Data, 0, len(c.items))
	for _, item := range c.items {
		out = append(out, item.Clone())
	}
	slices.SortFunc(out, func(a, b magicitems.Data) int {
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		}
		return 0
	})
	return out
}

// UsedUpItem is one thing the character's own spend used up: it had no slot,
// nothing was left in any of its pools and none of them refills, so it left
// the character's items.
type UsedUpItem struct {
	// ID is the item's id on the sheet, the one it was owned under.
	ID string
	// Name is what a player sees, "Healing draught".
	Name string
}

// UsedUpItemsInput is the question of [Character.UsedUpItems]; it has no
// fields.
type UsedUpItemsInput struct{}

// UsedUpItemsOutput is the answer of [Character.UsedUpItems].
type UsedUpItemsOutput struct {
	// Items are the things used up since this character was loaded, in the
	// order they went, as copies. Empty when nothing was.
	Items []UsedUpItem
}

// UsedUpItems says which owned things this character's own spends used up
// since it was loaded, so a caller is told and never works it out by comparing
// two inventories. A thing is used up when a spend leaves it with no slot,
// nothing in any pool and no pool that refills; it is already gone from
// [Character.Items] and from [Character.ToData] when this answers. A character
// loaded from saved data starts with none. It reads only.
func (c *Character) UsedUpItems(in *UsedUpItemsInput) (*UsedUpItemsOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "used up items input is required")
	}
	return &UsedUpItemsOutput{Items: slices.Clone(c.usedUp)}, nil
}

// ownedItem finds an owned item by id.
func (c *Character) ownedItem(id string) (magicitems.Data, bool) {
	for _, item := range c.items {
		if item.ID == id {
			return item, true
		}
	}
	return magicitems.Data{}, false
}

// slotsAfterWearing is slotsAfterEquip for an item with its own record: the
// slot must be one the item names, an item worn in a second slot moves (it is
// one thing), and a slot holding something else is replaced.
func (c *Character) slotsAfterWearing(slot InventorySlot, item magicitems.Data) (EquipmentSlots, error) {
	if len(item.Description.Slots) == 0 {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument,
			fmt.Sprintf("item %q (%s) is carried, not worn: it has no slot to be worn in", item.ID, item.Description.Name),
			rpgerr.WithMeta("item_id", item.ID),
			rpgerr.WithMeta("slot", slot))
	}
	if !slices.Contains(item.Description.Slots, string(slot)) {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "item cannot be equipped in that slot",
			rpgerr.WithMeta("item_id", item.ID),
			rpgerr.WithMeta("slot", slot))
	}

	next := make(EquipmentSlots, len(c.equipmentSlots)+1)
	for held, id := range c.equipmentSlots {
		if id != item.ID {
			next[held] = id
		}
	}
	next.Set(slot, item.ID)
	return next, nil
}

// HoldsAuthoredItemInput names the authored thing asked about by where it was
// copied from.
type HoldsAuthoredItemInput struct {
	// Site is the site's key.
	Site string
	// Item is the item's id in that site.
	Item string
}

// HoldsAuthoredItemOutput is the answer of [Character.HoldsAuthoredItem].
type HoldsAuthoredItemOutput struct {
	// Holds is true when the sheet holds a thing copied from that site's item.
	Holds bool
}

// HoldsAuthoredItem answers whether this sheet holds an authored thing that
// was copied from the item (Site, Item), worn or carried alike. It reads the
// stamp, so two sites' "brass-key" are never the same key, and it is not the
// instance's id (a key taken from two bodies has two ids). It reads only.
func (c *Character) HoldsAuthoredItem(in *HoldsAuthoredItemInput) (*HoldsAuthoredItemOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "holds authored item input is required")
	}
	for _, item := range c.items {
		if item.From.Site == in.Site && item.From.Item == in.Item {
			return &HoldsAuthoredItemOutput{Holds: true}, nil
		}
	}
	return &HoldsAuthoredItemOutput{}, nil
}

// HasRulebookItemInput names a rulebook thing and how many are wanted.
type HasRulebookItemInput struct {
	// Type and ID name the row of the equipment catalogue.
	Type shared.EquipmentType
	ID   string
	// AtLeast is the count wanted, one or more.
	AtLeast int
}

// HasRulebookItemOutput is the answer of [Character.HasRulebookItem].
type HasRulebookItemOutput struct {
	// Has is true when the sheet holds at least that many.
	Has bool
}

// HasRulebookItem answers whether this sheet holds at least AtLeast of the
// rulebook thing (Type, ID). An authored thing never counts, whatever its id.
// It reads only.
func (c *Character) HasRulebookItem(in *HasRulebookItemInput) (*HasRulebookItemOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "has rulebook item input is required")
	}
	if in.AtLeast < 1 {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "a count of one or more is asked for, got %d", in.AtLeast)
	}
	held := 0
	for _, row := range c.inventory {
		if row.Equipment.EquipmentType() == in.Type && row.Equipment.EquipmentID() == in.ID {
			held += row.Quantity
		}
	}
	return &HasRulebookItemOutput{Has: held >= in.AtLeast}, nil
}

// refuseAuthoredInput refuses an input to a rulebook door that carries an
// authored copy: an authored thing is added with [AddItem], and a row that is
// both shapes is refused.
func refuseAuthoredInput(row InventoryItemData) error {
	if row.Authored == nil {
		return nil
	}
	if row.Type != "" || row.ID != "" || row.Quantity != 0 {
		return rpgerr.New(rpgerr.CodeInvalidArgument, errBothShapes)
	}
	return rpgerr.New(rpgerr.CodeInvalidArgument,
		"an authored thing is not a rulebook row: it is added with AddItem and removed with RemoveItem")
}

const (
	errBothShapes   = "an inventory row is both a rulebook thing and an authored one: a row is a type, an id and a count, or an authored copy, never both"
	errNeitherShape = "an inventory row is neither a rulebook thing nor an authored one: it has no type, id or count and no authored copy"
)

// validateRow refuses a row that is neither shape or both. It is the one door
// of the shape rule, run when a sheet is loaded.
func validateRow(row InventoryItemData) error {
	empty := row.Type == "" && row.ID == "" && row.Quantity == 0
	switch {
	case row.Authored == nil && empty:
		return rpgerr.New(rpgerr.CodeInvalidArgument, errNeitherShape)
	case row.Authored != nil && !empty:
		return rpgerr.New(rpgerr.CodeInvalidArgument, errBothShapes)
	}
	return nil
}
