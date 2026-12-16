// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// rulebook_item_test.go is A PLACED THING IS A RULEBOOK ITEM (rpg-project#1825,
// story #1824), the site format's half: `propBindings.<id>: { item: longsword }`
// names an item of the rulebook, judged against the names the host hands in
// ([dungeonspec.ItemNames]), beside a custom item of the site. Played on the
// custom-items site, whose one prop is an item.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

var rulebookItems = dungeonspec.ItemNames{"longsword": "Longsword", "arrows-20": "Arrows (20)"}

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

// An item of the rulebook, by its id, compiles to a rulebook grant.
func TestARulebookItemOnAPropCompilesToARulebookGrant(t *testing.T) {
	c := loadItems(t, itemSite(t, "        item: longsword\n"), rulebookItems)

	grant := placedNamed(t, c, "cloak-on-the-peg").Item
	require.NotNil(t, grant)
	require.Equal(t, encounter.ItemGrant{ID: "longsword", Name: "Longsword", Rulebook: true}, *grant)
}

func TestACountLowersToTheGrant(t *testing.T) {
	c := loadItems(t, itemSite(t, "        item: arrows-20\n        count: 2\n"), rulebookItems)

	require.Equal(t, encounter.ItemGrant{ID: "arrows-20", Name: "Arrows (20)", Rulebook: true, Count: 2},
		*placedNamed(t, c, "cloak-on-the-peg").Item)
}

// A name that is no item of the rulebook and no custom item is refused, by path
// and sentence, and says what was available.
func TestAMisspeltRulebookItemIsRefusedByPathAndSentence(t *testing.T) {
	requireExactDefect(t, itemRefusals(t, itemSite(t, "        item: longswrod\n"), rulebookItems), pegItemPath,
		`"cloak-on-the-peg" is the item "longswrod", which is neither an item of the rulebook nor a custom item of this site: `+
			`write an item of the rulebook by its id (arrows-20, longsword), or a custom item this site declares `+
			`(the custom items declared are lieutenants-cloak)`)
}

// With no names handed in, today's rule and today's sentence stand.
func TestARulebookItemWithNoNamesIsRefusedWithTodaysSentence(t *testing.T) {
	requireExactDefect(t, itemRefusals(t, itemSite(t, "        item: longsword\n"), nil), pegItemPath,
		`"cloak-on-the-peg" is the item "longsword", and no custom item in this site has that id `+
			`(the custom items declared are lieutenants-cloak)`)
}

// A name that is both is ambiguous.
func TestAnItemNameThatIsBothIsRefusedAsAmbiguous(t *testing.T) {
	names := dungeonspec.ItemNames{"lieutenants-cloak": "Cloak of the rulebook"}
	requireExactDefect(t, itemRefusals(t, itemSite(t, pegItem), names), pegItemPath,
		`"lieutenants-cloak" is both an item of the rulebook and a custom item this site declares under customItems: `+
			`rename the custom item, so an item names one thing`)
}

func TestACountIsRefusedWhereItMeansNothing(t *testing.T) {
	const at = "room.room.propBindings.cloak-on-the-peg.count"
	for name, tc := range map[string]struct{ binding, path, message string }{
		"zero": {"        item: arrows-20\n        count: 0\n", at,
			"must be a whole number of 1 or more: how many of the item there are"},
		"below one": {"        item: arrows-20\n        count: -3\n", at,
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
	requireExactDefect(t, itemRefusals(t, itemSite(t, "        item: longsword\n        holdable: true\n"), rulebookItems),
		"room.room.propBindings.cloak-on-the-peg.holdable",
		`"cloak-on-the-peg" is an item and is holdable: a thing is held in the hands or taken as an item, not both: write item or holdable`)
}

// A site with no rulebook item compiles to the same JSON as before the words.
func TestASiteWithNoRulebookItemCompilesToTheSameJSON(t *testing.T) {
	source := itemSite(t, pegItem)
	plain, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	named := loadItems(t, source, rulebookItems)

	a, err := json.Marshal(plain)
	require.NoError(t, err)
	b, err := json.Marshal(named)
	require.NoError(t, err)
	require.JSONEq(t, string(a), string(b), "handing the names in changes nothing for a site that names none")
	require.NotContains(t, string(a), "rulebook", "and no new key is written")
	require.NotContains(t, string(a), `"count"`)
}
