// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// state_status_test.go is A CREATURE'S MACHINE STATE GIVES A STATUS, WRITTEN
// (rpg-project#989, slice rpg-project#1326): a behaviour definition's
// `outcomes` may say `apply_status` on a state, and every refusal it has is at
// the author's own path.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	stateStatusID    = "marched-to-the-cells"
	stateStatusBlock = `{"again":"ignored","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"name":"Marched"}`

	// stateStatusDeclared is the site's one declared status.
	stateStatusDeclared = "statuses:\n  " + stateStatusID + ":\n    name: Marched\n    changes:\n      - advantage: saves\n" +
		"    maintenance:\n      - ends_on: rest\n    again: ignored\n"

	// stateStatusWords is how a refusal lists who a state's status can be given
	// to: the table's words at `state.apply_status.to`, each with its label.
	stateStatusWords = "`the_one_named`, the one the beat names, or `party_in_sight`, the party of the one the beat names that it sees, " +
		"or `the_gone`, the party of the one the beat names that it saw and does not see now"
)

// stateStatusGive is the one thing the Story writes, with the fragment given.
func stateStatusGive(inside string) string {
	return "    outcomes:\n      back-to-gate:\n        - apply_status: { " + inside + " }\n"
}

// stateStatusSite is the outcomes site with the status declared and the
// outcomes block given.
func stateStatusSite(states, outcomes string) string {
	return strings.Replace(outcomesSiteWith(states, outcomes, ""), "behaviorDefinitions:\n", stateStatusDeclared+"behaviorDefinitions:\n", 1)
}

// Test 1: it compiles from content.
func TestDungeonspec_AStatesStatusCompilesOntoTheCreatureWhoseBodyRunsIt(t *testing.T) {
	compiled := loadSource(t, stateStatusSite(outcomesStates, stateStatusGive("status: "+stateStatusID+", to: the_one_named")))

	for _, id := range []string{"goblin-1", "goblin-2"} {
		got := monsterNamed(t, compiled, id).Outcomes["back-to-gate"]
		require.Len(t, got, 1, "%s runs the definition as its body", id)
		require.NotNil(t, got[0].ApplyStatus)
		require.Equal(t, stateStatusID, got[0].ApplyStatus.ID)
		require.Equal(t, encounter.WhoTheOneNamed, got[0].ApplyStatus.To)
		require.JSONEq(t, stateStatusBlock, string(got[0].ApplyStatus.Status), "carried in the author's words")
		require.Nil(t, got[0].ApplyStatus.Until)
	}
}

func TestDungeonspec_AStatesStatusMayLastARun(t *testing.T) {
	compiled := loadSource(t, stateStatusSite(outcomesStates,
		stateStatusGive("status: "+stateStatusID+", to: the_gone, until: { rounds: 3 }")))

	got := monsterNamed(t, compiled, "goblin-1").Outcomes["back-to-gate"][0].ApplyStatus
	require.Equal(t, &encounter.StatusUntil{Rounds: 3}, got.Until)
	require.Equal(t, encounter.WhoTheGone, got.To)
}

// Test 2: refused where it is wrong, each at its path with its sentence.
func TestDungeonspec_AStatesStatusIsRefusedWhereItIsWrong(t *testing.T) {
	at := outcomesAt + ".back-to-gate[0]"
	timed := strings.Replace(outcomesStates, "on: heard\n              when: { fact: { name: heard.claim, op: eq, value: failed } }", "on: time", 1)
	cases := []struct{ name, states, outcomes, path, sentence string }{
		{
			name: "a status the site does not define", states: outcomesStates,
			outcomes: stateStatusGive("status: weary, to: the_one_named"), path: at + ".apply_status.status",
			sentence: `"weary" is not a status of this site: the statuses declared are ` + stateStatusID,
		},
		{
			name: "no status written", states: outcomesStates,
			outcomes: stateStatusGive("to: the_one_named"), path: at + ".apply_status.status",
			sentence: "apply_status names the status given: write `status: <id>`",
		},
		{
			name: "to missing", states: outcomesStates,
			outcomes: stateStatusGive("status: " + stateStatusID), path: at + ".apply_status.to",
			sentence: "apply_status names who receives it: write `to:` as " + stateStatusWords,
		},
		{
			name: "to a row's word", states: outcomesStates,
			outcomes: stateStatusGive("status: " + stateStatusID + ", to: speaker"), path: at + ".apply_status.to",
			sentence: `"speaker" is not who a state's status can be given to: write ` + "`to:` as " + stateStatusWords,
		},
		{
			name: "to itself", states: outcomesStates,
			outcomes: stateStatusGive("status: " + stateStatusID + ", to: itself"), path: at + ".apply_status.to",
			sentence: `"itself" is not who a state's status can be given to: write ` + "`to:` as " + stateStatusWords,
		},
		{
			name: "until out of range", states: outcomesStates,
			outcomes: stateStatusGive("status: " + stateStatusID + ", to: the_one_named, until: { rounds: 0 }"), path: at + ".apply_status.until.rounds",
			sentence: untilRoundsSentence,
		},
		{
			name: "a beat that names nobody", states: timed,
			outcomes: stateStatusGive("status: " + stateStatusID + ", to: the_one_named"), path: at + ".apply_status.to",
			sentence: "\"back-to-gate\" is entered on `time`, which names nobody, so `the_one_named` has no one to receive it: " +
				"it is read on heard, seen, topic, barred and approached",
		},
		{
			name: "two kinds", states: outcomesStates,
			outcomes: stateStatusGive("status: "+stateStatusID+", to: the_one_named") + "          give: { topic: caught-lying, to: itself, about: the_one_named }\n",
			path:     at, sentence: "a consequence is one kind, not two",
		},
		{
			name: "no kind", states: outcomesStates,
			outcomes: "    outcomes:\n      back-to-gate:\n        - {}\n", path: at,
			sentence: "a state's consequence is `give: { topic, to: itself, about: the_one_named }` or `apply_status: { status, to, until }`",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireRefusedAt(t, refusals(t, stateStatusSite(tc.states, tc.outcomes)), tc.path, tc.sentence)
		})
	}
}

// Test 2, a conversation's state: refused at its path.
func TestDungeonspec_AConversationsStateGivesNoStatus(t *testing.T) {
	root := stateStatusDeclared + strings.Replace(frontGateSource, "        admitted: { terminal: true }\n",
		"        admitted: { terminal: true }\n", 1) +
		"    outcomes:\n      admitted:\n        - apply_status: { status: " + stateStatusID + ", to: speaker }\n"
	errs := refusals(t, gateWith(root, guestClaim))

	requireRefusedAt(t, errs, "interactions.front-gate.outcomes.admitted[0]",
		"a conversation's state gives no status: a line's row gives one, or a creature's own machine does on entering a state")
}
