// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// line_requires_a_thing_test.go is A LINE REQUIRES A THING CARRIED OR A SUM
// (rpg-project#1448, #1462), the compiler's half: `has: { item: }` and
// `has: { coins: }` on a line's `requires:` (and under `not:`) compile to a key
// the encounter compares and never interprets, a compiled site lists its
// distinct `has` requirements for a host, and `has` anywhere but a line is
// refused with a sentence. Played on the row-gives-a-thing site rewritten in
// the test, never on the castle.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const (
	// The lines the site's requirements are written on: hand-key and ask-pay
	// are the first two of the-gifts, and the shelf's search is a prop's deed.
	handKeyHead = "      - id: hand-key\n        say: Is there a key for the servants' door?\n"
	askPayHead  = "      - id: ask-pay\n        say: Is there coin in this for us?\n"
	askAllHead  = "      - id: ask-all\n        say: Anything you can spare?\n"
	searchHead  = "          - id: search\n            do: You search the shelf.\n"
	linePath    = "conversations.the-gifts.lines[%d].requires"
)

func lineRequiresWith(t *testing.T, head, requires string) string {
	t.Helper()
	return rowThingWith(t, head, head+requires)
}

func guardOption(t *testing.T, c dungeonspec.Compiled, id string) encounter.Option {
	t.Helper()
	for _, m := range c.Monsters {
		if m.MemberID == "guard-1" {
			for _, o := range m.Options {
				if o.ID == id {
					return o
				}
			}
		}
	}
	require.Failf(t, "no such line", "guard-1 has no line %q", id)

	return encounter.Option{}
}

// TEST 1: each form compiles to a key the encounter compares: the item's id,
// the amount as written (trimmed), and a `not` of either.
func TestALineRequiresAThing_EachFormCompilesToAKey(t *testing.T) {
	source := lineRequiresWith(t, handKeyHead, "        requires:\n          - has: { item: brass-key }\n")
	source = strings.Replace(source, askPayHead, askPayHead+"        requires:\n          - has: { coins:   5 gp  }\n          - not: { has: { item: brass-key } }\n", 1)
	c, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "brass-key"}}, guardOption(t, c, "hand-key").Requires)
	require.Equal(t, []encounter.Trigger{
		encounter.TriggerHas{Key: "5 gp"},
		encounter.TriggerNot{Inner: encounter.TriggerHas{Key: "brass-key"}},
	}, guardOption(t, c, "ask-pay").Requires)
}

// TEST 7 (the compiler's half): a prop's deed may require a thing too.
func TestALineRequiresAThing_APropsDeedCompilesToAKey(t *testing.T) {
	c, err := dungeonspec.Load([]byte(lineRequiresWith(t, searchHead, "            requires:\n              - has: { item: brass-key }\n")))
	require.NoError(t, err)

	var found []encounter.Trigger
	var options []encounter.Option
	for _, p := range c.Field.Props {
		options = append(options, p.Options...)
	}
	for _, p := range c.Field.Placed {
		options = append(options, p.Options...)
	}
	for _, o := range options {
		if o.ID == "search" {
			found = o.Requires
		}
	}
	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "brass-key"}}, found)
}

// TEST 6: the compiled site lists its distinct `has` requirements, once each:
// an item and a sum are both listed, two lines asking the same key list it
// once, and a site with none lists none.
func TestALineRequiresAThing_TheSiteListsItsDistinctRequirements(t *testing.T) {
	none, err := dungeonspec.Load([]byte(rowThingSource(t)))
	require.NoError(t, err)
	require.Empty(t, none.HasRequirements(), "a site that asks nothing lists nothing")

	source := lineRequiresWith(t, handKeyHead, "        requires:\n          - has: { item: brass-key }\n")
	source = strings.Replace(source, askAllHead, askAllHead+"        requires:\n          - has: { item: brass-key }\n          - not: { has: { coins: 5 gp } }\n", 1)
	source = strings.Replace(source, searchHead, searchHead+"            requires:\n              - has: { coins: 5 gp }\n", 1)
	c, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	require.Equal(t, []dungeonspec.HasRequirement{
		{Key: "5 gp", Coins: "5 gp"},
		{Key: "brass-key", Item: "brass-key"},
	}, c.HasRequirements())
}

// TEST 9: what is refused, each with its sentence, at its own path.
func TestALineRequiresAThing_IsRefusedWhereItCannotBeMet(t *testing.T) {
	gifts := func(i int) string { return strings.ReplaceAll(linePath, "%d", string(rune('0'+i))) }
	for name, tc := range map[string]struct {
		head, requires, path, message string
	}{
		"an unknown item id": {handKeyHead, "        requires:\n          - has: { item: no-such-key }\n", gifts(0) + ".has.item",
			"has names the item \"no-such-key\", and no custom item in this site has that id"},
		"a bare number": {handKeyHead, "        requires:\n          - has: { coins: 5 }\n", gifts(0) + ".has.coins", "coins says its unit: write `coins: 5 gp`"},
		"zero":          {handKeyHead, "        requires:\n          - has: { coins: 0 gp }\n", gifts(0) + ".has.coins", "coins is a whole number above zero and its unit: write `coins: 5 gp`"},
		"two denominations": {handKeyHead, "        requires:\n          - has: { coins: 5 gp 3 sp }\n", gifts(0) + ".has.coins",
			"coins is one denomination: write `coins: 5 gp`, not two"},
	} {
		t.Run(name, func(t *testing.T) {
			requireRefusedAt(t, refusals(t, lineRequiresWith(t, tc.head, tc.requires)), tc.path, tc.message)
		})
	}

	for name, tc := range map[string]struct{ requires, words string }{
		"both item and coins": {"          - has: { item: brass-key, coins: 5 gp }\n", "says both `item` and `coins`"},
		"neither":             {"          - has: { }\n", "says nothing"},
		"another key":         {"          - has: { thing: brass-key }\n", "field thing not found"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := dungeonspec.Load([]byte(lineRequiresWith(t, handKeyHead, "        requires:\n"+tc.requires)))
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.words)
		})
	}
}

// TEST 9 (continued): a carried thing is asked for on a line, for now: anywhere
// else a requirement is written, it is refused in one sentence.
func TestALineRequiresAThing_IsRefusedAnywhereButALine(t *testing.T) {
	const sentence = "is only something a line requires"
	ways, err := os.ReadFile("readback/testdata/ways-site.yaml")
	require.NoError(t, err)
	memory, err := os.ReadFile("readback/testdata/memory-site.yaml")
	require.NoError(t, err)
	has := "{ has: { item: brass-key } }"
	endings := "\nendings:\n  - { id: keyed, when: " + has + ", outcome: success }\n"

	for name, source := range map[string]string{
		"a disposition's until": rowThingWith(t, "    stance: neutral\n", "    stance: neutral\n    until: "+has+"\n"),
		"an ending's when":      rowThingSource(t) + endings,
		"a post's pass":         strings.Replace(string(ways), "pass: { noted: admitted }", "pass: "+has, 1),
		"a routine's when":      strings.Replace(string(memory), "when:\n                flag: warned", "when:\n                has: { item: brass-key }", 1),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := dungeonspec.Load([]byte(source))
			require.Error(t, err, "refused")
			require.Contains(t, err.Error(), sentence)
		})
	}
}
