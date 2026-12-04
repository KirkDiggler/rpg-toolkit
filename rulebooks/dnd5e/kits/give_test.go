// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package kits_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/kits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

const (
	potionItem = `{"name": "Potion of healing", "charges": {"max": 1},
	  "lets": [{"give": {"heal": "2d4+2"}, "cost": {"charges": 1}}]}`
	salveItem = `{"name": "Salve", "charges": {"max": 3},
	  "lets": [{"give": {"heal": 5}, "cost": {"charges": 1, "action": "bonus"}}]}`
	cloakItem = `{"name": "Mender's cloak", "slot": "cloak", "charges": {"max": 1, "refills": {"on": ["short rest"]}},
	  "lets": [{"give": {"heal": "1d10+1"}, "cost": {"charges": 1, "action": "bonus"}}]}`
)

func compileItem(t *testing.T, authored string) (magicitems.Description, error) {
	t.Helper()
	out, err := magicitems.Compile(&magicitems.CompileInput{ID: "it", Authored: json.RawMessage(authored)})
	if err != nil {
		return magicitems.Description{}, err
	}
	return out.Description, nil
}

// Test 1: the three items compile from the author's blocks into a heal grant of
// the actions ref, each saves and loads with its item, and a `use` grant saved
// before this slice is byte for byte what it was.
func TestTheThreeThingsCompileToAHealGrantThatSavesAndLoadsWithItsItem(t *testing.T) {
	for _, tc := range []struct {
		name, authored, parameters string
		uses                       int
	}{
		{"potion", potionItem, `{"dice":"2d4","bonus":2}`, 1},
		{"salve", salveItem, `{"bonus":5,"action":"bonus"}`, 1},
		{"cloak", cloakItem, `{"dice":"1d10","bonus":1,"action":"bonus"}`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := compileItem(t, tc.authored)
			require.NoError(t, err)
			require.Len(t, d.Grants, 1)
			grant := d.Grants["heal"]
			assert.Equal(t, *refs.Actions.Heal(), grant.Ability)
			assert.JSONEq(t, tc.parameters, string(grant.Parameters))
			assert.Equal(t, "charges", grant.Pool)
			assert.Equal(t, tc.uses, grant.Uses)

			saved, err := json.Marshal(d)
			require.NoError(t, err)
			var back magicitems.Description
			require.NoError(t, json.Unmarshal(saved, &back))
			require.NoError(t, back.Validate(), "it loads: the rulebook judges the saved grant again")
			again, err := json.Marshal(back)
			require.NoError(t, err)
			assert.Equal(t, string(saved), string(again), "saving the loaded item gives the same bytes")
		})
	}

	d, err := compileItem(t, `{"name": "N", "slot": "cloak", "charges": {"max": 1}, "lets": [{"use": "second wind", "with": {"level": 1}, "cost": {"charges": 1}}]}`)
	require.NoError(t, err)
	raw, err := json.Marshal(d.Grants["second-wind"])
	require.NoError(t, err)
	assert.Equal(t, `{"ability":{"module":"dnd5e","type":"features","id":"second_wind"},"parameters":{"level":1},"pool":"charges","uses":1}`, string(raw))
}

