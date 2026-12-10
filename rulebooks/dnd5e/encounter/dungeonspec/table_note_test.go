// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// table_note_test.go is A TABLE'S CAUGHT TOPIC (rpg-project#1527, story #1458),
// as an author writes it: `caughtTopic: cheated` on a table counts as a topic
// the site gives, so a step may wait for `on: topic:cheated`. Every word and
// name here is a test fixture; no authored site writes a caught topic.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// caughtStates is a guard that steps when the topic `cheated` is given.
const caughtStates = `        in-hall:
          transitions:
            - on: topic:cheated
              to: alert
              reason: caught a cheat
        alert: {}
`

// caughtTables is the table block a site declares, with caught the lines
// written under the table (empty for none).
func caughtTables(caught string) string {
	return "\ngames:\n  ladys-favor:\n    name: Lady's Favor\n    scores:\n      pot: { shared: true }\n" +
		"    steps:\n      - settle: { from: pot }\n    moves:\n      roll: { onYourTurn: true }\n" +
		"    winner: { lowest: total }\n    tie: split\n" +
		"gameTables:\n  - id: mess-hall-table\n    name: The mess hall table\n    game: ladys-favor\n    payout: pot\n" +
		"    stake: \"2 sp\"\n" + caught + "    seats:\n      - npc: goblin-1\n        purse: \"3 gp\"\n"
}

func caughtSite(caught string) string {
	return valueSiteWith(caughtStates, caughtTables(caught), topicBar)
}

func TestDungeonspec_CaughtTopic_ATableGivesItsCaughtTopic(t *testing.T) {
	// The step waits for a topic nothing gives: refused.
	errs := refusals(t, caughtSite(""))
	requireRefusedAt(t, errs, "behaviorDefinitions.captain-policy.recipe.states.in-hall.transitions[0].on",
		`"cheated" is a topic no line's success or failure row and no routine's state gives, so no telling could ever wake this step`)

	// A table that names it gives it, and the same step compiles.
	compiled := loadSource(t, caughtSite("    caughtTopic: cheated\n"))
	require.Equal(t, "cheated", compiled.GameTables[0].CaughtTopic)
	require.NotNil(t, monsterNamed(t, compiled, "goblin-1").Behaviors, "the guard compiled with its machine")
}

func TestDungeonspec_CaughtTopic_IsOmittedWhenEmpty(t *testing.T) {
	written := loadSource(t, caughtSite("    caughtTopic: cheated\n"))
	raw, err := json.Marshal(written.GameTables)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"caughtTopic":"cheated"`, "a written topic is in the compiled picture")

	plain := loadSource(t, strings.Replace(caughtSite(""), "on: topic:cheated", "on: heard", 1))
	require.Empty(t, plain.GameTables[0].CaughtTopic)
	out, err := json.Marshal(plain.GameTables)
	require.NoError(t, err)
	require.NotContains(t, string(out), "caughtTopic")
}

func TestDungeonspec_CaughtTopic_AnUnknownKeyOnATableNamesIt(t *testing.T) {
	errs := refusals(t, caughtSite("    caughtTopik: cheated\n"))
	requireRefusedAt(t, errs, "gameTables[0].caughtTopik", `"caughtTopik" is not a key this build reads: they are caughtTopic,`)
}
