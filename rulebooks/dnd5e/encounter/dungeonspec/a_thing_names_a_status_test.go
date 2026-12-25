// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// A thing names a status (rpg-project#1551, story #1448): a custom item whose
// `lets` entry says `give: { status, until }` names a status the site lists, by
// its id, and carries nothing of it: the site lists the status once
// ([dungeonspec.Compiled].Statuses) and the world owns it. Played on the small
// site, never on the castle.

const (
	namesStatusSite = "testdata/a-thing-names-a-status/site.yaml"
	tonicGive       = "      - give: { status: bulls-strength, until: { rounds: 10 } }\n"
	tonicAt         = "customItems.bulls-tonic.lets[0].give"
	lineUntil       = "                apply_status: { status: bulls-strength, to: speaker, until: { rounds: 10 } }\n"
	lineAt          = "room.room.monsterBindings.goblin-2.options[0].success[0].apply_status.until"
	healGolden      = "1b678df112b9762de2f6b3e84792bbb7b483bf6d8bec0f1cae4358e4e4551377"
	healBlock       = `{"charges":{"max":1},"lets":[{"cost":{"action":"bonus","charges":1},"give":{"heal":"2d4+2"}}],"name":"Bull's tonic"}`
)

func namesStatusSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(namesStatusSite)
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// namesStatusWith is the site with one exact piece of it replaced.
func namesStatusWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := namesStatusSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the site says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

func loadNamesStatus(t *testing.T, source string) dungeonspec.Compiled {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	return compiled
}

// tonicBlocks is every place the compiled site carries the tonic, by where.
func tonicBlocks(t *testing.T, c dungeonspec.Compiled) map[string]json.RawMessage {
	t.Helper()
	out := map[string]json.RawMessage{}
	for _, m := range c.Monsters {
		for _, g := range m.Equipment {
			if g.ID == "bulls-tonic" {
				out["equipment of "+m.MemberID] = g.Item
			}
		}
		for _, o := range m.Options {
			for _, g := range o.Grants {
				if it := g.Consequence.Item; it != nil && it.ID == "bulls-tonic" {
					out["give of "+o.ID] = it.Item
				}
				if tk := g.Consequence.Take; tk != nil && tk.Item != nil && tk.Item.ID == "bulls-tonic" {
					out["take of "+o.ID] = tk.Item.Item
				}
			}
		}
	}
	for _, p := range c.Field.Placed {
		if p.Item != nil && p.Item.ID == "bulls-tonic" {
			out["prop "+p.ID] = p.Item.Item
		}
	}

	return out
}

// statusBlockOfTheLine is the site's listed block for the status its line
// gives, bulls-strength: the one copy, found by the id the grant names.
func statusBlockOfTheLine(t *testing.T, c dungeonspec.Compiled) json.RawMessage {
	t.Helper()
	for _, m := range c.Monsters {
		for _, o := range m.Options {
			for _, g := range o.Grants {
				if a := g.Consequence.ApplyStatus; a != nil && a.ID == "bulls-strength" {
					return c.Statuses[a.ID]
				}
			}
		}
	}
	return nil
}

// giveOf is the first `lets` entry's `give` of a compiled item block, each
// word as the bytes it was written in.
func giveOf(t *testing.T, block json.RawMessage) map[string]json.RawMessage {
	t.Helper()
	var item struct {
		Lets []struct {
			Give map[string]json.RawMessage `json:"give"`
		} `json:"lets"`
	}
	require.NoError(t, json.Unmarshal(block, &item))
	require.Len(t, item.Lets, 1)

	return item.Lets[0].Give
}

