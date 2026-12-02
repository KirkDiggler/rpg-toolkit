// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// unreadableRows are rows of a sheet that own something this build cannot
// read. Each is built fresh so a test may keep it.
func unreadableRows(t *testing.T) map[string]struct {
	row  InventoryItemData
	says string
} {
	t.Helper()
	unknownFormat := copyOf(t, "taken-1", "the-mad-king", keyDescription())
	unknownFormat.Format = 2
	noStamp := copyOf(t, "taken-1", "the-mad-king", keyDescription())
	noStamp.From = magicitems.Stamp{}
	bothAuthored := copyOf(t, "taken-1", "the-mad-king", keyDescription())

	type unreadable = struct {
		row  InventoryItemData
		says string
	}
	return map[string]unreadable{
		"an authored copy in a format this build does not know": {InventoryItemData{Authored: &unknownFormat}, "format 2"},
		"an authored copy with no stamp":                        {InventoryItemData{Authored: &noStamp}, "copied from"},
		"a row that is both shapes": {InventoryItemData{
			Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1, Authored: &bothAuthored}, "both"},
		"a rulebook row this build's catalogue does not know": {
			InventoryItemData{Type: shared.EquipmentTypeItem, ID: "a-thing-from-a-newer-catalogue", Quantity: 3},
			"a-thing-from-a-newer-catalogue"},
	}
}

// A lenient load never throws away a thing a character owns: it refuses the
// sheet, naming the row, as the strict load does. The caller's data still holds
// the row, and no sheet comes back for a save to write without it.
func TestALenientLoadRefusesASheetWhoseInventoryHoldsARowItCannotRead(t *testing.T) {
	for name, tc := range unreadableRows(t) {
		t.Run(name, func(t *testing.T) {
			d := fighterData()
			d.Inventory = append(d.Inventory, tc.row)
			before := len(d.Inventory)

			lenient, err := LoadFromData(context.Background(), d, events.NewEventBus())
			require.Error(t, err)
			assert.Nil(t, lenient)
			assert.Contains(t, err.Error(), tc.says)
			assert.Contains(t, err.Error(), "inventory row 1", "the refusal names the row")
			assert.Len(t, d.Inventory, before, "the data handed in still holds the row")

			_, strictErr := Load(context.Background(), d)
			require.Error(t, strictErr, "the strict load still refuses")
		})
	}
}

func TestALenientLoadRefusesASecondCopyOfOneAuthoredId(t *testing.T) {
	d := fighterData()
	d.Inventory = append(d.Inventory, authoredRows(
		copyOf(t, "taken-1", "the-mad-king", keyDescription()),
		copyOf(t, "taken-1", "the-hollow", keyDescription()),
	)...)

	c, err := LoadFromData(context.Background(), d, events.NewEventBus())
	require.Error(t, err)
	assert.Nil(t, c)
	assert.Contains(t, err.Error(), `"taken-1"`)
	assert.Len(t, d.Inventory, 3)
}

// A readable row beside the unreadable one is unaffected: take the unreadable
// row out and the same sheet loads, is usable, and saves what it holds.
func TestAReadableRowBesideAnUnreadableOneLoadsOnceTheOtherIsGone(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "taken-1", "the-mad-king", keyDescription())))
	bad := copyOf(t, "taken-2", "the-mad-king", keyDescription())
	bad.Format = 2
	d.Inventory = append(d.Inventory, InventoryItemData{Authored: &bad})

	_, err := LoadFromData(context.Background(), d, events.NewEventBus())
	require.Error(t, err)

	d.Inventory = d.Inventory[:2]
	c, err := LoadFromData(context.Background(), d, events.NewEventBus())
	require.NoError(t, err)
	assert.True(t, holdsAuthored(t, c, "the-mad-king", "brass-key"))
	assert.True(t, hasRulebook(t, c, shared.EquipmentTypeWeapon, "longsword", 1))
	saved, err := c.ToData()
	require.NoError(t, err)
	assert.Len(t, saved.Inventory, 2)
}

// A row that owns nothing is still dropped, with a warning that names it.
func TestALenientLoadStillDropsARowThatOwnsNothing(t *testing.T) {
	for name, row := range map[string]InventoryItemData{
		"a nonpositive count": {Type: shared.EquipmentTypeWeapon, ID: "handaxe", Quantity: 0},
		"neither shape":       {},
	} {
		t.Run(name, func(t *testing.T) {
			d := fighterData()
			d.Inventory = append(d.Inventory, row)

			c, err := LoadFromData(context.Background(), d, events.NewEventBus())
			require.NoError(t, err)
			saved, err := c.ToData()
			require.NoError(t, err)
			assert.Equal(t, fighterData().Inventory, saved.Inventory)
		})
	}
}
