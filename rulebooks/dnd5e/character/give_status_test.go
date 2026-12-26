// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// bullsStrengthBlock is the status in the words of the status table, on the
// world's list of the game the tonic is given in; the tonic names it by id.
const bullsStrengthBlock = `{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

const (
	tonicBlock = `{"name":"Bull's tonic","charges":{"max":1},"lets":[{"give":{"status":"bulls-strength","until":{"rounds":10}},"cost":{"charges":1,"action":"bonus"}}]}`
	// tonicForeverBlock is the same tonic with no `until`.
	tonicForeverBlock = `{"name":"Bull's tonic","charges":{"max":1},"lets":[{"give":{"status":"bulls-strength"},"cost":{"charges":1,"action":"bonus"}}]}`
	// cloakStatusBlock is a cloak with a slot that gives the status.
	cloakStatusBlock = `{"name":"Bull's cloak","slot":"cloak","charges":{"max":1},"lets":[{"give":{"status":"bulls-strength"},"cost":{"charges":1}}]}`
)

// bullsGame is the rulebook's game with Bull's strength on the world's list,
// its again written as again.
func bullsGame(t *testing.T, again string) *status.Game {
	t.Helper()
	block := strings.Replace(bullsStrengthBlock, `"again":"refused"`, `"again":"`+again+`"`, 1)
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"bulls-strength": json.RawMessage(block)})
	require.NoError(t, err)
	return game
}

// statusItem compiles a thing that gives Bull's strength in the game that
// has it, and makes the owned copy.
func statusItem(t *testing.T, id, block string) magicitems.Data {
	t.Helper()
	out, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: json.RawMessage(block), Statuses: bullsGame(t, "refused")})
	require.NoError(t, err)
	return newItem(t, id, out.Description)
}

// bullsOwner is [packOwner] owning the thing, reading its statuses in the
// game whose Bull's strength says again.
func bullsOwner(t *testing.T, block, again string) *Character {
	t.Helper()
	c := packOwner(t, events.NewEventBus(), statusItem(t, "tonic-1", block))
	c.ReadStatusesIn(bullsGame(t, again))
	return c
}

// statusEntries are the entries of the character's list that give a status:
// the one reader every absence below is read with.
func statusEntries(c *Character) []AvailableAbility {
	var out []AvailableAbility
	for _, a := range c.AvailableAbilities() {
		if a.Ref != nil && *a.Ref == *refs.Actions.Status() {
			out = append(out, a)
		}
	}
	return out
}

func statusDefinition(t *testing.T, c *Character, id string) *actions.Definition {
	t.Helper()
	out, err := c.GrantedAbility(&GrantedAbilityInput{ItemID: id, Grant: "status"})
	require.NoError(t, err)
	return out.Definition
}

// Test 1: the tonic's holder, carrying it with no slot, is offered a definition
// named for the status, with the status ref, one charge and a bonus action,
// and an effect whose Status carries the id and 10 rounds, and no block.
func TestACarrierOfTheTonicIsOfferedTheStatusItGives(t *testing.T) {
	c := bullsOwner(t, tonicBlock, "refused")

	entries := statusEntries(c)
	require.Len(t, entries, 1, "the tonic's status is the one offered")
	assert.Equal(t, "Bull's strength", entries[0].Name)
	require.NotNil(t, entries[0].Giver)
	assert.Equal(t, AbilityGiver{ItemID: "tonic-1", ItemName: "Bull's tonic", Grant: "status"}, *entries[0].Giver)
	assert.True(t, entries[0].CanUse)
	assert.Equal(t, coreCombat.ActionBonus, entries[0].ActionType)
	assert.Equal(t, TargetKindSelf, entries[0].TargetKind)

	def := statusDefinition(t, c, "tonic-1")
	assert.Equal(t, "dnd5e:actions:status", def.Ref.String())
	assert.Equal(t, "Bull's strength", def.Name)
	require.NotNil(t, def.Cost)
	assert.Equal(t, map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, def.Cost.Slots)
	assert.Len(t, def.Cost.Pools, 1)
	assert.Equal(t, 1, def.Cost.Pools[ItemPoolKey("tonic-1", "charges")], "one charge of the tonic's own count")
	require.NotNil(t, def.Effect)
	assert.Equal(t, actions.EffectSelf, def.Effect.To)
	require.NotNil(t, def.Effect.Status)
	assert.Equal(t, "bulls-strength", def.Effect.Status.ID)
	assert.Equal(t, 10, def.Effect.Status.Rounds)
	raw, err := json.Marshal(def.Effect.Status)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"bulls-strength","rounds":10}`, string(raw), "the giving names the status; the game holds it")
	require.NoError(t, def.Validate())
}

// Test 2: the description says what the status changes, in the status table's
// own say text, and "for 10 rounds"; with no `until`, no rounds are said.
func TestTheDescriptionSaysWhatTheStatusChangesAndForHowManyRounds(t *testing.T) {
	forTen := statusDefinition(t, bullsOwner(t, tonicBlock, "refused"), "tonic-1")
	assert.Equal(t, "advantage on checks, only when the ability is strength, for 10 rounds", forTen.Description)
	assert.Equal(t, 10, forTen.Effect.Status.Rounds, "the reader returns the rounds for the tonic")
	assert.True(t, strings.Contains(forTen.Description, "rounds"), "the reader sees the rounds when until is written")

	forever := statusDefinition(t, bullsOwner(t, tonicForeverBlock, "refused"), "tonic-1")
	assert.Equal(t, "advantage on checks, only when the ability is strength", forever.Description)
	assert.False(t, strings.Contains(forever.Description, "rounds"), "the same reader finds no rounds with no until")
	assert.Zero(t, forever.Effect.Status.Rounds)
}

