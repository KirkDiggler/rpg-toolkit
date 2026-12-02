// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

func stampFrom(site, item string) magicitems.Stamp {
	return magicitems.Stamp{Site: site, Item: item, Version: "v1"}
}

// copyOf is an authored thing copied from a site: its id is the instance's.
func copyOf(t *testing.T, id, site string, d magicitems.Description) magicitems.Data {
	t.Helper()
	item, err := magicitems.New(id, d, stampFrom(site, string(d.Ref.ID)))
	require.NoError(t, err)
	return item
}

func holdsAuthored(t *testing.T, c *Character, site, item string) bool {
	t.Helper()
	out, err := c.HoldsAuthoredItem(&HoldsAuthoredItemInput{Site: site, Item: item})
	require.NoError(t, err)
	return out.Holds
}

func hasRulebook(t *testing.T, c *Character, typ shared.EquipmentType, id string, n int) bool {
	t.Helper()
	out, err := c.HasRulebookItem(&HasRulebookItemInput{Type: typ, ID: id, AtLeast: n})
	require.NoError(t, err)
	return out.Has
}

// Test 1: one list, both shapes, saved and loaded.
func TestASheetWithBothKindsOfRowSavesOneListAndLoadsIt(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "taken-1", "the-mad-king", keyDescription())))
	c, err := Load(context.Background(), d)
	require.NoError(t, err)

	saved, err := c.ToData()
	require.NoError(t, err)
	raw, err := json.Marshal(saved)
	require.NoError(t, err)

	var shape map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &shape))
	assert.NotContains(t, shape, "items", "the second list is gone")
	var rows []json.RawMessage
	require.NoError(t, json.Unmarshal(shape["inventory"], &rows))
	require.Len(t, rows, 2, "one list holds both")
	assert.JSONEq(t, `{"type":"weapon","id":"longsword","quantity":1}`, string(rows[0]))
	assert.JSONEq(t, `{"authored":{"id":"taken-1","description":{"ref":"site:items:brass-key","name":"Brass key","slots":null,"grants":null},`+
		`"from":{"site":"the-mad-king","item":"brass-key","version":"v1"},"format":1}}`, string(rows[1]))
	t.Logf("rulebook row: %s", rows[0])
	t.Logf("authored row: %s", rows[1])

	var back Data
	require.NoError(t, json.Unmarshal(raw, &back))
	again, err := Load(context.Background(), &back)
	require.NoError(t, err)
	assert.Equal(t, c.Items(), again.Items())
	assert.True(t, hasRulebook(t, again, shared.EquipmentTypeWeapon, "longsword", 1))
}

// Test 2: neither and both.
func TestARowThatIsNeitherShapeOrBothIsRefusedAtLoadAndAtAdd(t *testing.T) {
	key := copyOf(t, "taken-1", "the-mad-king", keyDescription())
	neither := InventoryItemData{}
	both := InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1, Authored: &key}

	for name, tc := range map[string]struct {
		row  InventoryItemData
		says string
		// ownsNothing: a row that owns nothing is dropped; one that owns something
		// is passed over and makes the character unsaveable.
		ownsNothing bool
	}{"neither": {neither, "neither", true}, "both": {both, "both", false}} {
		t.Run(name+" at load", func(t *testing.T) {
			d := fighterData()
			d.Inventory = append(d.Inventory, tc.row)

			_, err := Load(context.Background(), d)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.says)

			c, err := LoadFromData(context.Background(), d, events.NewEventBus())
			require.NoError(t, err, "the lenient load passes the row over and keeps the rest")
			saved, err := c.ToData()
			if tc.ownsNothing {
				require.NoError(t, err, "a row that owns nothing is dropped, and the sheet stays savable")
				assert.Len(t, saved.Inventory, 1)
				return
			}
			require.Error(t, err, "a row that owns something was passed over: the sheet can never be saved")
			assert.Contains(t, err.Error(), "passed over")
		})
	}

	t.Run("both at add", func(t *testing.T) {
		d := fighterData()
		err := AddInventoryItem(d, both)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "both")
		assert.Len(t, d.Inventory, 1)
	})
	t.Run("an authored row is added with AddItem", func(t *testing.T) {
		d := fighterData()
		err := AddInventoryItem(d, InventoryItemData{Authored: &key})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "AddItem")
		assert.Len(t, d.Inventory, 1)
	})
	t.Run("neither at add", func(t *testing.T) {
		d := fighterData()
		require.Error(t, AddInventoryItem(d, neither))
		assert.Len(t, d.Inventory, 1)
	})
}

