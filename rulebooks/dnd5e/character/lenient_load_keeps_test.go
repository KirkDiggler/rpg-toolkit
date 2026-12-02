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

type unreadableRow struct {
	row  InventoryItemData
	says string
}

// unreadableRows are rows of a sheet that own something this build cannot read.
// Each is built fresh so a test may keep it.
func unreadableRows(t *testing.T) map[string]unreadableRow {
	t.Helper()
	unknownFormat := copyOf(t, "taken-9", "the-mad-king", keyDescription())
	unknownFormat.Format = 2
	noStamp := copyOf(t, "taken-9", "the-mad-king", keyDescription())
	noStamp.From = magicitems.Stamp{}
	bothAuthored := copyOf(t, "taken-9", "the-mad-king", keyDescription())

	return map[string]unreadableRow{
		"an authored copy in a format this build does not know": {InventoryItemData{Authored: &unknownFormat}, "format 2"},
		"an authored copy with no stamp":                        {InventoryItemData{Authored: &noStamp}, "copied from"},
		"a row that is both shapes": {InventoryItemData{
			Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1, Authored: &bothAuthored}, "both"},
		"a rulebook row this build's catalogue does not know": {
			InventoryItemData{Type: shared.EquipmentTypeItem, ID: "a-thing-from-a-newer-catalogue", Quantity: 3},
			"a-thing-from-a-newer-catalogue"},
	}
}

// sheetWithReadableAndOne is a sheet holding one readable authored row (the
// key) and then the unreadable row, at inventory row 2.
func sheetWithReadableAndOne(t *testing.T, bad InventoryItemData) *Data {
	t.Helper()
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "taken-1", "the-mad-king", keyDescription())))
	d.Inventory = append(d.Inventory, bad)
	return d
}

// Test 1 and 2: a load made for reading passes over what it cannot read, names
// it in a warning, keeps reading the rest, and the character that did so can
// never be written back.
func TestALenientLoadPassesOverAnUnreadableRowButTheCharacterCanNeverBeSaved(t *testing.T) {
	for name, tc := range unreadableRows(t) {
		t.Run(name, func(t *testing.T) {
			logs := captureWarnings(t)
			d := sheetWithReadableAndOne(t, tc.row)
			before := len(d.Inventory)

			c, err := LoadFromData(context.Background(), d, events.NewEventBus())
			require.NoError(t, err, "a load made for reading still reads the rest")
			assert.True(t, holdsAuthored(t, c, "the-mad-king", "brass-key"), "the readable row is usable")
			assert.True(t, hasRulebook(t, c, shared.EquipmentTypeWeapon, "longsword", 1))
			assert.Len(t, d.Inventory, before, "the data handed in still holds the row")

			var named bool
			for _, record := range logs.records {
				if a := attrs(record); a["index"] == "2" {
					named = true
					assert.Contains(t, a["reason"], tc.says)
				}
			}
			assert.True(t, named, "a warning names row 2")

			saved, err := c.ToData()
			require.Error(t, err, "what was passed over can never be saved")
			assert.Nil(t, saved)
			assert.Contains(t, err.Error(), "passed over")
			assert.Contains(t, err.Error(), "inventory row 2")
			assert.Contains(t, err.Error(), tc.says)
		})
	}
}

func TestALenientLoadPassesOverASecondCopyOfOneAuthoredIdAndCannotSaveIt(t *testing.T) {
	d := fighterData()
	d.Inventory = append(d.Inventory, authoredRows(
		copyOf(t, "taken-1", "the-mad-king", keyDescription()),
		copyOf(t, "taken-1", "the-hollow", keyDescription()),
	)...)

	c, err := LoadFromData(context.Background(), d, events.NewEventBus())
	require.NoError(t, err)
	assert.Len(t, c.Items(), 1, "the first copy is the one read")
	assert.True(t, holdsAuthored(t, c, "the-mad-king", "brass-key"))
	assert.False(t, holdsAuthored(t, c, "the-hollow", "brass-key"))

	_, err = c.ToData()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "inventory row 2")
	assert.Contains(t, err.Error(), `"taken-1"`)
}

// Test 3: a row that owns nothing is dropped and does not make the character
// unsaveable.
func TestALenientLoadDropsARowThatOwnsNothingAndTheCharacterCanStillBeSaved(t *testing.T) {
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

// Test 4: a clean sheet loaded leniently saves the same data back.
func TestACleanSheetLoadedLenientlySavesTheSameInventoryBack(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "taken-1", "the-mad-king", keyDescription())))

	c, err := LoadFromData(context.Background(), d, events.NewEventBus())
	require.NoError(t, err)
	saved, err := c.ToData()
	require.NoError(t, err)
	assert.Equal(t, d.Inventory, saved.Inventory)
}

// Test 5: the strict load still refuses each of them.
func TestTheStrictLoadStillRefusesEachUnreadableRow(t *testing.T) {
	for name, tc := range unreadableRows(t) {
		t.Run(name, func(t *testing.T) {
			_, err := Load(context.Background(), sheetWithReadableAndOne(t, tc.row))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.says)
		})
	}
}

// Test 6: a passed-over row is never offered, worn, counted, or touched by a
// rest: for the sheet it is not there.
func TestAPassedOverRowIsNeverOfferedWornCountedOrRested(t *testing.T) {
	ctx := context.Background()
	cloak := copyOf(t, "cloak-9", "the-mad-king", cloakDescription())
	cloak.Format = 2
	d := fighterData()
	d.Inventory = append(d.Inventory, InventoryItemData{Authored: &cloak},
		InventoryItemData{Type: shared.EquipmentTypeItem, ID: "a-thing-from-a-newer-catalogue", Quantity: 2})
	d.EquipmentSlots[SlotCloak] = "cloak-9"

	c, err := LoadFromData(ctx, d, events.NewEventBus())
	require.NoError(t, err)

	assert.Empty(t, c.Items(), "held by nothing")
	assert.False(t, c.isWorn("cloak-9"), "a slot that named it names nothing")
	err = c.EquipItem(SlotCloak, "cloak-9")
	require.Error(t, err, "it cannot be worn")
	assert.False(t, holdsAuthored(t, c, "the-mad-king", "lieutenants-cloak"))
	assert.False(t, hasRulebook(t, c, shared.EquipmentTypeItem, "a-thing-from-a-newer-catalogue", 1))
	for _, a := range c.AvailableAbilities() {
		assert.Nil(t, a.Giver, "no ability is offered from it")
	}
	_, err = c.ShortRest(ctx, &ShortRestInput{})
	require.NoError(t, err)
	_, err = c.LongRest(ctx)
	require.NoError(t, err)
	assert.Equal(t, "cloak-9", d.Inventory[1].Authored.ID, "the data handed in is as it was")
	assert.Equal(t, 1, d.Inventory[1].Authored.Left["charges"])
}
