// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// thing_take_test.go is A ROW TAKES AN ITEM OR COINS (rpg-project#1470, story
// #1448), the compiler's half: a line's success or failure row (a creature's or
// a prop's) takes with `take:`, one mapping or a list, as `give:` gives; the
// line then REQUIRES what it takes (a `has` the compiler adds, so no door
// changes); and what is not a take is refused with a sentence at its own path.
// Played on the row-takes-a-thing site (castletest/testdata), never the castle.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func takeSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../castletest/testdata/row-takes-a-thing-site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// takeWith is the site with the one place it says old written new.
func takeWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := takeSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the site says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

const (
	soldierRow = "          - say: Thank you. The servants' door is open to you.\n            take: { item: toy-soldier }\n"
	tollRow    = "          - say: Pass.\n            take: { coins: 5 gp }\n"
	allRowHead = "          - say: That will do.\n            take:\n"
	takePath   = "conversations.the-toll.lines[%d].success[0].take"
)

func tollGuard(t *testing.T, c dungeonspec.Compiled, id string) encounter.Option {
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

func takeOf(c encounter.Consequence) encounter.TakeGrant { return *c.Take }

// TEST 1 and 2 (compiled): a take compiles to a grant on its row, and the line
// requires the thing, though no `has` is written.
func TestARowTakes_ItCompilesToAGrantAndTheLineRequiresWhatItTakes(t *testing.T) {
	c, err := dungeonspec.Load([]byte(takeSource(t)))
	require.NoError(t, err)

	soldier := tollGuard(t, c, "hand-over-soldier")
	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "toy-soldier"}}, soldier.Requires)
	require.Len(t, soldier.Grants, 1)
	require.Equal(t, 0, soldier.Grants[0].Row)
	require.False(t, soldier.Grants[0].Failure)
	got := takeOf(soldier.Grants[0].Consequence)
	require.Equal(t, "toy-soldier", got.Item.ID)
	require.Equal(t, "Toy soldier", got.Item.Name)
	require.Empty(t, got.Coins)

	toll := tollGuard(t, c, "pay-toll")
	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "5 gp"}}, toll.Requires)
	require.Equal(t, encounter.TakeGrant{Coins: "5 gp"}, takeOf(toll.Grants[0].Consequence), "as written")

	require.Empty(t, tollGuard(t, c, "greet").Requires, "a line that takes nothing asks nothing")
	require.Empty(t, tollGuard(t, c, "greet").Grants)
}

// TEST 4: a take on a FAILURE row makes the line require the thing too.
func TestARowTakes_AFailureRowsTakeIsRequiredToo(t *testing.T) {
	c, err := dungeonspec.Load([]byte(takeSource(t)))
	require.NoError(t, err)

	haggle := tollGuard(t, c, "haggle")

	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "5 gp"}}, haggle.Requires)
	require.Len(t, haggle.Grants, 1)
	require.True(t, haggle.Grants[0].Failure, "the take is on the failure row")
}

// TEST 5 and 7: a list compiles to one grant per entry in written order; a
// thing both taken and required by an authored `has` is required once, the
// authored one first; and the site lists each distinct requirement once.
func TestARowTakes_AListAndAnAuthoredHasCompileOnceInOrder(t *testing.T) {
	c, err := dungeonspec.Load([]byte(takeSource(t)))
	require.NoError(t, err)

	all := tollGuard(t, c, "hand-over-all")

	require.Equal(t, []encounter.Trigger{
		encounter.TriggerHas{Key: "5 gp"}, encounter.TriggerHas{Key: "toy-soldier"},
	}, all.Requires, "the authored 5 gp is not added twice")
	require.Len(t, all.Grants, 2)
	require.Equal(t, "5 gp", takeOf(all.Grants[0].Consequence).Coins, "written first")
	require.Equal(t, "toy-soldier", takeOf(all.Grants[1].Consequence).Item.ID)
	require.Equal(t, []dungeonspec.HasRequirement{
		{Key: "3 gp", Coins: "3 gp"},
		{Key: "5 gp", Coins: "5 gp"},
		{Key: "toy-soldier", Item: "toy-soldier"},
	}, c.HasRequirements(), "the dish's sum, the toll and the toy, once each")
}

