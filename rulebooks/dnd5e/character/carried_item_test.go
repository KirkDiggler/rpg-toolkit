// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

func keyDescription() magicitems.Description {
	return magicitems.Description{
		Ref:  core.Ref{Module: "site", Type: "items", ID: "brass-key"},
		Name: "Brass key",
	}
}

func keyItem(t *testing.T, id string) magicitems.Data { return newItem(t, id, keyDescription()) }

// The saved bytes of a sheet that wears a cloak: the cloak is an authored row
// of the one inventory list, with its stamp and format. Captured when the
// second list was removed (it was captured on origin/main e4ea9781 for the
// shape before), with the fighter's two row pools added to the sheet when
// every class pool came from a row (rpg-project#1963); UpdatedAt is zeroed
// because ToData stamps the clock.
const fighterWearingACloakJSON = `{"id":"char-1","player_id":"player-1","name":"Serialized","level":1,"proficiency_bonus":2,"levels":[{"level":1,"class_id":"fighter","hit_point_gain":12,"hit_point_method":"max"}],"experience":0,"race_id":"human","class_id":"fighter","background_id":"","ability_scores":{"cha":10,"con":14,"dex":12,"int":10,"str":14,"wis":10},"hit_points":12,"max_hit_points":12,"skills":null,"saving_throws":null,"languages":null,"armor_proficiencies":null,"weapon_proficiencies":null,"tool_proficiencies":null,"inventory":[{"type":"weapon","id":"longsword","quantity":1},{"authored":{"id":"cloak-1","description":{"ref":"site:items:lieutenants-cloak","name":"Lieutenant's cloak","slots":["cloak"],"pools":{"charges":{"maximum":1,"restore_on":["short_rest","long_rest"]}},"grants":{"second-wind":{"ability":{"module":"dnd5e","type":"features","id":"second_wind"},"parameters":{"level":1},"pool":"charges","uses":1}}},"left":{"charges":1},"from":{"site":"the-site","item":"lieutenants-cloak","version":"v1"},"format":1}}],"wallet":{"copper":0},"equipment_slots":{"cloak":"cloak-1","main_hand":"longsword"},"resources":{"hit_dice":{"current":1,"maximum":1,"reset_type":"long_rest"},"second_wind":{"current":1,"maximum":1,"reset_type":"short_rest"}},"created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}`

// Test 8 (e): a sheet with only worn items saves the bytes it always saved.
func TestASheetWearingACloakSavesTheOneListWithItsStamp(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, newItem(t, "cloak-1", cloakDescription())))
	d.EquipmentSlots[SlotCloak] = "cloak-1"
	c, err := Load(context.Background(), d)
	require.NoError(t, err)
	saved, err := c.ToData()
	require.NoError(t, err)
	saved.UpdatedAt = saved.CreatedAt

	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	assert.Equal(t, fighterWearingACloakJSON, string(raw))
}

// Test 1.
func TestASheetTakesACarriedItemAndKeepsItThroughSaveAndLoad(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, keyItem(t, "key-1")))
	require.Len(t, authoredOf(d), 1)

	c, err := Load(context.Background(), d)
	require.NoError(t, err)
	require.Len(t, c.Items(), 1)
	assert.Equal(t, "key-1", c.Items()[0].ID)

	saved, err := c.ToData()
	require.NoError(t, err)
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	var back Data
	require.NoError(t, json.Unmarshal(raw, &back))
	again, err := Load(context.Background(), &back)
	require.NoError(t, err)

	require.Len(t, again.Items(), 1)
	assert.Equal(t, keyItem(t, "key-1"), again.Items()[0])
}

// Test 3.
func TestACarriedItemIsNeverWornAndTheSheetIsUnchanged(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, keyItem(t, "key-1")))
	c, err := Load(context.Background(), d)
	require.NoError(t, err)
	before := c.equipmentSlots.Get(SlotMainHand)

	for _, slot := range append(WornSlots(), SlotMainHand) {
		err := c.EquipItem(slot, "key-1")
		require.Error(t, err, string(slot))
		assert.Contains(t, err.Error(), "is carried, not worn", string(slot))
		assert.Contains(t, err.Error(), `"key-1"`)
	}
	assert.Equal(t, before, c.equipmentSlots.Get(SlotMainHand))
	for _, slot := range append(WornSlots(), SlotMainHand) {
		assert.NotEqual(t, "key-1", c.equipmentSlots.Get(slot))
	}
}

// Test 4: each reader that walks the items passes over a carried item.
func TestACarriedItemOffersNoAbilityAndHoldsNoPool(t *testing.T) {
	ctx := context.Background()
	c := wearer(t, classes.Fighter, nil, keyItem(t, "key-1"))

	t.Run("activation offers do not list it", func(t *testing.T) {
		for _, a := range c.AvailableAbilities() {
			assert.Nil(t, a.Giver, "no ability is given by the key")
		}
	})
	t.Run("granted ability refuses it as not worn", func(t *testing.T) {
		_, err := c.GrantedAbility(&GrantedAbilityInput{ItemID: "key-1", Grant: "anything"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is not equipped")
	})
	t.Run("a rest touches nothing", func(t *testing.T) {
		_, err := c.ShortRest(ctx, &ShortRestInput{})
		require.NoError(t, err)
		_, err = c.LongRest(ctx)
		require.NoError(t, err)
		assert.Equal(t, keyItem(t, "key-1"), c.Items()[0])
	})
	t.Run("the status view lists no resource for it", func(t *testing.T) {
		sv, err := c.StatusView(nil)
		require.NoError(t, err)
		for _, r := range sv.View.Resources {
			assert.NotContains(t, string(r.Key), "key-1")
		}
	})
	t.Run("the equipment view lists it, carried: no kind, no slot, no line", func(t *testing.T) {
		ev := c.EquipmentView()
		var row *EquippedItemView
		for i := range ev.Items {
			if ev.Items[i].ItemID == "key-1" {
				row = &ev.Items[i]
			}
		}
		require.NotNil(t, row)
		assert.True(t, row.Custom)
		assert.Empty(t, row.Kind)
		assert.Empty(t, row.SlotKeys)
		assert.Empty(t, row.StatLine)
		assert.Empty(t, ev.Equipped, "nothing is worn")
		assert.Equal(t, []string{"main_hand", "off_hand", "armor"}, slotKeysOf(ev), "it adds no slot to the sheet")
	})
}

// Test 5.
func TestASecondCarriedItemWithTheSameIdIsRefused(t *testing.T) {
	d := fighterData()
	unique := keyDescription()
	unique.Unique = true
	require.NoError(t, AddItem(d, newItem(t, "key", unique)))

	err := AddItem(d, newItem(t, "key", unique))
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"key" is already owned`)
	assert.Len(t, authoredOf(d), 1)
}

// Test 6.
func TestRemoveItemTakesACarriedItemAndRefusesOneNotOwned(t *testing.T) {
	d := fighterData()
	require.NoError(t, AddItem(d, keyItem(t, "key-1")))

	got, err := RemoveItem(d, "key-1")
	require.NoError(t, err)
	assert.Equal(t, keyItem(t, "key-1"), got)
	assert.Empty(t, authoredOf(d))

	_, err = RemoveItem(d, "key-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"key-1" is not owned`)
}
