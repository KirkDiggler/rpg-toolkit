// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package kits_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/kits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// bullsStrength is the tonic's status as the status table writes it, on the
// world's list of the game the kit is used in.
const bullsStrength = `{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// glow is a status that holds nothing: only what it does when given.
const glow = `{"name":"Glow","when_given":["fade_out",{"words":"You glow."},"fade_in"]}`

const (
	tonicLets = `[{"give":{"status":"bulls-strength","until":{"rounds":10}},"cost":{"charges":1,"action":"bonus"}}]`
	tonicCost = `, "cost": {"charges": 1}`
)

// worldGame is the rulebook's game with Bull's strength and Glow on the
// world's list.
func worldGame() *status.Game {
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"bulls-strength": json.RawMessage(bullsStrength), "glow": json.RawMessage(glow)})
	if err != nil {
		panic(err)
	}
	return g
}

func compileLets(charges, lets string) (*kits.CompileOutput, error) {
	return kits.Compile(&kits.CompileInput{Holder: statBlockHolder, Charges: json.RawMessage(charges), Lets: json.RawMessage(lets), Statuses: worldGame()})
}

// Test 1, the compile half: the tonic's block is one give-only grant `status`
// of the status ref that carries the id, the until and the action, and never
// the status's block: the game holds it.
func TestTheTonicsBlockCompilesToOneStatusGrantThatCarriesTheStatus(t *testing.T) {
	out, err := compileLets(`{"max": 1}`, tonicLets)
	require.NoError(t, err)
	require.Len(t, out.Kit.Grants, 1)
	grant, ok := out.Kit.Grants["status"]
	require.True(t, ok, "the grant is named for the word `status`")
	assert.Equal(t, *refs.Actions.Status(), grant.Ability)
	assert.Equal(t, "dnd5e:actions:status", grant.Ability.String())
	assert.JSONEq(t, `{"id":"bulls-strength","until":{"rounds":10},"action":"bonus"}`, string(grant.Parameters))
	assert.Equal(t, "charges", grant.Pool)
	assert.Equal(t, 1, grant.Uses)
	require.NoError(t, out.Kit.Validate(statBlockHolder), "the kit the rulebook can run")
}

// Test 5: every refusal of a status give, with its sentence. The positive first:
// the tonic itself compiles, so each refusal below is its one changed word's.
func TestEveryRefusalOfAStatusGiveReadsAsAnAuthorWouldRead(t *testing.T) {
	_, err := compileLets(`{"max": 1}`, tonicLets)
	require.NoError(t, err, "the words written right compile")

	status := `"status": "bulls-strength"`
	paid := `, "cost": {"charges": 1}`
	cases := []struct{ name, charges, lets, want string }{
		{"heal and status together", `{"max": 1}`, `[{"give": {"heal": 5, ` + status + `}` + paid + `}]`,
			"lets[0] `give` writes both `heal` and `status`; it writes one of them: `heal` regains hit points, `status` gives a status that stays"},
		{"neither, with an until", `{"max": 1}`, `[{"give": {"until": {"rounds": 3}}` + paid + `}]`,
			"lets[0] `give` writes neither `heal` nor `status`; write one of them"},
		{"until beside heal", `{"max": 1}`, `[{"give": {"heal": 5, "until": {"rounds": 3}}` + paid + `}]`,
			"lets[0] `give` writes `until` beside `heal`; it goes only with `status`"},
		{"the status's block written in place", `{"max": 1}`, `[{"give": {` + status + `, "defined": ` + bullsStrength + `}` + paid + `}]`,
			"lets[0] `give`: unknown word `defined`; it is one of heal, status, until"},
		{"status that is not text", `{"max": 1}`, `[{"give": {"status": 3}` + paid + `}]`,
			"lets[0] `give.status` is 3; it is the status's id, written as text"},
		{"status the game does not have", `{"max": 1}`, `[{"give": {"status": "bulls-might"}` + paid + `}]`,
			"lets[0] `give.status` is \"bulls-might\", which is not a status of the game: it names the rulebook's or one of the site's `statuses:`"},
		{"a rulebook status with a hole a thing cannot fill", `{"max": 1}`, `[{"give": {"status": "inspired"}` + paid + `}]`,
			"lets[0] `give.status` is \"inspired\", which a thing cannot give: a thing's giving fills only who gives it and its link (inspired: nothing given for \"$die\")"},
		{"a rulebook status with a number a thing cannot give", `{"max": 1}`, `[{"give": {"status": "raging"}` + paid + `}]`,
			"lets[0] `give.status` is \"raging\", which a thing cannot give: a thing's giving fills only who gives it and its link (raging: effect \"hits harder\" reads \"damage_bonus\", which only its giving supplies, and the giving does not carry it)"},
		{"until beside a rulebook status", `{"max": 1}`, `[{"give": {"status": "dodging", "until": {"rounds": 3}}` + paid + `}]`,
			"lets[0] `give.until` is written beside \"dodging\", a rulebook status, which counts its own rounds: remove `until`"},
		{"rounds zero", `{"max": 1}`, `[{"give": {` + status + `, "until": {"rounds": 0}}` + paid + `}]`,
			"lets[0] `give.until.rounds` is 0; it is a whole number from 1 to 1000"},
		{"rounds over", `{"max": 1}`, `[{"give": {` + status + `, "until": {"rounds": 1001}}` + paid + `}]`,
			"lets[0] `give.until.rounds` is 1001; it is a whole number from 1 to 1000"},
		{"rounds not a number", `{"max": 1}`, `[{"give": {` + status + `, "until": {"rounds": "lots"}}` + paid + `}]`,
			"lets[0] `give.until.rounds` is \"lots\"; it must be a whole number"},
		{"until with no rounds", `{"max": 1}`, `[{"give": {` + status + `, "until": {}}` + paid + `}]`,
			"lets[0] `give.until` has no `rounds`; it is a whole number from 1 to 1000"},
		{"until with another word", `{"max": 1}`, `[{"give": {` + status + `, "until": {"days": 2}}` + paid + `}]`,
			"lets[0] `give.until`: unknown word `days`; it is one of rounds"},
		{"until on a status that holds nothing", `{"max": 1}`, `[{"give": {"status": "glow", "until": {"rounds": 3}}` + paid + `}]`,
			"lets[0] `give.until` is written beside \"glow\", which holds nothing, so it has no time to last: remove `until`"},
		{"with on a status give", `{"max": 1}`, `[{"give": {` + status + `}, "with": {"level": 1}` + paid + `}]`,
			"lets[0] `with` belongs to `use`; a `give` status takes its values in `give.status` and `give.until`"},
		{"with on a give of neither yet", `{"max": 1}`, `[{"give": {}, "with": {"level": 1}` + paid + `}]`,
			"lets[0] `with` belongs to `use`; a `give` heal takes its amount in `give.heal` and a `give` status takes its values in `give.status` and `give.until`"},
		{"paid from nothing", ``, `[{"give": {` + status + `}}]`,
			"lets[0] `give` is paid from a count; write `cost` or `uses`"},
		{"use status", `{"max": 1}`, `[{"use": "status"` + paid + `}]`,
			"lets[0]: `use` is \"status\"; status is an effect, written `give: { status: ... }`"},
		{"use until", `{"max": 1}`, `[{"use": "until"` + paid + `}]`,
			"lets[0]: `use` is \"until\"; it is one of action surge, rage, second wind"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compileLets(tc.charges, tc.lets)
			require.Error(t, err)
			assert.Equal(t, statBlock+": "+tc.want, err.Error())
		})
	}
}

// Test 10: a status that holds nothing compiles as a thing's status.
func TestAStatusThatHoldsNothingCompilesAsAThingsStatus(t *testing.T) {
	out, err := compileLets(`{"max": 1}`, `[{"give": {"status": "glow"}`+tonicCost+`}]`)
	require.NoError(t, err)
	grant := out.Kit.Grants["status"]
	assert.Equal(t, *refs.Actions.Status(), grant.Ability)
	assert.JSONEq(t, `{"id":"glow"}`, string(grant.Parameters))
	require.NoError(t, out.Kit.Validate(statBlockHolder))
}

// A rulebook status a thing's giving can fill is given by its id alike.
func TestARulebookStatusAThingCanGiveCompilesByItsID(t *testing.T) {
	out, err := compileLets(`{"max": 1}`, `[{"give": {"status": "dodging"}`+tonicCost+`}]`)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"dodging"}`, string(out.Kit.Grants["status"].Parameters))
}

