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
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// draughtDescription is a thing used from the pack: no slot, `max` charges,
// and what its carrier may do with it, Second Wind for one charge. It refills
// on the rests named, none when none are named.
func draughtDescription(max int, refillOn ...coreResources.ResetType) magicitems.Description {
	d := cloakDescription()
	d.Ref = core.Ref{Module: "site", Type: "items", ID: "healing-draught"}
	d.Name = "Healing draught"
	d.Slots = nil
	d.Pools = map[string]magicitems.Pool{"charges": {Maximum: max, RestoreOn: refillOn}}
	return d
}

func draught(t *testing.T, id string, max int, refillOn ...coreResources.ResetType) magicitems.Data {
	t.Helper()
	return newItem(t, id, draughtDescription(max, refillOn...))
}

// packOwner loads a level 3 wizard (who has no Second Wind of their own) with
// ten hit points of twenty-eight, owning the items, in a fight on turn 1, on
// the bus the test publishes healing on.
func packOwner(t *testing.T, bus events.EventBus, items ...magicitems.Data) *Character {
	t.Helper()
	d := sheetOf(classes.Wizard)
	d.HitPoints = 10
	for _, item := range items {
		require.NoError(t, AddItem(d, item))
	}
	c, err := LoadFromData(context.Background(), d, bus)
	require.NoError(t, err)
	_, err = c.StartTurn(context.Background(), &StartTurnInput{TurnNumber: 1, Speed: 30})
	require.NoError(t, err)
	return c
}

func nextTurn(t *testing.T, c *Character, number int) {
	t.Helper()
	_, err := c.StartTurn(context.Background(), &StartTurnInput{TurnNumber: number, Speed: 30})
	require.NoError(t, err)
}

// useFromThePack uses the second wind an owned item grants through the doors a
// worn item is used through: the sheet describes the grant, the gate pays its
// cost. It returns the description, for the effect, and the payment's error.
func useFromThePack(t *testing.T, c *Character, id string) (*actions.Definition, error) {
	t.Helper()
	out, err := c.GrantedAbility(&GrantedAbilityInput{ItemID: id, Grant: "second-wind"})
	require.NoError(t, err)
	return out.Definition, combat.Pay(c, out.Definition.Cost)
}

// healFrom resolves the description's healing with every die showing 6 and
// publishes it for the sheet, as the resolver does; it returns the total.
func healFrom(t *testing.T, bus events.EventBus, c *Character, definition *actions.Definition) int {
	t.Helper()
	ctx := context.Background()
	resolved, err := healing.Resolve(ctx, *definition.Effect.Healing,
		dnd5eEvents.RollSource{Ref: refs.Features.SecondWind(), Name: "Second Wind", SourceID: c.GetID()},
		&countingBridgeRoller{face: 6})
	require.NoError(t, err)
	require.NoError(t, dnd5eEvents.HealingReceivedTopic.On(bus).Publish(ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: c.GetID(), Amount: resolved.Total, Calculation: resolved, Source: "second_wind",
	}))
	return resolved.Total
}

func ownedIDs(c *Character) []string {
	ids := []string{}
	for _, item := range c.Items() {
		ids = append(ids, item.ID)
	}
	return ids
}

func savedIDs(t *testing.T, c *Character) []string {
	t.Helper()
	d, err := c.ToData()
	require.NoError(t, err)
	ids := []string{}
	for _, item := range authoredOf(d) {
		ids = append(ids, item.ID)
	}
	return ids
}

func usedUp(t *testing.T, c *Character) []UsedUpItem {
	t.Helper()
	out, err := c.UsedUpItems(&UsedUpItemsInput{})
	require.NoError(t, err)
	return out.Items
}