// Test 1: the site compiles, and the tonic's `give` names the status the
// site's own line gives, by id, with its until, and nothing of the status.
func TestAThingNamesAStatus_TheThingNamesTheStatusTheLineGives(t *testing.T) {
	compiled := loadNamesStatus(t, namesStatusSource(t))
	line := statusBlockOfTheLine(t, compiled)
	require.NotEmpty(t, line, "the site's line gives bulls-strength")

	blocks := tonicBlocks(t, compiled)
	give := giveOf(t, blocks["equipment of goblin-1"])
	require.JSONEq(t, `"bulls-strength"`, string(give["status"]), "status as written")
	require.JSONEq(t, `{"rounds":10}`, string(give["until"]), "until as written")
	require.NotContains(t, give, "defined", "nothing of the status: the site lists it once")
	require.Len(t, give, 2, "status and until, as written, and nothing added")
}

// Test 2: a name the site does not declare is refused, naming the item, the
// entry, the name and the statuses declared (or that none are).
func TestAThingNamesAStatus_ANameTheSiteDoesNotDeclareIsRefused(t *testing.T) {
	t.Run("a site that declares one", func(t *testing.T) {
		errs := refusals(t, namesStatusWith(t, "status: bulls-strength, until: { rounds: 10 } }\n        cost", "status: bulls-strenth, until: { rounds: 10 } }\n        cost"))
		requireExactDefect(t, errs, tonicAt+".status",
			`the item "bulls-tonic" gives the status "bulls-strenth" in lets[0], and no status of this site has that id (the statuses declared are bulls-strength, ox-hide)`)
	})
	t.Run("a site that declares none", func(t *testing.T) {
		source := namesStatusSource(t)
		i, j := strings.Index(source, "statuses:\n"), strings.Index(source, "room:\n")
		source = source[:i] + source[j:]
		source = strings.Replace(source, "          - id: brace\n            say: Stand firm.\n            success:\n              - say: Hold.\n"+lineUntil, "", 1)
		errs := refusals(t, source)
		requireExactDefect(t, errs, tonicAt+".status",
			`the item "bulls-tonic" gives the status "bulls-strength" in lets[0], and no status of this site has that id (this site declares no statuses)`)
	})
	t.Run("a name that is not text", func(t *testing.T) {
		errs := refusals(t, namesStatusWith(t, "status: bulls-strength, until: { rounds: 10 } }\n        cost", "status: [bulls-strength], until: { rounds: 10 } }\n        cost"))
		requireExactDefect(t, errs, tonicAt+".status",
			`the item "bulls-tonic" gives a status in lets[0] and writes it as something other than text: write give: { status: <id> } naming a status of this site (the statuses declared are bulls-strength, ox-hide)`)
	})
}

// Test 3: a word of a `give` other than `status` and `until` is the rules' to
// judge (their item table refuses `defined` as no word of theirs), so the
// loader carries it as written, with a status or without one.
func TestAThingNamesAStatus_AnotherWordOfAGiveIsTheRulesToJudge(t *testing.T) {
	for _, row := range []string{
		"      - give: { status: bulls-strength, defined: { name: Mine } }\n",
		"      - give: { heal: 2d4+2, defined: { name: Mine } }\n",
	} {
		compiled := loadNamesStatus(t, namesStatusWith(t, tonicGive, row))
		give := giveOf(t, tonicBlocks(t, compiled)["equipment of goblin-1"])
		require.JSONEq(t, `{"name":"Mine"}`, string(give["defined"]), "carried as written, for the rules to refuse")
	}
}

// Test 4: a wrong `until` under a thing's give is refused with the SAME
// sentence a line's wrong `until` gets.
func TestAThingNamesAStatus_AWrongUntilIsToldAsALineIsTold(t *testing.T) {
	for name, tc := range map[string]struct{ written, suffix string }{
		"a scalar":        {"3", ""},
		"empty":           {"{}", ""},
		"null":            {"~", ""},
		"zero rounds":     {"{ rounds: 0 }", ".rounds"},
		"too many rounds": {"{ rounds: 1001 }", ".rounds"},
		"a word":          {"{ rounds: three }", ".rounds"},
		"a fraction":      {"{ rounds: 2.5 }", ".rounds"},
		"another key":     {"{ turns: 2 }", ".turns"},
	} {
		t.Run(name, func(t *testing.T) {
			thing := refusals(t, namesStatusWith(t, "until: { rounds: 10 } }\n        cost", "until: "+tc.written+" }\n        cost"))
			line := refusals(t, namesStatusWith(t, lineUntil, strings.Replace(lineUntil, "until: { rounds: 10 }", "until: "+tc.written, 1)))
			thingMsg := messageAt(t, thing, tonicAt+".until"+tc.suffix)
			require.NotEmpty(t, thingMsg)
			require.Equal(t, messageAt(t, line, lineAt+tc.suffix), thingMsg, "one judge, one sentence")
		})
	}
}