// Test 2: every refusal, with its sentence. The same sentence reads under an
// item and under a stat block holder.
func TestEveryRefusalOfAGiveEntryReadsAsAnAuthorWouldRead(t *testing.T) {
	const heal = `"give": {"heal": "2d4"}`
	cases := []struct {
		name, charges, lets, want string
	}{
		{"use and give together", `{"max": 1}`, `[{"use": "second wind", "with": {"level": 1}, ` + heal + `, "cost": {"charges": 1}}]`,
			"lets[0] writes both `use` and `give`; an entry writes one of them: `use` names an ability, `give` writes an effect"},
		{"neither", `{"max": 1}`, `[{"cost": {"charges": 1}}]`,
			"lets[0] has neither `use` nor `give`; `use` is one of action surge, rage, second wind and `give` is written with heal or status"},
		{"empty give", `{"max": 1}`, `[{"give": {}, "cost": {"charges": 1}}]`,
			"lets[0] `give` is empty; it is written with heal or status"},
		{"give is not a mapping", `{"max": 1}`, `[{"give": 3, "cost": {"charges": 1}}]`,
			"lets[0] `give` must be an object of words"},
		{"harm", `{"max": 1}`, `[{"give": {"harm": 3}, "cost": {"charges": 1}}]`,
			"lets[0] `give`: unknown word `harm`; it is one of heal, status, until, defined"},
		{"heal zero", `{"max": 1}`, `[{"give": {"heal": 0}, "cost": {"charges": 1}}]`,
			"lets[0] `give.heal` is 0; a whole number is from 1 to 1000"},
		{"heal over", `{"max": 1}`, `[{"give": {"heal": 1001}, "cost": {"charges": 1}}]`,
			"lets[0] `give.heal` is 1001; a whole number is from 1 to 1000"},
		{"too many dice", `{"max": 1}`, `[{"give": {"heal": "101d6"}, "cost": {"charges": 1}}]`,
			"lets[0] `give.heal` is \"101d6\"; dice are from 1 to 100 dice"},
		{"die of one side", `{"max": 1}`, `[{"give": {"heal": "2d1"}, "cost": {"charges": 1}}]`,
			"lets[0] `give.heal` is \"2d1\"; a die has from 2 to 100 sides"},
		{"bonus over", `{"max": 1}`, `[{"give": {"heal": "2d4+1001"}, "cost": {"charges": 1}}]`,
			"lets[0] `give.heal` is \"2d4+1001\"; a bonus is from -1000 to 1000"},
		{"lots", `{"max": 1}`, `[{"give": {"heal": "lots"}, "cost": {"charges": 1}}]`,
			"lets[0] `give.heal` is \"lots\"; it is a whole number from 1 to 1000 (always that much), or dice with an optional bonus such as 2d4 or 1d10+1"},
		{"digits as text", `{"max": 1}`, `[{"give": {"heal": "5"}, "cost": {"charges": 1}}]`,
			"lets[0] `give.heal` is \"5\"; it is a whole number from 1 to 1000 (always that much), or dice with an optional bonus such as 2d4 or 1d10+1"},
		{"reaction", `{"max": 1}`, `[{` + heal + `, "cost": {"charges": 1, "action": "reaction"}}]`,
			"lets[0] `cost.action` is \"reaction\"; it is one of bonus, main"},
		{"action on use", `{"max": 1}`, `[{"use": "second wind", "with": {"level": 1}, "cost": {"charges": 1, "action": "bonus"}}]`,
			"lets[0] `cost.action` belongs to `give`; a named ability brings its own action"},
		{"with on give", `{"max": 1}`, `[{` + heal + `, "with": {"level": 1}, "cost": {"charges": 1}}]`,
			"lets[0] `with` belongs to `use`; a `give` heal takes its amount in `give.heal`"},
		{"a heal paid from nothing", ``, `[{` + heal + `}]`,
			"lets[0] `give` is paid from a count; write `cost` or `uses`"},
		{"two heals", `{"max": 2}`, `[{` + heal + `, "cost": {"charges": 1}}, {"give": {"heal": 5}, "cost": {"charges": 1}}]`,
			"lets writes \"heal\" more than once; each entry is a different ability or effect"},
	}
	// Positive before the refusals: the same words, written right, compile, so the
	// refusals below are the words' and not the fixture's.
	out, err := kits.Compile(&kits.CompileInput{Holder: statBlockHolder, Charges: json.RawMessage(`{"max": 1}`),
		Lets: json.RawMessage(`[{` + heal + `, "cost": {"charges": 1, "action": "main"}}]`)})
	require.NoError(t, err)
	assert.JSONEq(t, `{"dice":"2d4","action":"main"}`, string(out.Kit.Grants["heal"].Parameters))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := kits.Compile(&kits.CompileInput{Holder: statBlockHolder, Charges: json.RawMessage(tc.charges), Lets: json.RawMessage(tc.lets)})
			require.Error(t, err)
			assert.Equal(t, statBlock+": "+tc.want, err.Error())
		})
	}

}

// A word that `give` knows and `use` does not is refused with the way to write
// it; a word neither knows keeps the sentence that offers the words of `use`.
func TestAnEffectWrittenWithUseIsToldToUseGiveAndAWordNeitherKnowsIsNot(t *testing.T) {
	compile := func(entry string) error {
		_, err := kits.Compile(&kits.CompileInput{Holder: statBlockHolder, Charges: json.RawMessage(`{"max": 1}`),
			Lets: json.RawMessage(`[` + entry + `]`)})
		return err
	}
	require.NoError(t, compile(`{"use": "second wind", "with": {"level": 1}, "cost": {"charges": 1}}`), "a word of `use` compiles in the same shape")
	require.NoError(t, compile(`{"give": {"heal": 5}, "cost": {"charges": 1}}`), "and so does the effect written with `give`")

	err := compile(`{"use": "heal", "cost": {"charges": 1}}`)
	require.Error(t, err)
	assert.Equal(t, statBlock+": lets[0]: `use` is \"heal\"; heal is an effect, written `give: { heal: ... }`", err.Error())

	err = compile(`{"use": "fireball", "cost": {"charges": 1}}`)
	require.Error(t, err)
	assert.Equal(t, statBlock+": lets[0]: `use` is \"fireball\"; it is one of action surge, rage, second wind", err.Error())
}

// Test 9: the labels an author reads.
func TestTheLabelsAnAuthorReadsForGiveHealAndAction(t *testing.T) {
	byKey := map[string]kits.Word{}
	for _, w := range kits.Words(&kits.WordsInput{}).Words {
		byKey[string(w.Place)+" "+w.Word] = w
	}
	require.Contains(t, byKey, "lets entry give")
	assert.Equal(t, "gives its holder an effect", byKey["lets entry give"].Label)
	assert.Equal(t, kits.ShapeEntries, byKey["lets entry give"].Shape)
	assert.False(t, byKey["lets entry give"].Required)
	assert.Equal(t, "give", byKey["lets entry use"].OrWord)
	assert.Equal(t, "use", byKey["lets entry give"].OrWord)

	require.Contains(t, byKey, "give heal")
	assert.Equal(t, "regains {value} hit points", byKey["give heal"].Label)
	assert.True(t, byKey["charges max"].Required, "the reader shows a required word first")
	assert.False(t, byKey["give heal"].Required, "heal and status are a pair: neither is required alone")
	assert.Equal(t, "status", byKey["give heal"].OrWord)

	require.Contains(t, byKey, "cost action")
	action := byKey["cost action"]
	assert.Equal(t, kits.ShapeOneOf, action.Shape)
	assert.False(t, action.Required)
	var got []string
	for _, v := range action.Values {
		got = append(got, v.Word+": "+v.Label)
	}
	assert.Equal(t, []string{"bonus: costs a bonus action", "main: costs the turn's action"}, got)
}