// Test 3: an owned draught is offered and names the draught as its giver; an
// owned cloak that is not worn is not offered.
func TestACarrierIsOfferedTheDraughtsAbilityAndNotAnUnwornCloaks(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), draught(t, "draught-1", 1), newItem(t, "cloak-1", cloakDescription()))

	entries := secondWindEntries(c)
	require.Len(t, entries, 1, "the draught's second wind is the one offered")
	require.NotNil(t, entries[0].Giver)
	assert.Equal(t, AbilityGiver{ItemID: "draught-1", ItemName: "Healing draught", Grant: "second-wind"}, *entries[0].Giver)
	assert.True(t, entries[0].CanUse)
	assert.Equal(t, 1, entries[0].ResourceCurrent)
	assert.Equal(t, 1, entries[0].ResourceMax)

	for _, entry := range entries {
		assert.NotEqual(t, "cloak-1", entry.Giver.ItemID, "an unworn cloak offers nothing")
	}
	require.Contains(t, ownedIDs(c), "cloak-1", "the cloak is owned")
}

// Test 4: the draught is used through the doors a worn item is used through;
// the effect lands, the draught is gone from the saved sheet, the used-up list
// names it and its ability is no longer offered.
func TestAUsedDraughtHealsAndIsGoneFromTheSheet(t *testing.T) {
	bus := events.NewEventBus()
	c := packOwner(t, bus, draught(t, "draught-1", 1), keyItem(t, "key-1"))
	markSaved(c)
	require.Equal(t, []string{"draught-1", "key-1"}, savedIDs(t, c), "both are listed before the use")
	before := secondWindEntries(c)
	require.Len(t, before, 1, "the list holds the draught's ability before the use")
	require.NotNil(t, before[0].Giver)
	require.Equal(t, "draught-1", before[0].Giver.ItemID)
	require.Equal(t, 10, c.GetHitPoints())

	definition, err := useFromThePack(t, c, "draught-1")
	require.NoError(t, err)
	assert.Equal(t, 7, healFrom(t, bus, c, definition), "the d10 showing 6 plus the level")
	assert.Equal(t, 17, c.GetHitPoints(), "ten hit points and the seven it gave")
	assert.True(t, c.IsDirty())

	assert.Equal(t, []string{"key-1"}, savedIDs(t, c), "the draught is gone from what is saved, the key is not")
	assert.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c))
	assert.Empty(t, secondWindEntries(c), "its ability is no longer offered")

	_, err = c.GrantedAbility(&GrantedAbilityInput{ItemID: "draught-1", Grant: "second-wind"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "is not owned")
}

// Test 5: of two draughts, using one leaves the other whole.
func TestTwoDraughtsOneUsedTheOtherStaysWhole(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), draught(t, "draught-1", 1), draught(t, "draught-2", 1))
	require.Len(t, secondWindEntries(c), 2)

	_, err := useFromThePack(t, c, "draught-1")
	require.NoError(t, err)
	nextTurn(t, c, 2)

	assert.Equal(t, []string{"draught-2"}, ownedIDs(c))
	assert.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c))
	assert.Equal(t, 1, chargesOf(c, "draught-2"))
	entries := secondWindEntries(c)
	require.Len(t, entries, 1)
	assert.Equal(t, "draught-2", entries[0].Giver.ItemID)
	assert.True(t, entries[0].CanUse)
}

// Test 6: a thing with no slot whose pool refills stays at zero and is
// refused, and a rest fills it. The list of what was used up is first shown to
// hold the draught that never refills.
func TestAThingFromThePackWhoseChargeRefillsStaysAtZeroAndComesBack(t *testing.T) {
	c := packOwner(t, events.NewEventBus(),
		draught(t, "draught-1", 1),
		newItem(t, "tonic-1", draughtDescription(1, coreResources.ResetShortRest)))

	_, err := useFromThePack(t, c, "draught-1")
	require.NoError(t, err)
	nextTurn(t, c, 2)
	require.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c), "the list holds the draught that never refills")

	_, err = useFromThePack(t, c, "tonic-1")
	require.NoError(t, err)
	nextTurn(t, c, 3)

	assert.Equal(t, []string{"tonic-1"}, ownedIDs(c), "the tonic is still owned at zero")
	assert.Equal(t, 0, chargesOf(c, "tonic-1"))
	assert.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c), "the tonic is not on the list")
	entries := secondWindEntries(c)
	require.Len(t, entries, 1)
	assert.False(t, entries[0].CanUse)
	assert.Equal(t, "the Healing draught has no charges left", entries[0].Reason)
	assert.Equal(t, 0, entries[0].ResourceCurrent)

	_, err = c.ShortRest(context.Background(), &ShortRestInput{})
	require.NoError(t, err)
	assert.Equal(t, 1, chargesOf(c, "tonic-1"), "a short rest fills it as it fills a worn item's")
	assert.True(t, secondWindEntries(c)[0].CanUse)
}

