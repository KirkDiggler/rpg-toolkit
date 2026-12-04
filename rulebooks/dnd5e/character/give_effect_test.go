// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// The three things of the issue, as an author writes them.
const (
	potionBlock = `{"name":"Potion of healing","charges":{"max":1},"lets":[{"give":{"heal":"2d4+2"},"cost":{"charges":1}}]}`
	salveBlock  = `{"name":"Salve","charges":{"max":3},"lets":[{"give":{"heal":5},"cost":{"charges":1,"action":"bonus"}}]}`
	cloakBlock  = `{"name":"Mender's cloak","slot":"cloak","charges":{"max":1,"refills":{"on":["short rest"]}},"lets":[{"give":{"heal":"1d10+1"},"cost":{"charges":1,"action":"bonus"}}]}`
)

// effectItem compiles an author's block and makes the owned copy.
func effectItem(t *testing.T, id, block string) magicitems.Data {
	t.Helper()
	out, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: json.RawMessage(block)})
	require.NoError(t, err)
	return newItem(t, id, out.Description)
}

// chosenFaces shows the faces its test chose, in order, one per die.
type chosenFaces struct {
	faces []int
	asked int
}

func (r *chosenFaces) Roll(context.Context, int) (int, error) {
	r.asked++
	face := r.faces[0]
	r.faces = r.faces[1:]
	return face, nil
}

func (r *chosenFaces) RollN(_ context.Context, count, _ int) ([]int, error) {
	r.asked++
	faces := append([]int(nil), r.faces[:count]...)
	r.faces = r.faces[count:]
	return faces, nil
}

// noRoller fails the test when it is asked for a die.
type noRoller struct{ t *testing.T }

func (r noRoller) Roll(context.Context, int) (int, error) {
	r.t.Error("the roller was asked for a die")
	return 0, errors.New("asked")
}

func (r noRoller) RollN(context.Context, int, int) ([]int, error) {
	r.t.Error("the roller was asked for dice")
	return nil, errors.New("asked")
}

var (
	_ dice.Roller = (*chosenFaces)(nil)
	_ dice.Roller = noRoller{}
)

// healEntries are the entries of the character's list that are a heal given by
// a thing.
func healEntries(c *Character) []AvailableAbility {
	var out []AvailableAbility
	for _, a := range c.AvailableAbilities() {
		if a.Ref != nil && *a.Ref == *refs.Actions.Heal() {
			out = append(out, a)
		}
	}
	return out
}

func useHeal(t *testing.T, c *Character, id string) (*actions.Definition, error) {
	t.Helper()
	out, err := c.GrantedAbility(&GrantedAbilityInput{ItemID: id, Grant: "heal"})
	require.NoError(t, err)
	return out.Definition, combat.Pay(c, out.Definition.Cost)
}

// receiveHeal resolves the definition's heal with the roller and publishes it
// for the sheet, as the resolver does; it returns the total.
func receiveHeal(t *testing.T, bus events.EventBus, c *Character, def *actions.Definition, roller dice.Roller) int {
	t.Helper()
	ctx := context.Background()
	ref := def.Ref
	resolved, err := healing.Resolve(ctx, *def.Effect.Healing,
		dnd5eEvents.RollSource{Ref: &ref, Name: def.Name, SourceID: c.GetID()}, roller)
	require.NoError(t, err)
	require.NoError(t, dnd5eEvents.HealingReceivedTopic.On(bus).Publish(ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: c.GetID(), Amount: resolved.Total, Calculation: resolved, Source: string(def.Ref.ID),
	}))
	return resolved.Total
}

// Test 3: a carrier of the potion is offered "Heal" from it, the giver naming
// the potion, at no action; a carried cloak that is not worn is not offered.
func TestACarrierIsOfferedTheHealOfAPotionAtNoActionAndNotAnUnwornCloaks(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), effectItem(t, "potion-1", potionBlock), effectItem(t, "cloak-1", cloakBlock))

	entries := healEntries(c)
	require.Len(t, entries, 1, "the potion's heal is the one offered")
	assert.Equal(t, "Heal", entries[0].Name)
	assert.Equal(t, "Regain 2d4+2 hit points", entries[0].Description)
	require.NotNil(t, entries[0].Giver)
	assert.Equal(t, AbilityGiver{ItemID: "potion-1", ItemName: "Potion of healing", Grant: "heal"}, *entries[0].Giver)
	assert.True(t, entries[0].CanUse)
	assert.Equal(t, coreCombat.ActionFree, entries[0].ActionType)
	assert.Equal(t, TargetKindSelf, entries[0].TargetKind)
	assert.Equal(t, 1, entries[0].ResourceCurrent)

	for _, entry := range entries {
		assert.NotEqual(t, "cloak-1", entry.Giver.ItemID, "an unworn cloak offers nothing")
	}
	require.Contains(t, ownedIDs(c), "cloak-1", "the cloak is owned")
}

