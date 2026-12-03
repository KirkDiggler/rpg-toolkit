// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// row_hands_over_test.go is A ROW HANDS A HELD THING OVER (rpg-project#1496,
// story #1448), the compiler's half: a row's `give:` and `take:` name a held
// thing with `prop:`, and a line that hands one over requires that whoever
// is to hand it over holds it. Played on the small a-row-hands-a-held-thing-over
// site (castletest/testdata), never on the castle.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func handOverSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../castletest/testdata/a-row-hands-a-held-thing-over-site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// handOverWith swaps the one row text for another.
func handOverWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := handOverSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the site says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

const (
	dishRowHead    = "              - say: It is only a dish.\n"
	askAt          = "room.room.monsterBindings.guard-1.options[0].success[0].give"
	dishAt         = "room.room.propBindings.dish.options[0].success[0]"
	handsNoThing   = "a thing cannot hand a thing over: a line said to a creature hands over what the creature or the speaker holds"
	stateHandsNone = "only a line's row hands a thing over: a state's give is a note"
)

// guardOptions is the guard's compiled lines by id.
func guardOptions(t *testing.T, c dungeonspec.Compiled) map[string]encounter.Option {
	t.Helper()
	out := map[string]encounter.Option{}
	for _, m := range c.Monsters {
		if m.MemberID == "guard-1" {
			for _, o := range m.Options {
				out[o.ID] = o
			}
		}
	}
	require.NotEmpty(t, out, "the guard has lines")

	return out
}

// TEST 1: the grammar accepts each of the three example rows, and the compiled
// lines carry what they hand over and require who holds it.
func TestARowHandsAThingOver_TheThreeRowsCompile(t *testing.T) {
	c, err := dungeonspec.Load([]byte(handOverSource(t)))
	require.NoError(t, err)
	lines := guardOptions(t, c)

	ask := lines["ask-for-the-key"]
	require.Equal(t, []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{Prop: "brass-key"}}}, ask.Grants,
		"the guard hands the speaker the key")
	require.Equal(t, []encounter.Trigger{encounter.TriggerSpokenToHolds{Prop: "brass-key"}}, ask.Requires,
		"and the line is offered only while he holds it")

	pay := lines["pay-with-the-purse"]
	require.Equal(t, []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{Take: &encounter.TakeGrant{Prop: "purse"}}}}, pay.Grants)
	require.Equal(t, []encounter.Trigger{encounter.TriggerHolds{Prop: "purse"}}, pay.Requires, "the speaker holds the purse")

	buy := lines["buy-the-key"]
	require.Equal(t, []encounter.RowGrant{
		{Row: 0, Consequence: encounter.Consequence{Take: &encounter.TakeGrant{Coins: "5 gp"}}},
		{Row: 0, Consequence: encounter.Consequence{Prop: "brass-key"}},
	}, buy.Grants, "a purchase is one row: the cost, then the grant")
	require.Equal(t, []encounter.Trigger{encounter.TriggerHas{Key: "5 gp"}, encounter.TriggerSpokenToHolds{Prop: "brass-key"}}, buy.Requires)

	require.Equal(t, []encounter.Trigger{encounter.TriggerSpokenToHolds{Prop: "brass-key"}}, lines["talk-him-round"].Requires,
		"a checked line requires it too: the verdict is not known when it is offered")
	require.Empty(t, lines["greet"].Requires, "a line that hands nothing over is untouched")
}

// TEST 2: what could never be met, each at its path with its sentence.
func TestARowHandsAThingOver_IsRefusedWhereItCannotBeMet(t *testing.T) {
	give := func(entry string) string {
		return handOverWith(t, "                give: { prop: brass-key, to: speaker }\n          - id: pay", "                give: "+entry+"\n          - id: pay")
	}
	for name, tc := range map[string]struct{ source, path, message string }{
		"a give of a prop that is not holdable": {give("{ prop: dish, to: speaker }"), askAt + ".prop",
			`give hands over the prop "dish", which is not holdable: bind it holdable: true to have a thing handed over`},
		"a give of an unknown id": {give("{ prop: nothing, to: speaker }"), askAt + ".prop",
			`give hands over "nothing", and this dungeon has no prop with that id`},
		"a give to someone else": {give("{ prop: brass-key, to: spoken_to }"), askAt + ".to",
			"a held thing is given `to: speaker`, the one who said the line"},
		"a give with no receiver": {give("{ prop: brass-key }"), askAt + ".to",
			"a held thing is given `to: speaker`, the one who said the line"},
		"a give naming a prop and an item": {give("{ prop: brass-key, item: toy-soldier, to: speaker }"), askAt,
			"a give names one of `topic`, `item`, `coins` or `prop`, not two"},
		"a take of a prop that is not holdable": {handOverWith(t, "                take: { prop: purse }\n", "                take: { prop: dish }\n"),
			"room.room.monsterBindings.guard-1.options[1].success[0].take.prop",
			`take names the prop "dish", which is not holdable: bind it holdable: true to have a thing handed over`},
		"a prop give on a prop's own option": {handOverWith(t, dishRowHead, dishRowHead+"                give: { prop: brass-key, to: speaker }\n"),
			dishAt + ".give", handsNoThing},
		"a prop take on a prop's own option": {handOverWith(t, dishRowHead, dishRowHead+"                take: { prop: purse }\n"),
			dishAt + ".take", handsNoThing},
		"a line that gives and takes one prop": {handOverWith(t, "                take: { coins: 5 gp }\n", "                take: { prop: brass-key }\n"),
			"room.room.monsterBindings.guard-1.options[2].success[0].take",
			`this line takes "brass-key" from the speaker and requires the creature to hold it: nobody could ever be offered it`},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, tc.source), tc.path, tc.message)
		})
	}

	t.Run("a machine state's give", func(t *testing.T) {
		source := handOverSource(t) + "behaviorDefinitions:\n  hoard:\n    recipe:\n      ref: site:behaviors:hoard\n" +
			"      initial: calm\n      states:\n        calm:\n          transitions:\n            - { on: time, to: rich, reason: it is time }\n        rich: {}\n" +
			"    outcomes:\n      rich:\n        - give: { prop: brass-key, to: itself }\n"
		requireExactDefect(t, refusals(t, source), "behaviorDefinitions.hoard.outcomes.rich[0].give.prop", stateHandsNone)
	})
}
