// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const writtenWeapons = `weapons: [dnd5e:weapons:spear, dnd5e:weapons:club, dnd5e:weapons:spear]`
const writtenAdds = `addWeapons: [dnd5e:weapons:shortbow, dnd5e:weapons:dagger, dnd5e:weapons:shortbow]`
const writtenRemovals = `removeWeapons: [dnd5e:weapons:mace, dnd5e:weapons:javelin, dnd5e:weapons:mace]`

func kitchenWithWeaponLists(t *testing.T, template, binding string) string {
	t.Helper()
	raw, err := os.ReadFile(castleKitchen)
	require.NoError(t, err)
	// Strip the fixture's weapon lists so each case supplies only its own.
	source := string(raw)
	for _, arms := range []string{"spear", "longsword, dnd5e:weapons:javelin", "dagger"} {
		line := "    weapons: [dnd5e:weapons:" + arms + "]\n"
		require.Contains(t, source, line)
		insertion := ""
		if arms == "spear" && template != "" {
			insertion = "    " + template + "\n"
		}
		source = strings.Replace(source, line, insertion, 1)
	}
	if binding != "" {
		source = strings.Replace(source, "      guard-1: {faction: watch}",
			"      guard-1:\n        faction: watch\n        "+binding, 1)
	}
	return source
}

func TestCreatureWeaponListsCompileVerbatim(t *testing.T) {
	source := kitchenWithWeaponLists(t,
		strings.Join([]string{writtenWeapons, writtenAdds, writtenRemovals}, "\n    "),
		strings.Join([]string{writtenWeapons, writtenAdds, writtenRemovals}, "\n        "))
	compiled, err := Load([]byte(source))
	require.NoError(t, err)
	for _, tc := range []struct {
		name  string
		value any
		keys  [3]string
	}{
		{"template", compiled.Templates["guard"], [3]string{"weapons", "addWeapons", "removeWeapons"}},
		{"binding placement", compiled.Monsters[0], [3]string{"Weapons", "AddWeapons", "RemoveWeapons"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.value)
			require.NoError(t, err)
			var fields map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(raw, &fields))
			for i, want := range []string{
				`["dnd5e:weapons:spear","dnd5e:weapons:club","dnd5e:weapons:spear"]`,
				`["dnd5e:weapons:shortbow","dnd5e:weapons:dagger","dnd5e:weapons:shortbow"]`,
				`["dnd5e:weapons:mace","dnd5e:weapons:javelin","dnd5e:weapons:mace"]`,
			} {
				assert.Equal(t, want, string(fields[tc.keys[i]]), tc.keys[i])
			}
		})
	}
}

func TestRetiredCreatureWeaponWordsNameTheirReplacements(t *testing.T) {
	for _, loc := range []struct {
		name, path string
		with       func(*testing.T, string) string
	}{
		{"template", "templates.guard.", func(t *testing.T, field string) string { return kitchenWithWeaponLists(t, field, "") }},
		{"binding", "room.room.monsterBindings.guard-1.", func(t *testing.T, field string) string { return kitchenWithWeaponLists(t, "", field) }},
		{"place", "place[0].", func(_ *testing.T, field string) string {
			return `version: 2
key: arms-test
name: Arms Test
orientation: pointy
void: transparent
regions:
  - id: hall
    name: The Hall
    archetype: crypt
    lighting: { intensity: 1 }
    cells: [[[0,0],[1,0],[2,0]]]
start: { at: [0,0] }
place:
  - id: goblin
    ref: dnd5e:monsters:goblin
    at: [2,0]
    ` + field + "\n"
		}},
	} {
		for _, pair := range [][2]string{{"actions", "weapons"}, {"addActions", "addWeapons"}, {"dropActions", "removeWeapons"}} {
			old, next := pair[0], pair[1]
			if loc.name == "place" && next != "weapons" {
				continue // The old dialect is replacement-only.
			}
			t.Run(loc.name+"/"+old, func(t *testing.T) {
				const arms = ": [dnd5e:weapons:club]"
				_, err := Load([]byte(loc.with(t, next+arms)))
				assert.NoError(t, err, "the replacement word compiles")
				_, err = Load([]byte(loc.with(t, old+arms)))
				var validation *ValidationError
				require.ErrorAs(t, err, &validation)
				require.Contains(t, validation.Errors, FieldError{
					Path: loc.path + old, Message: "`" + old + ":` is retired: write `" + next + ":` instead",
				})
			})
		}
	}
}

func TestWeaponsRefusalCallsItAWeaponReference(t *testing.T) {
	source := kitchenWithWeaponLists(t, "weapons: [dnd5e:armor:shield]", "")
	_, err := Load([]byte(source))
	var validation *ValidationError
	require.ErrorAs(t, err, &validation)
	require.Contains(t, validation.Errors, FieldError{
		Path: "templates.guard.weapons[0]", Message: `"dnd5e:armor:shield" is not a weapon: write a weapon reference as dnd5e:weapons:<id>`,
	})
}