// A kit that gives a status is compiled in a game, or refused: there is no
// status to find without one.
func TestAStatusGiveWithNoGameIsRefused(t *testing.T) {
	_, err := kits.Compile(&kits.CompileInput{Holder: statBlockHolder, Charges: json.RawMessage(`{"max": 1}`), Lets: json.RawMessage(tonicLets)})
	require.Error(t, err)
	assert.Equal(t, statBlock+": lets[0] `give.status` is \"bulls-strength\" and no game was given to find it in", err.Error())
}

// Test 6: the table lists the words, the pair names itself, and every label
// reads as a sentence with its value.
func TestTheGiveWordsListStatusAndUntilAndEveryLabelReadsLowerCase(t *testing.T) {
	var at []string
	byKey := map[string]kits.Word{}
	for _, w := range kits.Words(&kits.WordsInput{}).Words {
		byKey[string(w.Place)+" "+w.Word] = w
		if w.Place == kits.PlaceGive || w.Place == kits.PlaceUntil {
			at = append(at, string(w.Place)+" "+w.Word)
		}
	}
	assert.Equal(t, []string{"give heal", "give status", "give until", "until rounds"}, at)

	assert.Equal(t, "status", byKey["give heal"].OrWord)
	assert.Equal(t, "heal", byKey["give status"].OrWord)
	assert.Equal(t, kits.ShapeText, byKey["give status"].Shape)
	assert.Equal(t, "", byKey["give until"].OrWord)
	assert.Equal(t, kits.ShapeEntries, byKey["give until"].Shape)
	assert.Equal(t, kits.PlaceUntil, byKey["give until"].Holds)
	rounds := byKey["until rounds"]
	assert.Equal(t, kits.ShapeWholeNumber, rounds.Shape)
	assert.True(t, rounds.Required)
	assert.False(t, byKey["give status"].Required, "read the same way as rounds.Required, which is true above")
	assert.Equal(t, &kits.Bounds{Min: 1, Max: 1000}, rounds.Bounds)

	for _, key := range []string{"give status", "give until", "until rounds"} {
		label := byKey[key].Label
		require.NotEmpty(t, label, key)
		assert.Equal(t, strings.ToLower(label[:1]), label[:1], "%s starts lower-case: %q", key, label)
	}
	assert.Equal(t, "gives its holder the status {value}", byKey["give status"].Label)
	assert.Equal(t, "lasts {value} rounds", byKey["until rounds"].Label)
}
