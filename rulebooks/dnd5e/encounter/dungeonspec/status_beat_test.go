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
// on `on`.
func statusBeatSite(on string) string {
	return v4With(calmWorld+"behaviorDefinitions:\n  moody:\n    recipe:\n      ref: site:behaviors:moody\n"+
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
	require.Empty(t, refusals(t, statusBeatSite("status_given:drunk")))
	require.Empty(t, refusals(t, statusBeatSite("status_ended:drunk")))
}

// A STEP'S STATUS IS NAMED AT ITS PATH (rpg-project#1932), a rulebook's as any
// other's: the host checks it against the world's list and the rulebook.
func TestAStepsStatusIsNamedAtItsPath(t *testing.T) {
	for _, on := range []string{"status_given:tipsy", "status_ended:tipsy"} {
		c := loadSource(t, statusBeatSite(on))
		require.Equal(t, []string{statusBeatAt}, namedAt(c, "tipsy"), on)
	}
	c := loadSource(t, statusBeatSite("status_given:blessed"))
	require.Equal(t, []string{statusBeatAt}, namedAt(c, "blessed"), "a rulebook status needs no names handed in")
}

// THE COMPILED SITE, STEPPED: a creature whose machine waits on
// `status_given:drunk` is in `playing`, and in `loud` before the verb returns.
// A machine actually stepping, not only the facts read.
func TestACompiledSiteStepsOnAGivenStatus(t *testing.T) {
	enc, _, _ := statusPlay(t, statusBeatSite("status_given:drunk"))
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