// Test 3.
func TestTheRulebookDoorsNeverTouchAnAuthoredRow(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "longsword-copy", "the-mad-king", keyDescription())))
	before := d.Inventory[1]

	rope := InventoryItemData{Type: shared.EquipmentTypeItem, ID: "hempen-rope", Quantity: 1}
	require.NoError(t, AddInventoryItem(d, rope))
	require.NoError(t, AddInventoryItem(d, rope))
	require.Len(t, d.Inventory, 3)
	assert.Equal(t, 2, d.Inventory[2].Quantity, "rulebook rows stack by type and id")
	assert.Equal(t, before, d.Inventory[1])

	require.NoError(t, RemoveInventoryItem(d, rope))
	assert.Equal(t, 1, d.Inventory[2].Quantity)
	require.NoError(t, RemoveInventoryItem(d, rope))
	require.Len(t, d.Inventory, 2)
	assert.Equal(t, before, d.Inventory[1])

	err := RemoveInventoryItem(d, InventoryItemData{Type: shared.EquipmentTypeItem, ID: "longsword-copy", Quantity: 1})
	require.Error(t, err, "an authored id is not a rulebook thing")
	err = AddInventoryItem(d, InventoryItemData{Type: shared.EquipmentTypeItem, ID: "no-such-thing", Quantity: 1})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found in equipment catalog")
	assert.Equal(t, before, d.Inventory[1])
}