// Test 4: the potion is used through the doors a worn item is used through; the
// heal resolved from its definition is the dice plus the bonus, and the potion
// is gone from the saved sheet beside a thing still listed, and named as used up.
func TestAUsedPotionHealsWhatItsDiceAndBonusSayAndIsGone(t *testing.T) {
	bus := events.NewEventBus()
	c := packOwner(t, bus, effectItem(t, "potion-1", potionBlock), keyItem(t, "key-1"))
	require.Equal(t, []string{"key-1", "potion-1"}, savedIDs(t, c), "both are listed before the use")
	before := healEntries(c)
	require.Len(t, before, 1, "the list holds the potion's heal before the use")
	require.Equal(t, 10, c.GetHitPoints())

	def, err := useHeal(t, c, "potion-1")
	require.NoError(t, err)
	assert.Equal(t, 3+2+2, receiveHeal(t, bus, c, def, &chosenFaces{faces: []int{3, 2}}), "the d4s showing 3 and 2, plus 2")
	assert.Equal(t, 17, c.GetHitPoints())

	assert.Equal(t, []string{"key-1"}, savedIDs(t, c), "the potion is gone from what is saved, the key is not")
	assert.Equal(t, []UsedUpItem{{ID: "potion-1", Name: "Potion of healing"}}, usedUp(t, c))
	assert.Empty(t, healEntries(c), "its heal is no longer offered")
}

// Test 5: the salve heals exactly 5 with no die asked; costs a bonus action; two
// charges are left; it is still owned and still offered.
func TestASalveHealsExactlyFiveAndCostsABonusAction(t *testing.T) {
	bus := events.NewEventBus()
	c := packOwner(t, bus, effectItem(t, "salve-1", salveBlock), effectItem(t, "potion-1", potionBlock))
	require.Len(t, healEntries(c), 2)
	require.Equal(t, 1, c.actionEconomy.BonusActionsRemaining, "the turn holds its bonus action before the use")
	_, err := useHeal(t, c, "potion-1")
	require.NoError(t, err)
	require.Equal(t, []UsedUpItem{{ID: "potion-1", Name: "Potion of healing"}}, usedUp(t, c), "the list holds the potion that is used up")

	def, err := useHeal(t, c, "salve-1")
	require.NoError(t, err)
	assert.Equal(t, 5, receiveHeal(t, bus, c, def, noRoller{t: t}))
	assert.Equal(t, 15, c.GetHitPoints())

	assert.Equal(t, 0, c.actionEconomy.BonusActionsRemaining, "it cost the bonus action")
	assert.Equal(t, 2, chargesOf(c, "salve-1"))
	assert.Equal(t, []string{"salve-1"}, ownedIDs(c))
	assert.Equal(t, []UsedUpItem{{ID: "potion-1", Name: "Potion of healing"}}, usedUp(t, c), "the potion is named and the salve, with charges left, is not")
	nextTurn(t, c, 2)
	entries := healEntries(c)
	require.Len(t, entries, 1)
	assert.True(t, entries[0].CanUse)
	assert.Equal(t, 2, entries[0].ResourceCurrent)
}

// Test 6a: two potions are used on one turn, and both pay.
func TestTwoPotionsAreUsedOnOneTurnBecauseTheyCostNoAction(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), effectItem(t, "potion-1", potionBlock), effectItem(t, "potion-2", potionBlock))
	require.Len(t, healEntries(c), 2)

	_, err := useHeal(t, c, "potion-1")
	require.NoError(t, err)
	entries := healEntries(c)
	require.Len(t, entries, 1, "the first is gone")
	assert.True(t, entries[0].CanUse, "the second is still usable on the same turn")
	_, err = useHeal(t, c, "potion-2")
	require.NoError(t, err)

	assert.Equal(t, []UsedUpItem{{ID: "potion-1", Name: "Potion of healing"}, {ID: "potion-2", Name: "Potion of healing"}}, usedUp(t, c))
}