// TEST 9 (compiled): a prop's deed takes and requires.
func TestARowTakes_APropsDeedTakesAndRequires(t *testing.T) {
	c, err := dungeonspec.Load([]byte(takeSource(t)))
	require.NoError(t, err)

	var options []encounter.Option
	for _, p := range c.Field.Props {
		options = append(options, p.Options...)
	}
	for _, p := range c.Field.Placed {
		options = append(options, p.Options...)
	}
	var deed encounter.Option
	for _, o := range options {
		if o.ID == "pay-the-dish" {
			deed = o
		}
	}

	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "3 gp"}}, deed.Requires)
	require.Equal(t, encounter.TakeGrant{Coins: "3 gp"}, takeOf(deed.Grants[0].Consequence))
}

// TEST 10: what is refused, each with its sentence at its own path.
func TestARowTakes_IsRefusedWhereItCannotBeMet(t *testing.T) {
	soldier := func(i int) string { return strings.Replace(takePath, "%d", string(rune('0'+i)), 1) }
	listed := func(entries string) string { return allRowHead + entries }
	for name, tc := range map[string]struct{ old, replacement, path, message string }{
		"an unknown item": {soldierRow, "          - say: Thanks.\n            take: { item: nothing }\n", soldier(0) + ".item",
			"take names the item \"nothing\", and no custom item in this site has that id (the custom items declared are toy-soldier, wanted-poster)"},
		"a bare number": {tollRow, "          - say: Pass.\n            take: { coins: 5 }\n", soldier(1) + ".coins", "coins says its unit: write `coins: 5 gp`"},
		"zero": {tollRow, "          - say: Pass.\n            take: { coins: 0 gp }\n", soldier(1) + ".coins",
			"coins is a whole number above zero and its unit: write `coins: 5 gp`"},
		"two denominations": {tollRow, "          - say: Pass.\n            take: { coins: 5 gp 3 sp }\n", soldier(1) + ".coins",
			"coins is one denomination: write `coins: 5 gp`, not two"},
		"item and coins together": {soldierRow, "          - say: Thanks.\n            take: { item: toy-soldier, coins: 5 gp }\n", soldier(0),
			"a take names one of `item` and `coins`, not both"},
		"neither": {soldierRow, "          - say: Thanks.\n            take: { from: speaker }\n", soldier(0),
			"a take names an item or coins: write `take: { item: <id> }` or `take: { coins: 5 gp }`"},
		"a to": {tollRow, "          - say: Pass.\n            take: { coins: 5 gp, to: speaker }\n", soldier(1) + ".to",
			"a take has no `to`: it is taken from the speaker and the encounter hands it to its host"},
		"a topic": {tollRow, "          - say: Pass.\n            take: { coins: 5 gp, topic: toll }\n", soldier(1) + ".topic",
			"an item or coins taken has no `topic`: it is taken from the speaker and nothing is noted"},
		"a heard_by": {tollRow, "          - say: Pass.\n            take: { coins: 5 gp, heard_by: carriers_who_witnessed }\n", soldier(1) + ".heard_by",
			"an item or coins taken has no `heard_by`: it is taken from the speaker and nothing is noted"},
		"a from that is not the speaker": {tollRow, "          - say: Pass.\n            take: { coins: 5 gp, from: spoken_to }\n", soldier(1) + ".from",
			"a take is from the speaker and nobody else: write `from: speaker`, or leave it out"},
		"two coins takes in one row": {allRowHead + "              - { coins: 5 gp }\n              - { item: toy-soldier }\n",
			listed("              - { coins: 5 gp }\n              - { coins: 3 sp }\n"), "conversations.the-toll.lines[3].success[0].take[1]",
			"a row takes coins once: write the whole sum in one entry"},
		"the same item twice in one row": {allRowHead + "              - { coins: 5 gp }\n              - { item: toy-soldier }\n",
			listed("              - { item: toy-soldier }\n              - { item: toy-soldier }\n"), "conversations.the-toll.lines[3].success[0].take[1]",
			"a row takes the item \"toy-soldier\" once"},
		"two grants on one row beside a take": {soldierRow, "          - say: Thanks.\n            take: { item: toy-soldier }\n            give: { coins: 1 cp, to: speaker }\n            tells: nothing\n",
			"conversations.the-toll.lines[0].success[0]", "a row grants one thing: `give`, `tells`, `relocate`, `apply_status`, `open_place` or `close_place`, not two"},
		"a line that takes what it requires not having": {"      - id: hand-over-soldier\n        say: Here is the toy soldier you asked for.\n",
			"      - id: hand-over-soldier\n        say: Here is the toy soldier you asked for.\n        requires:\n          - not: { has: { item: toy-soldier } }\n",
			soldier(0), "this line takes \"toy-soldier\" and requires not having it: nobody could ever be offered it"},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, takeWith(t, tc.old, tc.replacement)), tc.path, tc.message)
		})
	}

	t.Run("take on a table row", func(t *testing.T) {
		raw, err := os.ReadFile("readback/testdata/memory-site.yaml")
		require.NoError(t, err)
		source := strings.Replace(string(raw), "      post:\n        - say: All quiet.\n", "      post:\n        - say: All quiet.\n          take: { coins: 5 gp }\n", 1)
		require.NotEqual(t, string(raw), source)
		errs := refusals(t, source)
		require.NotEmpty(t, errs)
		var found bool
		for _, e := range errs {
			found = found || strings.Contains(e.Message, "take is only on a line's success or failure row: a table row grants nothing")
		}
		require.True(t, found, "%v", errs)
	})
}