// Test 3: saved and loaded through the module's own ToData and LoadFromData,
// the definition offered after the load equals the one before it, Status
// included, and the sheet keeps the status's id inside the thing, never its
// block.
func TestTheSheetKeepsTheStatusInsideTheTonicAndOffersTheSameDefinitionAfterTheLoad(t *testing.T) {
	c := bullsOwner(t, tonicBlock, "refused")
	before := statusDefinition(t, c, "tonic-1")
	require.NotNil(t, before.Effect.Status)

	saved, err := c.ToData()
	require.NoError(t, err)
	rows := authoredOf(saved)
	require.Len(t, rows, 1)
	stored, err := json.Marshal(rows[0].Description.Grants["status"])
	require.NoError(t, err)
	assert.JSONEq(t, `{"ability":{"module":"dnd5e","type":"actions","id":"status"},"parameters":{"id":"bulls-strength","until":{"rounds":10},"action":"bonus"},"pool":"charges","uses":1}`, string(stored))

	loaded, err := LoadFromData(context.Background(), saved, events.NewEventBus())
	require.NoError(t, err)
	loaded.ReadStatusesIn(bullsGame(t, "refused"))
	_, err = loaded.StartTurn(context.Background(), &StartTurnInput{TurnNumber: 1, Speed: 30})
	require.NoError(t, err)
	after := statusDefinition(t, loaded, "tonic-1")
	require.NotNil(t, after.Effect.Status)
	assert.Equal(t, before, after)
	beforeJSON, err := json.Marshal(before)
	require.NoError(t, err)
	afterJSON, err := json.Marshal(after)
	require.NoError(t, err)
	assert.Equal(t, string(beforeJSON), string(afterJSON))
	require.Len(t, statusEntries(loaded), 1, "and it is offered from the loaded sheet")
}

// Test 4: a cloak with a slot that gives a status is offered only when worn.
func TestACloakThatGivesAStatusIsOfferedOnlyWhenWorn(t *testing.T) {
	worn := wearer(t, classes.Wizard, map[InventorySlot]string{SlotCloak: "cloak-1"}, statusItem(t, "cloak-1", cloakStatusBlock))
	worn.ReadStatusesIn(bullsGame(t, "refused"))
	require.Len(t, statusEntries(worn), 1, "worn, the cloak's status is offered")
	assert.Equal(t, "cloak-1", statusEntries(worn)[0].Giver.ItemID)

	unworn := wearer(t, classes.Wizard, nil, statusItem(t, "cloak-1", cloakStatusBlock))
	unworn.ReadStatusesIn(bullsGame(t, "refused"))
	assert.Empty(t, statusEntries(unworn), "carried and not worn, it offers nothing, read by the same filter")
	require.Contains(t, ownedIDs(unworn), "cloak-1", "the cloak is owned")
}

// Test 8: a thing that gives a heal, saved before this slice, loads and saves
// byte for byte, and its definition's JSON has no `status` key.
//
// The golden was taken from this same potion on origin/main (6af5b160) before
// this change; ToData stamps the clock but the row carries none.
const potionRowGolden = `{"authored":{"id":"potion-1","description":{"ref":"site:items:potion-1","name":"Potion of healing","slots":null,"pools":{"charges":{"maximum":1}},"grants":{"heal":{"ability":{"module":"dnd5e","type":"actions","id":"heal"},"parameters":{"dice":"2d4","bonus":2},"pool":"charges","uses":1}}},"left":{"charges":1},"from":{"site":"the-site","item":"potion-1","version":"v1"},"format":1}}`

func TestAHealingThingSavedBeforeStillLoadsAndSavesByteForByteWithNoStatusKey(t *testing.T) {
	var row InventoryItemData
	require.NoError(t, json.Unmarshal([]byte(potionRowGolden), &row))
	require.NotNil(t, row.Authored)
	d := sheetOf(classes.Wizard)
	d.HitPoints = 10
	d.Inventory = append(d.Inventory, row)
	c, err := LoadFromData(context.Background(), d, events.NewEventBus())
	require.NoError(t, err)
	_, err = c.StartTurn(context.Background(), &StartTurnInput{TurnNumber: 1, Speed: 30})
	require.NoError(t, err)

	saved, err := c.ToData()
	require.NoError(t, err)
	require.Len(t, saved.Inventory, 1)
	again, err := json.Marshal(saved.Inventory[0])
	require.NoError(t, err)
	assert.Equal(t, potionRowGolden, string(again))

	heal, err := json.Marshal(useHealDefinition(t, c))
	require.NoError(t, err)
	tonic, err := json.Marshal(statusDefinition(t, bullsOwner(t, tonicBlock, "refused"), "tonic-1"))
	require.NoError(t, err)
	assert.Contains(t, string(tonic), `"status":`, "the same reader shows the key on the tonic's definition")
	assert.NotContains(t, string(heal), `"status":`)
}

func useHealDefinition(t *testing.T, c *Character) *actions.Definition {
	t.Helper()
	out, err := c.GrantedAbility(&GrantedAbilityInput{ItemID: "potion-1", Grant: "heal"})
	require.NoError(t, err)
	return out.Definition
}
