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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const (
	stateStatusID = "marched-to-the-cells"

	// outcomesRegion is the outcomes site's one region, a place a state's
	// giving may name.
	outcomesRegion = "room-1-region"

	// stateStatusWords is how a refusal lists who a state's status can be given
	// to: the table's words at `state.apply_status.to`, each with its label.
	stateStatusWords = "`the_one_named`, the one the beat names, or `party_in_sight`, the party of the one the beat names that it sees, " +
		"or `the_gone`, the party of the one the beat names that it saw and does not see now"
)

// stateStatusGive is the one thing the Story writes, with the fragment given.
func stateStatusGive(inside string) string {
	return "    outcomes:\n      back-to-gate:\n        - apply_status: { " + inside + " }\n"
}

// stateStatusSite is the outcomes site with the outcomes block given.
func stateStatusSite(states, outcomes string) string {
	return outcomesSiteWith(states, outcomes, "")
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
		require.Nil(t, got[0].ApplyStatus.Until)
		require.Nil(t, got[0].ApplyStatus.With)
	}
	require.Equal(t, []string{outcomesAt + ".back-to-gate[0].apply_status.status"}, namedAt(compiled, stateStatusID),
		"the site names it once, at the state's giving")
}

// A state's giving names the place its status sets its holder down in, as a
// row's does (rpg-project#1932): a region of the site, carried as the
// grant's `with`.
func TestDungeonspec_AStatesStatusCarriesItsPlace(t *testing.T) {
	compiled := loadSource(t, stateStatusSite(outcomesStates,
		stateStatusGive("status: "+stateStatusID+", to: the_one_named, place: "+outcomesRegion)))
	got := monsterNamed(t, compiled, "goblin-1").Outcomes["back-to-gate"][0].ApplyStatus
	require.Equal(t, map[string]any{"place": outcomesRegion}, got.With)
	require.Equal(t, []dungeonspec.StatusGiving{{At: outcomesAt + ".back-to-gate[0].apply_status.status", Place: outcomesRegion}},
		givingsOf(compiled, stateStatusID), "the state's giving and the place it names")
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
			name: "a place that is no region", states: outcomesStates,
			outcomes: stateStatusGive("status: " + stateStatusID + ", to: the_one_named, place: " + outcomesRegion + "x"), path: at + ".apply_status.place",
			sentence: `"` + outcomesRegion + `x" is not a region of this site: the nearest regions are ` + outcomesRegion,
		},
		{
			name: "a blank place", states: outcomesStates,
			outcomes: stateStatusGive("status: " + stateStatusID + ", to: the_one_named, place: ~"), path: at + ".apply_status.place",
			sentence: "a giving's `place` names the region its holder is set down in: write place: <region>, a region of this site",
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
				"it is read on heard, seen, topic, topic:, status_given:, status_ended:, barred and approached",
		},
		{
			name: "two kinds", states: outcomesStates,
			outcomes: stateStatusGive("status: "+stateStatusID+", to: the_one_named") + "          give: { topic: caught-lying, to: itself, about: the_one_named }\n",
			path:     at, sentence: "a consequence is one kind, not two",
		},
		{
			name: "no kind", states: outcomesStates,
			outcomes: "    outcomes:\n      back-to-gate:\n        - {}\n", path: at,
			sentence: "a state's consequence is `give: { topic, to: itself, about: the_one_named }`, `apply_status: { status, to, until, place }`, `open_area: <area>` or `close_area: <area>`",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireRefusedAt(t, refusals(t, stateStatusSite(tc.states, tc.outcomes)), tc.path, tc.sentence)
		})
	}
}