// Test 6b: a second use of a salve on one turn is refused with the character's
// sentence, and its charge is not spent.
func TestASecondSalveOnOneTurnIsRefusedAndSpendsNoCharge(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), effectItem(t, "salve-1", salveBlock))
	require.True(t, healEntries(c)[0].CanUse, "the salve is usable before the first use")
	_, err := useHeal(t, c, "salve-1")
	require.NoError(t, err)
	require.Equal(t, 2, chargesOf(c, "salve-1"), "the first use spent a charge")

	_, err = useHeal(t, c, "salve-1")
	require.Error(t, err)
	assert.Equal(t, "bonus_action: 1 needed, 0 left", err.Error())
	assert.Equal(t, 2, chargesOf(c, "salve-1"), "the refused use spent nothing")
	entries := healEntries(c)
	require.Len(t, entries, 1)
	assert.False(t, entries[0].CanUse)
	assert.NotEmpty(t, entries[0].Reason)
}

// Test 7: the cloak by effect is offered only when worn, heals 1d10+1 for a bonus
// action, and its charge comes back on a short rest as a worn item's does.
func TestTheMendersCloakHealsByEffectWhenWornAndRefillsOnAShortRest(t *testing.T) {
	bus := events.NewEventBus()
	c := wearer(t, classes.Wizard, nil, effectItem(t, "cloak-1", cloakBlock), effectItem(t, "salve-1", salveBlock))
	entries := healEntries(c)
	require.Len(t, entries, 1, "the list holds the salve's heal while the cloak is in the pack")
	require.Equal(t, "salve-1", entries[0].Giver.ItemID)

	require.NoError(t, c.EquipItem(SlotCloak, "cloak-1"))
	entries = healEntries(c)
	require.Len(t, entries, 2, "worn, the cloak's heal is offered beside the salve's")
	var cloak AvailableAbility
	for _, e := range entries {
		if e.Giver.ItemID == "cloak-1" {
			cloak = e
		}
	}
	require.NotNil(t, cloak.Giver)
	assert.Equal(t, coreCombat.ActionBonus, cloak.ActionType)
	assert.Equal(t, "Regain 1d10+1 hit points", cloak.Description)

	def, err := useHeal(t, c, "cloak-1")
	require.NoError(t, err)
	assert.Equal(t, 8, receiveHeal(t, bus, c, def, &chosenFaces{faces: []int{7}}), "the d10 showing 7, plus 1")
	assert.Equal(t, 0, chargesOf(c, "cloak-1"))

	_, err = c.ShortRest(context.Background(), &ShortRestInput{})
	require.NoError(t, err)
	assert.Equal(t, 1, chargesOf(c, "cloak-1"), "a short rest fills it as it fills a worn item's")
}

// A salve used once is saved and loaded: its heal is offered again from the
// loaded sheet with the count the use left, and resolves the same.
func TestASalveKeepsItsHealAndItsCountThroughSaveAndLoad(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), effectItem(t, "salve-1", salveBlock))
	require.Len(t, healEntries(c), 1, "the list holds the salve's heal before the save")
	_, err := useHeal(t, c, "salve-1")
	require.NoError(t, err)

	saved, err := c.ToData()
	require.NoError(t, err)
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"grants":{"heal":{"ability":{"module":"dnd5e","type":"actions","id":"heal"},"parameters":{"bonus":5,"action":"bonus"},"pool":"charges","uses":1}}`)
	assert.Contains(t, string(raw), `"left":{"charges":2}`)
	var back Data
	require.NoError(t, json.Unmarshal(raw, &back))

	bus := events.NewEventBus()
	loaded, err := LoadFromData(context.Background(), &back, bus)
	require.NoError(t, err)
	nextTurn(t, loaded, 1)
	entries := healEntries(loaded)
	require.Len(t, entries, 1)
	assert.True(t, entries[0].CanUse)
	assert.Equal(t, 2, entries[0].ResourceCurrent)
	def, err := useHeal(t, loaded, "salve-1")
	require.NoError(t, err)
	assert.Equal(t, 5, receiveHeal(t, bus, loaded, def, noRoller{t: t}))
}