// Test 7: with two charges, the first use leaves one and the second removes it.
func TestADraughtOfTwoChargesIsGoneOnTheSecondUse(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), draught(t, "draught-0", 1), draught(t, "draught-1", 2))

	_, err := useFromThePack(t, c, "draught-0")
	require.NoError(t, err)
	nextTurn(t, c, 2)
	require.Equal(t, []UsedUpItem{{ID: "draught-0", Name: "Healing draught"}}, usedUp(t, c), "the list holds the one that is used up")

	_, err = useFromThePack(t, c, "draught-1")
	require.NoError(t, err)
	assert.Equal(t, []string{"draught-1"}, ownedIDs(c), "one charge is left")
	assert.Equal(t, 1, chargesOf(c, "draught-1"))
	assert.Equal(t, []UsedUpItem{{ID: "draught-0", Name: "Healing draught"}}, usedUp(t, c), "draught-1 is not on it yet")

	nextTurn(t, c, 3)
	_, err = useFromThePack(t, c, "draught-1")
	require.NoError(t, err)
	assert.Empty(t, ownedIDs(c))
	assert.Equal(t, []UsedUpItem{{ID: "draught-0", Name: "Healing draught"}, {ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c))
}

// Test 8: a worn item whose pool never refills stays, worn, at zero.
func TestAWornItemWhoseChargeNeverRefillsStaysWornAtZero(t *testing.T) {
	d := cloakDescription()
	d.Pools = map[string]magicitems.Pool{"charges": {Maximum: 1}}
	c := wearer(t, classes.Wizard, map[InventorySlot]string{SlotCloak: "cloak-1"},
		newItem(t, "cloak-1", d), draught(t, "draught-1", 1))
	_, err := useFromThePack(t, c, "draught-1")
	require.NoError(t, err)
	nextTurn(t, c, 2)
	require.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c), "the list holds the draught that is used up")
	require.NoError(t, payCloak(t, c, "cloak-1"))
	nextTurn(t, c, 3)

	assert.Equal(t, []string{"cloak-1"}, ownedIDs(c))
	assert.Equal(t, "cloak-1", c.equipmentSlots.Get(SlotCloak), "it is still worn")
	assert.Equal(t, 0, chargesOf(c, "cloak-1"))
	assert.Equal(t, []string{"cloak-1"}, savedIDs(t, c))
	entries := secondWindEntries(c)
	require.Len(t, entries, 1)
	assert.False(t, entries[0].CanUse)
	assert.Equal(t, "the Lieutenant's cloak has no charges left", entries[0].Reason)
	assert.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c), "the draught is named and the cloak is not")
}

// Test 9: a thing used from the pack is not worn, and says so as a key does.
func TestADraughtIsRefusedWhenItIsEquipped(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), draught(t, "draught-1", 1), newItem(t, "cloak-1", cloakDescription()))
	require.NoError(t, c.EquipItem(SlotCloak, "cloak-1"))
	require.Equal(t, "cloak-1", c.equipmentSlots.Get(SlotCloak), "a slot reads what is worn in it")

	for _, slot := range append(WornSlots(), SlotMainHand) {
		err := c.EquipItem(slot, "draught-1")
		require.Error(t, err, string(slot))
		assert.Contains(t, err.Error(), "is carried, not worn", string(slot))
		assert.Contains(t, err.Error(), `"draught-1"`)
		assert.NotEqual(t, "draught-1", c.equipmentSlots.Get(slot))
	}
	assert.Equal(t, "cloak-1", c.equipmentSlots.Get(SlotCloak), "the cloak is still worn")
	var fromPack bool
	for _, entry := range secondWindEntries(c) {
		if entry.Giver.ItemID == "draught-1" {
			fromPack = entry.CanUse
		}
	}
	assert.True(t, fromPack, "it is still offered from the pack")
}