// TEST 12: a site that never takes compiles with no `take` key: the castle's
// picture is the guard for every newer key.
func TestACompiledSiteThatNeverTakesHasNoTakeKey(t *testing.T) {
	picture := pictureOf(t, "testdata/world-builder-v4-castle.yaml")
	require.Zero(t, strings.Count(picture, `"take"`), "a row that takes nothing leaves no key")
	raw, err := json.MarshalIndent(loadSource(t, takeSource(t)), "", "  ")
	require.NoError(t, err)
	require.Contains(t, string(raw), `"take"`, "a row that takes writes it")
}

// TEST 10 (amended): rows are alternatives, so each of two rows of one verdict
// may take coins; and a row may take and also grant, the take compiled first so
// it is handed over before the grant lands (rpg-project#1470, amendment 1).
func TestARowTakes_RowsAreAlternativesAndATakeComesBeforeItsGrant(t *testing.T) {
	two := takeWith(t, tollRow, tollRow+"          - say: Or this.\n            take: { coins: 2 sp }\n")
	c, err := dungeonspec.Load([]byte(two))
	require.NoError(t, err, "each row of a verdict may take coins: only one of them is picked")
	toll := tollGuard(t, c, "pay-toll")
	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "5 gp"}, encounter.TriggerHas{Key: "2 sp"}}, toll.Requires,
		"the line requires what ANY row takes: the picked row is not known when it is offered")

	trade := takeWith(t, soldierRow, "          - say: A fair trade.\n            take: { item: toy-soldier }\n            give: { item: wanted-poster, to: speaker }\n")
	c, err = dungeonspec.Load([]byte(trade))
	require.NoError(t, err, "a row may take and grant one thing")
	grants := tollGuard(t, c, "hand-over-soldier").Grants
	require.Len(t, grants, 2)
	require.NotNil(t, grants[0].Consequence.Take, "the take is first")
	require.Nil(t, grants[0].Consequence.Item)
	require.NotNil(t, grants[1].Consequence.Item, "and the row's own grant after it")
	require.Nil(t, grants[1].Consequence.Take)
}
