// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// a_thing_is_used_up_test.go is A THING USED FROM THE PACK, THE AUTHORING HALF
// (rpg-project#1521, story #1448): an item written with `lets` and no `slot` is
// carried and used without being worn. The shape check accepts it; what a
// custom item may not be is still refused at its path with a sentence; the
// block a row gives is the author's, byte for byte, with no `slot` in it.
// Played on the small site (castletest/testdata/a-thing-is-used-up-site.yaml),
// never on the castle.

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const usedUpSite = "../castletest/testdata/a-thing-is-used-up-site.yaml"

const (
	draughtBlock = "  healing-draught:\n    name: Healing draught\n    charges: { max: 1 }\n" +
		"    lets:\n      - use: second wind\n        with: { level: 1 }\n        cost: { charges: 1 }\n"
	draughtAt = "customItems.healing-draught"
	// usedUpLets and usedUpSlot are the sentences of the two refusals left.
	usedUpLets = "a custom item needs lets as a non-empty list: what it lets its holder do, " +
		"which is what its charges are spent by and what a slot is for"
	usedUpSlot = "a custom item's slot, when written, is text that is not empty, and names where it is worn"
)

func usedUpSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(usedUpSite)
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// usedUpWithDraught is the site with the healing draught written as given.
func usedUpWithDraught(t *testing.T, replacement string) string {
	t.Helper()
	source := usedUpSource(t)
	require.Equal(t, 1, strings.Count(source, draughtBlock), "the site says the draught once")

	return strings.Replace(source, draughtBlock, replacement, 1)
}

// Test 1: lets and charges with no slot compile. Before this slice the shape
// check refused it at customItems.healing-draught.slot.
func TestAThingIsUsedUp_AnItemWithLetsAndNoSlotCompiles(t *testing.T) {
	source := usedUpSource(t)
	require.NotContains(t, draughtBlock, "slot:", "the draught is written with no slot")
	require.Contains(t, source, draughtBlock)

	_, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
}

// Test 2: what an item may not be is still refused, each at its path.
func TestAThingIsUsedUp_WhatIsStillRefused(t *testing.T) {
	const name = "  healing-draught:\n    name: Healing draught\n"
	const lets = "    lets:\n      - use: second wind\n        with: { level: 1 }\n        cost: { charges: 1 }\n"
	for label, tc := range map[string]struct{ written, path, message string }{
		"a slot and no lets":                  {name + "    slot: cloak\n", draughtAt + ".lets", usedUpLets},
		"charges and no lets, no slot":        {name + "    charges: { max: 1 }\n", draughtAt + ".lets", usedUpLets},
		"charges and no lets, with a slot":    {name + "    slot: cloak\n    charges: { max: 1 }\n", draughtAt + ".lets", usedUpLets},
		"lets written empty":                  {name + "    charges: { max: 1 }\n    lets: []\n", draughtAt + ".lets", usedUpLets},
		"lets that is not a list":             {name + "    lets: { use: second wind }\n", draughtAt + ".lets", usedUpLets},
		"an empty slot beside lets":           {name + "    slot: \"\"\n" + lets, draughtAt + ".slot", usedUpSlot},
		"a slot that is not text beside lets": {name + "    slot: 3\n" + lets, draughtAt + ".slot", usedUpSlot},
	} {
		t.Run(label, func(t *testing.T) {
			errs := refusals(t, usedUpWithDraught(t, tc.written))
			requireExactDefect(t, errs, tc.path, tc.message)
			require.Len(t, errs, 1, "the one defect is the one the author is told")
		})
	}
}

// Test 3: the row that gives the draught carries the author's block, in
// canonical form: it has lets and charges and no slot key.
func TestAThingIsUsedUp_TheGivenBlockIsTheAuthorsWithNoSlot(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(usedUpSource(t)))
	require.NoError(t, err)

	var block json.RawMessage
	for _, m := range compiled.Monsters {
		if m.MemberID != "guard-1" {
			continue
		}
		for _, o := range m.Options {
			for _, g := range o.Grants {
				if g.Consequence.Item != nil && g.Consequence.Item.ID == "healing-draught" {
					block = g.Consequence.Item.Item
				}
			}
		}
	}
	require.NotEmpty(t, block, "guard-1's line gives the draught")

	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(block, &keys))
	present := make([]string, 0, len(keys))
	for k := range keys {
		present = append(present, k)
	}
	sort.Strings(present)
	require.Equal(t, []string{"charges", "lets", "name"}, present, "the keys the author wrote, first")
	require.NotContains(t, keys, "slot", "the author wrote no slot, so none is carried")

	require.JSONEq(t, `{"name":"Healing draught","charges":{"max":1},"lets":[{"use":"second wind","with":{"level":1},"cost":{"charges":1}}]}`, string(block))
	require.Equal(t, `{"charges":{"max":1},"lets":[{"cost":{"charges":1},"use":"second wind","with":{"level":1}}],"name":"Healing draught"}`,
		string(block), "canonical: keys sorted at every depth")
}