// messageAt is the one refusal at a path.
func messageAt(t *testing.T, errs []dungeonspec.FieldError, path string) string {
	t.Helper()
	var found []string
	for _, e := range errs {
		if e.Path == path {
			found = append(found, e.Message)
		}
	}
	require.Len(t, found, 1, "one refusal at %s, among %v", path, errs)

	return found[0]
}

// Test 5 is left out: nothing in this module lists or complains of a declared
// status that no line gives (rpg-project#1551, F6), so there is no reader to
// show an absence with.

// Test 6: every place a thing is carried names the status the same way.
func TestAThingNamesAStatus_EveryPlaceNamesIt(t *testing.T) {
	compiled := loadNamesStatus(t, namesStatusSource(t))

	blocks := tonicBlocks(t, compiled)
	require.Len(t, blocks, 4, "the reader finds the tonic in all four places")
	for _, place := range []string{"equipment of goblin-1", "prop table", "give of hand-over", "take of take-back"} {
		require.Contains(t, blocks, place)
		give := giveOf(t, blocks[place])
		require.JSONEq(t, `"bulls-strength"`, string(give["status"]), place)
		require.NotContains(t, give, "defined", place)
	}
}

// Test 7: two things naming one status name the one listed status.
func TestAThingNamesAStatus_TwoThingsNamingOneStatusNameTheOneListed(t *testing.T) {
	source := namesStatusWith(t, "statuses:\n", "  bulls-flask:\n    name: Bull's flask\n    lets:\n"+
		"      - give: { status: bulls-strength }\nstatuses:\n")
	source = strings.Replace(source, "      goblin-2:\n        options:", "      goblin-2:\n        equipment: [bulls-flask]\n        options:", 1)
	compiled := loadNamesStatus(t, source)

	var flask json.RawMessage
	for _, m := range compiled.Monsters {
		for _, g := range m.Equipment {
			if g.ID == "bulls-flask" {
				flask = g.Item
			}
		}
	}
	require.NotEmpty(t, flask, "goblin-2 carries the flask")
	tonic := tonicBlocks(t, compiled)["equipment of goblin-1"]
	require.Equal(t, string(giveOf(t, tonic)["status"]), string(giveOf(t, flask)["status"]), "one id")
	require.NotContains(t, giveOf(t, flask), "defined", "nothing of the status")
	require.Contains(t, compiled.Statuses, "bulls-strength", "the site lists it once")
}

// Test 8: a thing that gives a heal and names no status compiles to the bytes
// the code before this slice compiled it to (taken from origin/main first).
func TestAThingNamesAStatus_AHealThingCompilesAsItAlwaysDid(t *testing.T) {
	source := namesStatusWith(t, tonicGive, "      - give: { heal: 2d4+2 }\n")
	i, j := strings.Index(source, "statuses:\n"), strings.Index(source, "room:\n")
	source = source[:i] + source[j:]
	source = strings.Replace(source, "          - id: brace\n            say: Stand firm.\n            success:\n              - say: Hold.\n"+lineUntil, "", 1)
	compiled := loadNamesStatus(t, source)

	blocks := tonicBlocks(t, compiled)
	require.Len(t, blocks, 4)
	for place, block := range blocks {
		require.Equal(t, healBlock, string(block), place)
	}
	raw, err := json.Marshal(compiled)
	require.NoError(t, err)
	sum := sha256.Sum256(raw)
	require.Equal(t, healGolden, hex.EncodeToString(sum[:]))
}
