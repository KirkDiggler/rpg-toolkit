// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// status_beat_test.go is A CREATURE'S MACHINE REACTS TO A STATUS AT ONCE
// (rpg-project#1656, ruling 38 on rpg-project#851): `status_given:<id>` and
// `status_ended:<id>` are beats a state can react to, spelt as `topic:<id>` is.
// `drunk` is OUR placeholder, not the operator's content.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// statusBeatSite is the small site with a routine that moves playing -> loud
// on `on`, with the statuses given.
func statusBeatSite(statuses, on string) string {
	return v4With(statuses+calmWorld+"behaviorDefinitions:\n  moody:\n    recipe:\n      ref: site:behaviors:moody\n"+
		"      initial: playing\n      states:\n        playing:\n          transitions:\n"+
		"            - { on: "+on+", to: loud }\n"+
		"            - { on: time, do: [{ pick: time }] }\n"+
		"        loud:\n          transitions:\n            - { on: time, do: [{ pick: time }] }\n"+
		"    table: { time: [ { hold: {} } ] }\n",
		"    propBindings:\n      table: { holdable: true }\n"+
			"    monsterBindings:\n      goblin-1:\n        faction: watch\n        behaviors:\n          - id: mood\n            use: moody\n")
}

const statusBeatAt = "behaviorDefinitions.moody.recipe.states.playing.transitions[0].on"

func TestAStepOnStatusGivenCompiles(t *testing.T) {
	require.Empty(t, refusals(t, statusBeatSite(drunkStatuses, "status_given:drunk")))
	require.Empty(t, refusals(t, statusBeatSite(drunkStatuses, "status_ended:drunk")))
}

func TestAStepOnAStatusTheSiteDoesNotHaveIsRefused(t *testing.T) {
	require.Empty(t, refusals(t, statusBeatSite(drunkStatuses, "status_given:drunk")), "positive first: a declared id compiles")
	requireExactDefect(t, refusals(t, statusBeatSite(drunkStatuses, "status_given:tipsy")), statusBeatAt,
		"`status_given:tipsy` names a status this site does not declare: the statuses declared are drunk, sober-ish")
	requireExactDefect(t, refusals(t, statusBeatSite(drunkStatuses, "status_ended:tipsy")), statusBeatAt,
		"`status_ended:tipsy` names a status this site does not declare: the statuses declared are drunk, sober-ish")
	requireExactDefect(t, refusals(t, statusBeatSite("", "status_given:drunk")), statusBeatAt,
		"`status_given:drunk` names a status this site does not declare: this site declares no statuses")
}

func TestAStepOnARulebookStatusCompilesWithTheNames(t *testing.T) {
	require.Empty(t, refusalsWith(t, statusBeatSite("", "status_given:blessed"), ruleNames))
	requireExactDefect(t, refusals(t, statusBeatSite("", "status_given:blessed")), statusBeatAt,
		"`status_given:blessed` names a status this site does not declare: this site declares no statuses")
	requireExactDefect(t, refusalsWith(t, statusBeatSite("", "status_ended:blesed"), ruleNames), statusBeatAt,
		"`status_ended:blesed` names a status this site does not declare: this site declares no statuses; the nearest of the rulebook's statuses are blessed")
}

// THE COMPILED SITE, STEPPED: a creature whose machine waits on
// `status_given:drunk` is in `playing`, and in `loud` before the verb returns.
// A machine actually stepping, not only the facts read.
func TestACompiledSiteStepsOnAGivenStatus(t *testing.T) {
	enc, _, _ := statusPlay(t, statusBeatSite(drunkStatuses, "status_given:drunk"))
	require.Equal(t, "playing", stateOf(t, enc, "goblin-1"), "positive first: he starts in playing")

	out, err := enc.LandStatusChanges(&encounter.LandStatusChangesInput{
		Member: "goblin-1", Changes: []encounter.StatusChange{{ID: "drunk", Giver: "hero"}}})
	require.NoError(t, err)
	require.Equal(t, []encounter.StatusChange{{ID: "drunk", Giver: "hero"}}, out.Landed)
	require.Equal(t, "loud", stateOf(t, enc, "goblin-1"), "his own machine reacted to the giving at once")

	other, err := enc.LandStatusChanges(&encounter.LandStatusChangesInput{
		Member: "goblin-2", Changes: []encounter.StatusChange{{ID: "drunk", Giver: "hero"}}})
	require.NoError(t, err)
	require.Empty(t, other.Landed, "a machine with no matching transition receives no beat")
}
