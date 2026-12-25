// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// row_gives_a_thing_test.go is A ROW GIVES AN ITEM OR COINS (rpg-project#1451,
// story #1448), the compiler's half: a carried item is written with no slot
// and no lets (and one with lets and no slot is used from the pack); a line's row (or a prop's) names `item:` or `coins:` beside
// notes, with `to: speaker`; and what an entry may not be is refused with a
// sentence at its own path. Played on the small site
// (castletest/testdata/row-gives-a-thing-site.yaml), never on the castle.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func rowThingSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../castletest/testdata/row-gives-a-thing-site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// rowThingWith is the small site with the one place it says old written new.
func rowThingWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := rowThingSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the site says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

const (
	brassKey = "  brass-key:\n    name: Brass key\n    unique: true\n"
	// The rows the refusals rewrite: hand-key's gives an item, ask-pay's coins.
	keyRowHead = "          - say: Take it. The servants' door, round the back.\n            give:\n"
	payRowHead = "          - say: Five gold, for the trouble.\n            give:\n"
	keyEntry   = "              - { item: brass-key, to: speaker }\n"
	payEntry   = "              - { coins: 5 gp, to: speaker }\n"
)

// Test 1: a carried item has no slot and no lets.
func TestARowGivesAThing_ACarriedItemCompiles(t *testing.T) {
	_, err := dungeonspec.Load([]byte(rowThingSource(t)))
	require.NoError(t, err, "brass-key has no slot and no lets")
}

func TestARowGivesAThing_ASlotNeedsLets(t *testing.T) {
	requireExactDefect(t, refusals(t, rowThingWith(t, brassKey, brassKey+"    slot: cloak\n")), "customItems.brass-key.lets",
		"a custom item needs lets as a non-empty list: what it lets its holder do, "+
			"which is what its charges are spent by and what a slot is for")
}

// Lets with no slot is a thing used from the pack (rpg-project#1521): it
// compiles, where it was refused at `.slot` before.
func TestARowGivesAThing_LetsWithNoSlotCompiles(t *testing.T) {
	_, err := dungeonspec.Load([]byte(rowThingWith(t, brassKey, brassKey+"    lets:\n      - use: second wind\n")))
	require.NoError(t, err)
}

// Test 3: coins are checked for their shape only; the host knows the units.
func TestARowGivesAThing_CoinsAreCheckedForShapeOnly(t *testing.T) {
	const at = "conversations.the-gifts.lines[1].success[0].give[0].coins"
	for name, tc := range map[string]struct{ written, message string }{
		"a bare number":        {"5", "coins says its unit: write `coins: 5 gp`"},
		"zero":                 {"0 gp", "coins is a whole number above zero and its unit: write `coins: 5 gp`"},
		"a negative amount":    {"-1 gp", "coins is a whole number above zero and its unit: write `coins: 5 gp`"},
		"an amount not whole":  {"2.5 gp", "coins is a whole number above zero and its unit: write `coins: 5 gp`"},
		"two denominations":    {"5 gp 3 sp", "coins is one denomination: write `coins: 5 gp`, not two"},
		"no amount at all":     {"gp", "coins says its unit: write `coins: 5 gp`"},
		"an amount of nothing": {`""`, "coins says its unit: write `coins: 5 gp`"},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, rowThingWith(t, payRowHead+payEntry, payRowHead+"              - { coins: "+tc.written+", to: speaker }\n")), at, tc.message)
		})
	}

	t.Run("an unknown unit compiles here: the host knows the units", func(t *testing.T) {
		_, err := dungeonspec.Load([]byte(rowThingWith(t, payRowHead+payEntry, payRowHead+"              - { coins: 5 zz, to: speaker }\n")))
		require.NoError(t, err)
	})
}

// A row's list compiles to one grant per entry, in the order written.
func TestARowGivesAThing_AListCompilesToOneGrantPerEntry(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(rowThingSource(t)))
	require.NoError(t, err)
	var grants []encounter.RowGrant
	for _, m := range compiled.Monsters {
		if m.MemberID == "guard-1" {
			for _, o := range m.Options {
				if o.ID == "ask-all" {
					grants = o.Grants
				}
			}
		}
	}

	require.Len(t, grants, 3)
	require.Equal(t, encounter.TopicID("knows-the-way"), grants[0].Consequence.Recognize.Topic)
	require.Equal(t, "brass-key", grants[1].Consequence.Item.ID)
	require.Equal(t, "Brass key", grants[1].Consequence.Item.Name)
	require.Equal(t, "5 gp", grants[2].Consequence.Coins)
}