// Test 4.
func TestTheAuthoredDoorsNeverTouchARulebookRow(t *testing.T) {
	d := fighterData()
	rulebookBefore := d.Inventory[0]
	unique := keyDescription()
	unique.Unique = true

	require.NoError(t, AddItem(d, copyOf(t, "key", "the-mad-king", unique)))
	require.Len(t, d.Inventory, 2)
	require.NotNil(t, d.Inventory[1].Authored)

	err := AddItem(d, copyOf(t, "key", "the-mad-king", unique))
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"key" is already owned`)
	err = AddItem(d, copyOf(t, "longsword", "the-mad-king", keyDescription()))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "catalogue")
	assert.Len(t, d.Inventory, 2)

	_, err = RemoveItem(d, "longsword")
	require.Error(t, err, "a rulebook row is not an authored thing")
	got, err := RemoveItem(d, "key")
	require.NoError(t, err)
	assert.Equal(t, "key", got.ID)
	assert.Equal(t, []InventoryItemData{rulebookBefore}, d.Inventory)
}

// Test 5.
func TestTheSheetIsAskedWhetherItHasNOfARulebookThing(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddInventoryItem(d, InventoryItemData{Type: shared.EquipmentTypeItem, ID: "hempen-rope", Quantity: 2}))
	require.NoError(t, AddItem(d, copyOf(t, "hempen-rope-copy", "the-mad-king", keyDescription())))
	c, err := Load(context.Background(), d)
	require.NoError(t, err)

	assert.True(t, hasRulebook(t, c, shared.EquipmentTypeItem, "hempen-rope", 2))
	assert.False(t, hasRulebook(t, c, shared.EquipmentTypeItem, "hempen-rope", 3))
	assert.False(t, hasRulebook(t, c, shared.EquipmentTypeWeapon, "hempen-rope", 1), "type must match")
	assert.False(t, hasRulebook(t, c, shared.EquipmentTypeItem, "brass-key", 1), "an authored thing is not a rulebook thing")

	_, err = c.HasRulebookItem(nil)
	require.Error(t, err)
	_, err = c.HasRulebookItem(&HasRulebookItemInput{Type: shared.EquipmentTypeItem, ID: "hempen-rope", AtLeast: 0})
	require.Error(t, err, "a count of one or more")
}

// Test 6.
func TestTheSheetIsAskedWhichAuthoredThingItHoldsBySiteAndItem(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "taken-1", "the-mad-king", keyDescription())))
	require.NoError(t, AddItem(d, copyOf(t, "cloak-1", "the-mad-king", cloakDescription())))
	d.EquipmentSlots[SlotCloak] = "cloak-1"
	c, err := Load(context.Background(), d)
	require.NoError(t, err)

	assert.True(t, holdsAuthored(t, c, "the-mad-king", "brass-key"), "carried")
	assert.True(t, holdsAuthored(t, c, "the-mad-king", "lieutenants-cloak"), "worn")
	assert.False(t, holdsAuthored(t, c, "the-hollow", "brass-key"), "the same item id from another site is not the same key")
	assert.False(t, holdsAuthored(t, c, "the-mad-king", "iron-key"))

	saved, err := c.ToData()
	require.NoError(t, err)
	_, err = RemoveItem(saved, "taken-1")
	require.NoError(t, err)
	after, err := Load(context.Background(), saved)
	require.NoError(t, err)
	assert.False(t, holdsAuthored(t, after, "the-mad-king", "brass-key"), "after it is removed")

	_, err = c.HoldsAuthoredItem(nil)
	require.Error(t, err)
}

// Test 7: the stamp survives, and a row without it is refused at load.
func TestTheStampSurvivesSaveAndLoadAndARowWithoutOneIsRefused(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "taken-1", "the-mad-king", keyDescription())))
	c, err := Load(context.Background(), d)
	require.NoError(t, err)
	saved, err := c.ToData()
	require.NoError(t, err)
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	var back Data
	require.NoError(t, json.Unmarshal(raw, &back))
	again, err := Load(context.Background(), &back)
	require.NoError(t, err)
	got := again.Items()[0]
	assert.Equal(t, stampFrom("the-mad-king", "brass-key"), got.From)
	assert.Equal(t, 1, got.Format)

	for name, mutate := range map[string]func(*magicitems.Data){
		"no stamp":  func(m *magicitems.Data) { m.From = magicitems.Stamp{} },
		"no format": func(m *magicitems.Data) { m.Format = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			bad := fighterData()
			item := copyOf(t, "taken-1", "the-mad-king", keyDescription())
			mutate(&item)
			bad.Inventory = append(bad.Inventory, InventoryItemData{Authored: &item})

			_, err := Load(context.Background(), bad)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "copied from")
			assert.Contains(t, err.Error(), `"taken-1"`)
			require.Error(t, AddItem(fighterData(), item), "and the add door refuses it too")
		})
	}
}

// Test 8: the worth survives.
func TestTheWorthSurvivesSaveAndLoad(t *testing.T) {
	desc := keyDescription()
	worth := currency.FromGold(50)
	desc.Worth = &worth
	d := fighterData()
	require.NoError(t, AddItem(d, copyOf(t, "taken-1", "the-mad-king", desc)))
	c, err := Load(context.Background(), d)
	require.NoError(t, err)
	saved, err := c.ToData()
	require.NoError(t, err)
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	var back Data
	require.NoError(t, json.Unmarshal(raw, &back))
	again, err := Load(context.Background(), &back)
	require.NoError(t, err)

	require.NotNil(t, again.Items()[0].Description.Worth)
	assert.Equal(t, currency.FromGold(50), *again.Items()[0].Description.Worth)
}

// Test 9: the copy is the copy.
func TestAnAuthorsLaterEditNeverReachesACopyTheSheetHolds(t *testing.T) {
	first := magicitems.CompileInput{ID: "brass-key", Authored: json.RawMessage(`{"name": "Brass key", "value": "50 gp"}`)}
	compiled, err := magicitems.Compile(&first)
	require.NoError(t, err)
	d := fighterData()
	item, err := magicitems.New("taken-1", compiled.Description, stampFrom("the-mad-king", "brass-key"))
	require.NoError(t, err)
	require.NoError(t, AddItem(d, item))
	held := d.Inventory[1].Authored.Clone()

	edited, err := magicitems.Compile(&magicitems.CompileInput{
		ID: "brass-key", Authored: json.RawMessage(`{"name": "Golden key", "value": "500 gp", "unique": true}`)})
	require.NoError(t, err)
	assert.Equal(t, "Golden key", edited.Description.Name)

	assert.Equal(t, held, *d.Inventory[1].Authored)
	assert.Equal(t, "Brass key", d.Inventory[1].Authored.Description.Name)
	assert.Equal(t, currency.FromGold(50), *d.Inventory[1].Authored.Description.Worth)
}