// Test 10: saved and loaded between the two uses, the count is kept and the
// second use still removes the draught.
func TestADraughtOfTwoChargesKeepsItsCountThroughSaveAndLoad(t *testing.T) {
	ctx := context.Background()
	c := packOwner(t, events.NewEventBus(), draught(t, "draught-0", 1), draught(t, "draught-1", 2))
	_, err := useFromThePack(t, c, "draught-0")
	require.NoError(t, err)
	nextTurn(t, c, 2)
	require.Equal(t, []UsedUpItem{{ID: "draught-0", Name: "Healing draught"}}, usedUp(t, c), "before the save the list holds draught-0")
	_, err = useFromThePack(t, c, "draught-1")
	require.NoError(t, err)

	saved, err := c.ToData()
	require.NoError(t, err)
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"left":{"charges":1}`)
	var back Data
	require.NoError(t, json.Unmarshal(raw, &back))

	bus := events.NewEventBus()
	loaded, err := LoadFromData(ctx, &back, bus)
	require.NoError(t, err)
	nextTurn(t, loaded, 1)
	require.Equal(t, []string{"draught-1"}, ownedIDs(loaded))
	require.Equal(t, []string{"draught-1"}, savedIDs(t, loaded), "the saved list holds it before the second use")
	assert.Equal(t, 1, chargesOf(loaded, "draught-1"), "the count is kept")
	assert.Empty(t, usedUp(t, loaded), "what was used up before the save is not this load's")
	require.True(t, secondWindEntries(loaded)[0].CanUse)

	_, err = useFromThePack(t, loaded, "draught-1")
	require.NoError(t, err)
	assert.Empty(t, ownedIDs(loaded))
	assert.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, loaded))
	assert.Empty(t, savedIDs(t, loaded))
}

// A thing used from the pack whose grant costs nothing from a pool has no
// count to run out: it stays for good.
func TestAThingFromThePackWhoseUseCostsNoPoolStaysForGood(t *testing.T) {
	d := draughtDescription(1)
	d.Pools = nil
	g := d.Grants["second-wind"]
	g.Pool, g.Uses = "", 0
	d.Grants["second-wind"] = g
	c := packOwner(t, events.NewEventBus(), newItem(t, "whistle-1", d), draught(t, "draught-1", 1))
	require.Len(t, secondWindEntries(c), 2, "the list is shown to hold the whistle's ability and the draught's")

	_, err := useFromThePack(t, c, "draught-1")
	require.NoError(t, err)
	nextTurn(t, c, 2)
	require.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c), "the list holds the draught that is used up")
	_, err = useFromThePack(t, c, "whistle-1")
	require.NoError(t, err)
	nextTurn(t, c, 3)

	assert.Equal(t, []string{"whistle-1"}, ownedIDs(c))
	assert.Equal(t, []UsedUpItem{{ID: "draught-1", Name: "Healing draught"}}, usedUp(t, c), "the draught is named and the whistle is not")
	require.Len(t, secondWindEntries(c), 1)
	assert.True(t, secondWindEntries(c)[0].CanUse)
}

// The sheet counts a thing used from the pack as it counts a worn item's, and
// not a thing that is only carried.
func TestTheSheetShowsADraughtsCount(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), draught(t, "draught-1", 2), keyItem(t, "key-1"))

	rows := c.wornItemResources()
	require.Len(t, rows, 1, "the key has no count to show")
	assert.Equal(t, ResourceView{
		Key: ItemPoolKey("draught-1", "charges"), Name: "Second Wind · Healing draught", Current: 2, Maximum: 2,
	}, rows[0])
	assert.Equal(t, 2, c.PoolLeft(ItemPoolKey("draught-1", "charges")))
}