// Test 8: what an entry may not be is refused, each with its sentence at the
// entry's own path.
func TestARowGivesAThing_Refusals(t *testing.T) {
	const entry = "conversations.the-gifts.lines[0].success[0].give[0]"
	const oneEntry = keyRowHead + keyEntry
	for name, tc := range map[string]struct{ replacement, path, message string }{
		"an item the site does not declare": {keyRowHead + "              - { item: gold-crown, to: speaker }\n", entry + ".item",
			`give names the item "gold-crown", and no custom item in this site has that id (the custom items declared are brass-key, lieutenants-cloak)`},
		"an item given to spoken_to": {keyRowHead + "              - { item: brass-key, to: spoken_to }\n", entry + ".to",
			"an item or coins is given `to: speaker`, the one who said the line"},
		"an item given to the party": {keyRowHead + "              - { item: brass-key, to: party_in_sight }\n", entry + ".to",
			"an item or coins is given `to: speaker`, the one who said the line"},
		"an item with no receiver": {keyRowHead + "              - { item: brass-key }\n", entry + ".to",
			"an item or coins is given `to: speaker`, the one who said the line"},
		"an item about someone": {keyRowHead + "              - { item: brass-key, to: speaker, about: speaker }\n", entry + ".about",
			"an item or coins has no `about`: it is given to the speaker and nothing is noted"},
		"an item with a value": {keyRowHead + "              - { item: brass-key, to: speaker, as: held }\n", entry + ".as",
			"an item or coins has no `as`: it is given to the speaker and nothing is noted"},
		"an item heard by carriers": {keyRowHead + "              - { item: brass-key, to: speaker, heard_by: carriers_who_witnessed }\n", entry + ".heard_by",
			"an item or coins has no `heard_by`: it is given to the speaker and nothing is noted"},
		"an item read from a thing": {keyRowHead + "              - { item: brass-key, to: speaker, from: shelf }\n", entry + ".from",
			"an item or coins has no `from`: it is given to the speaker and nothing is noted"},
		"coins heard by carriers": {keyRowHead + "              - { coins: 5 gp, to: speaker, heard_by: carriers_who_witnessed }\n", entry + ".heard_by",
			"an item or coins has no `heard_by`: it is given to the speaker and nothing is noted"},
		"coins given to spoken_to": {keyRowHead + "              - { coins: 5 gp, to: spoken_to }\n", entry + ".to",
			"an item or coins is given `to: speaker`, the one who said the line"},
		"a topic and an item in one entry": {keyRowHead + "              - { topic: knows-the-way, item: brass-key, to: speaker }\n", entry,
			"a give names one of `topic`, `item` or `coins`, not two"},
		"an item and coins in one entry": {keyRowHead + "              - { item: brass-key, coins: 5 gp, to: speaker }\n", entry,
			"a give names one of `topic`, `item` or `coins`, not two"},
		"an item beside tells": {oneEntry + "            tells: cellar\n", "conversations.the-gifts.lines[0].success[0]",
			"a row grants one thing: `give`, `tells`, `relocate`, `apply_status`, `open_place` or `close_place`, not two"},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, rowThingWith(t, oneEntry, tc.replacement)), tc.path, tc.message)
		})
	}
}

// Only a line's row gives a thing for now: a routine state's give refuses it.
func TestARowGivesAThing_AStateRefusesAThing(t *testing.T) {
	for name, tc := range map[string]struct{ give, path string }{
		"an item": {"{ item: brass-key, to: itself }", "item"},
		"coins":   {"{ coins: 5 gp, to: itself }", "coins"},
	} {
		t.Run(name, func(t *testing.T) {
			source := rowThingSource(t) + "behaviorDefinitions:\n  hoard:\n    recipe:\n      ref: site:behaviors:hoard\n" +
				"      initial: calm\n      states:\n        calm:\n          transitions:\n            - { on: time, to: rich, reason: it is time }\n        rich: {}\n" +
				"    outcomes:\n      rich:\n        - give: " + tc.give + "\n"
			errs := refusals(t, source)
			requireExactDefect(t, errs, "behaviorDefinitions.hoard.outcomes.rich[0].give."+tc.path,
				"only a line's row gives a thing for now: a state's give is a note")
		})
	}
}
