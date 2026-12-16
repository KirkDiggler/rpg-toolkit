// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// rulebook_item_test.go is A PLACED THING IS A RULEBOOK ITEM (rpg-project#1825,
// story #1824), the site format's half: `item: dnd5e:weapons:longsword`
// names an item of the rulebook, judged against the names the host hands in
// ([dungeonspec.ItemNames]), beside a custom item of the site. Played on the
// custom-items site, whose one prop is an item.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

var rulebookItems = dungeonspec.ItemNames{"dnd5e:weapons:longsword": "Longsword", "dnd5e:equipment:arrows-20": "Arrows (20)"}

const pegItem = "        item: lieutenants-cloak\n"

const pegItemPath = "room.room.propBindings.cloak-on-the-peg.item"

// itemSite is the custom-items site with the peg's item changed.
func itemSite(t *testing.T, binding string) string {
	t.Helper()

	return customItemsWith(t, pegItem, binding)
}

func itemRefusals(t *testing.T, source string, names dungeonspec.ItemNames) []dungeonspec.FieldError {
	t.Helper()
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), ItemNames: names})
	if err == nil {
		return nil
	}
	var verr *dungeonspec.ValidationError
	require.ErrorAs(t, err, &verr, "a validation failure, not a decode one: %v", err)

	return verr.Errors
}

func loadItems(t *testing.T, source string, names dungeonspec.ItemNames) dungeonspec.Compiled {
	t.Helper()
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), ItemNames: names})
	require.NoError(t, err)

	return compiled
}

// The ref is carried, not reduced to a bare id, and identifies itself as a ref.
func TestARulebookItemOnAPropCompilesToARulebookGrant(t *testing.T) {
	for _, tc := range []struct{ ref, name string }{
		{"dnd5e:weapons:longsword", "Longsword"},
		{"dnd5e:armor:leather", "Leather"},
		{"dnd5e:tools:thieves-tools", "Thieves' Tools"},
		{"dnd5e:equipment:hempen-rope", "Hempen Rope"},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			c := loadItems(t, itemSite(t, "        item: "+tc.ref+"\n"), dungeonspec.ItemNames{tc.ref: tc.name})
			grant := placedNamed(t, c, "cloak-on-the-peg").Item
			require.NotNil(t, grant)
			require.Equal(t, tc.ref, grant.ID)
			require.Equal(t, tc.name, grant.Name)
			ref, ok := grant.Ref()
			require.True(t, ok)
			require.Equal(t, tc.ref, ref.String())
		})
	}
}

func TestAPropRulebookItemRequiresAKnownFullRefOfAnItemType(t *testing.T) {
	for _, tc := range []struct{ id, message string }{
		{"longsword", `"longsword": an item is a rulebook item written dnd5e:<weapons|armor|tools|equipment>:<id>, or an item this site declares under customItems`},
		{"dnd5e:spells:fireball", `"dnd5e:spells:fireball" is not a dnd5e item ref: write dnd5e:<weapons|armor|tools|equipment>:<id>`},
		{"other:weapons:longsword", `"other:weapons:longsword" is not a dnd5e item ref: write dnd5e:<weapons|armor|tools|equipment>:<id>`},
		{"dnd5e:weapons:longswrod", `"dnd5e:weapons:longswrod" is not a known rulebook item: write a dnd5e:<weapons|armor|tools|equipment>:<id> from the rulebook`},
	} {
		t.Run(tc.id, func(t *testing.T) {
			names := dungeonspec.ItemNames{"dnd5e:weapons:longsword": "Longsword"}
			requireExactDefect(t, itemRefusals(t, itemSite(t, "        item: "+tc.id+"\n"), names), pegItemPath, tc.message)
		})
	}
}

func TestACustomItemIDCannotBeARef(t *testing.T) {
	const ref = "dnd5e:weapons:mine"
	source := strings.Replace(itemSite(t, pegItem), "customItems:\n", "customItems:\n  "+ref+":\n    name: Mine\n", 1)
	requireExactDefect(t, itemRefusals(t, source, nil), "customItems."+ref,
		`"dnd5e:weapons:mine" is a ref: write a plain id for a custom item`)
}

func TestACountLowersToTheGrant(t *testing.T) {
	c := loadItems(t, itemSite(t, "        item: dnd5e:equipment:arrows-20\n        count: 2\n"), rulebookItems)

	require.Equal(t, encounter.ItemGrant{ID: "dnd5e:equipment:arrows-20", Name: "Arrows (20)", Count: 2},
		*placedNamed(t, c, "cloak-on-the-peg").Item)
}

// A well-formed ref is still refused when no rulebook names were handed in.
func TestAFullRulebookItemRefWithNoNamesIsRefused(t *testing.T) {
	defects := itemRefusals(t, itemSite(t, "        item: dnd5e:weapons:longsword\n"), nil)
	require.NotEmpty(t, defects)
	require.Equal(t, pegItemPath, defects[0].Path)
}

func TestACountIsRefusedWhereItMeansNothing(t *testing.T) {
	const at = "room.room.propBindings.cloak-on-the-peg.count"
	for name, tc := range map[string]struct{ binding, path, message string }{
		"zero": {"        item: dnd5e:equipment:arrows-20\n        count: 0\n", at,
			"must be a whole number of 1 or more: how many of the item there are"},
		"below one": {"        item: dnd5e:equipment:arrows-20\n        count: -3\n", at,
			"must be a whole number of 1 or more: how many of the item there are"},
		"on a custom item": {pegItem + "        count: 2\n", at,
			`"cloak-on-the-peg" is the custom item "lieutenants-cloak" and has a count: only an item of the rulebook is counted`},
		"with no item": {"        count: 2\n", at,
			`"cloak-on-the-peg" has a count and is no item: a count says how many of an item there are: write item with count, or drop the count`},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, itemRefusals(t, itemSite(t, tc.binding), rulebookItems), tc.path, tc.message)
		})
	}
}

// An item stays refused beside holdable and holds, rulebook or custom.
func TestARulebookItemIsStillNotHoldable(t *testing.T) {
	requireExactDefect(t, itemRefusals(t, itemSite(t, "        item: dnd5e:weapons:longsword\n        holdable: true\n"), rulebookItems),
		"room.room.propBindings.cloak-on-the-peg.holdable",
		`"cloak-on-the-peg" is an item and is holdable: a thing is held in the hands or taken as an item, not both: write item or holdable`)
}

// A site with no rulebook item compiles to the same JSON as before the words.
func TestASiteWithNoRulebookItemCompilesToTheSameJSON(t *testing.T) {
	source := itemSite(t, pegItem)
	plain, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	named := loadItems(t, source, rulebookItems)
	grant := placedNamed(t, named, "cloak-on-the-peg").Item
	require.NotNil(t, grant)
	ref, ok := grant.Ref()
	require.False(t, ok)
	require.Nil(t, ref)

	a, err := json.Marshal(plain)
	require.NoError(t, err)
	b, err := json.Marshal(named)
	require.NoError(t, err)
	require.JSONEq(t, string(a), string(b), "handing the names in changes nothing for a site that names none")
	require.NotContains(t, string(a), "rulebook", "and no new key is written")
	require.NotContains(t, string(a), `"count"`)
}
