// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	poisonName   = "Poisoned at the gate"
	antidoteName = "Antidote"
	poisonGiven  = "Poisoned given"
)

func antidoteScene(t *testing.T, antidote string) *statusScene {
	t.Helper()
	const poison = `statuses:
  poisoned-at-the-gate:
    name: Poisoned at the gate
    changes: [{ disadvantage: saves }]
    maintenance: [{ ends_when_given: antidote }]
    again: ignored
  antidote:
    name: Antidote
`
	const lines = `  the-remedies:
    lines:
      - id: take-poison
        say: Give me the sour drink.
        success:
          - say: Here is the sour drink.
            apply_status: { status: poisoned-at-the-gate, to: speaker }
      - id: take-antidote
        say: Give me the antidote.
        success:
          - say: Here is the antidote.
            apply_status: { status: antidote, to: speaker }
`
	return newStatusScene(t, session.Pass{}, []string{
		"statuses:\n", poison + antidote,
		"  the-remedies:\n    lines:\n", lines,
	}, fighter("alice", 40), fighter("bob", 40))
}

// curedRow is the story row of the poison ended by the antidote's giving,
// told with the word alice is read through ([ending.reason]). Which giving
// ended it is pinned by the verb: the row is absent before the antidote is
// given and present after.
func curedRow(t *testing.T, s *statusScene) string {
	t.Helper()
	return "Poisoned ended (" + givenEnding("antidote").reason(t, s.mgr, s.run, "alice") + ")"
}

// antidoteRows reads each member's own story, not the shared act view.
func antidoteRows(t *testing.T, s *statusScene, want ...string) {
	t.Helper()
	for _, reader := range []string{"alice", "bob"} {
		var rows []string
		for _, beat := range beatsNamed(storyBeats(t, s.mgr, s.run, reader), encounter.BeatActivationResult) {
			r, _ := beat.Fields["result"].(map[string]any)
			switch {
			case r["name"] == poisonName && r["kind"] == string(encounter.ResultConditionApplied):
				rows = append(rows, poisonGiven)
			case r["name"] == poisonName && r["kind"] == string(encounter.ResultConditionRemoved):
				reason, _ := r["reason"].(string)
				rows = append(rows, "Poisoned ended ("+reason+")")
			case r["name"] == antidoteName && r["kind"] == string(encounter.ResultConditionApplied):
				row := "Antidote given"
				if r["detail"] == "starts over" {
					row += " (starts over)"
				}
				rows = append(rows, row)
			}
		}
		assert.Equal(t, want, rows, "%s's own story", reader)
	}
}

func TestAnAntidoteThatHoldsNothingCuresWithEveryDose(t *testing.T) {
	s := antidoteScene(t, "    when_given: [{ heal: 2 }]\n")
	sheet := s.stored("alice")
	before := sheet.HitPoints
	sheet.HitPoints -= 4
	require.NoError(t, s.chars.SaveCharacter(context.Background(), sheet))
	s.givenBy("alice", "take-poison")
	require.Equal(t, 1, s.holds("alice", poisonName))
	antidoteRows(t, s, poisonGiven)

	s.givenBy("alice", "take-antidote")
	require.Equal(t, before-2, s.stored("alice").HitPoints, "the first dose heals")
	require.Zero(t, s.holds("alice", antidoteName), "the dose leaves no holding")
	assert.Zero(t, s.holds("alice", poisonName), "the first dose cures")
	antidoteRows(t, s, poisonGiven, curedRow(t, s))

	s.givenBy("alice", "take-poison")
	require.Equal(t, 1, s.holds("alice", poisonName))
	s.givenBy("alice", "take-antidote")
	require.Equal(t, before, s.stored("alice").HitPoints, "the second dose heals")
	require.Zero(t, s.holds("alice", antidoteName))
	assert.Zero(t, s.holds("alice", poisonName), "the second dose cures again")
	antidoteRows(t, s, poisonGiven, curedRow(t, s), poisonGiven, curedRow(t, s))
}

func TestAnAntidoteThatStartsOverCuresWhileStillHeld(t *testing.T) {
	s := antidoteScene(t, `    changes: [{ advantage: saves }]
    maintenance: [{ ends_on: rest }]
    again: starts over
`)
	s.givenBy("alice", "take-poison", "take-antidote")
	require.Zero(t, s.holds("alice", poisonName), "control: the first, held dose cures")
	require.Equal(t, 1, s.holds("alice", antidoteName))
	antidoteRows(t, s, poisonGiven, "Antidote given", curedRow(t, s))

	s.givenBy("alice", "take-poison")
	require.Equal(t, 1, s.holds("alice", poisonName))
	require.Equal(t, 1, s.holds("alice", antidoteName), "still held when the second dose comes")
	s.givenBy("alice", "take-antidote")
	require.Equal(t, 1, s.holds("alice", antidoteName), "one restarted holding, not two")
	assert.Zero(t, s.holds("alice", poisonName), "the second, already-held dose cures")
	antidoteRows(t, s, poisonGiven, "Antidote given", curedRow(t, s), poisonGiven, "Antidote given (starts over)", curedRow(t, s))
}

func TestTwoStartsOverCupsInTheSameRoundHalveTwice(t *testing.T) {
	s := newCoffeeRounds(t, restEnds+halfCoffee, 10,
		"    again: ignored\n  drunk:", "    again: starts over\n  drunk:")
	start := s.encs.byID[s.run].Clock.HighWater
	s.givenBy("alice", "drink-ale")
	assertDrunkDeadline(t, s, uint64(start)+10)
	s.givenBy("alice", "drink-coffee")
	assertDrunkDeadline(t, s, uint64(start)+5)
	require.Equal(t, 1, s.holds("alice", coffeeName))
	s.givenBy("alice", "drink-coffee")
	require.Equal(t, start, s.encs.byID[s.run].Clock.HighWater, "both cups at the same world round")
	require.Equal(t, 1, s.holds("alice", coffeeName))
	assertDrunkDeadline(t, s, uint64(start)+2)
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", drunkName), "one round is not two")
	s.wait("alice")
	checkDrunkEnding(t, s, endsRoundsPassed)
	coffeeRows(t, s, drunkGiven, coffeeGiven, "Coffee given (starts over)", endedRow(t, s, coffeeName, endsRoundsPassed), endedRow(t, s, drunkName, endsRoundsPassed))
}

func TestCoffeeThatHoldsNothingStartsTheNamedCount(t *testing.T) {
	const words = "The cup warms your hands."
	s := newCoffeeRounds(t, afterCoffee, 0,
		"    name: Coffee\n    maintenance: [{ ends_on: rest }]\n    again: ignored\n",
		"    name: Coffee\n    when_given: [fade_out, { words: "+words+" }, fade_in]\n",
		"{ status: coffee, to: speaker, until: { rounds: 1 } }", "{ status: coffee, to: speaker }")
	s.givenBy("alice", "drink-ale")
	require.Equal(t, 1, s.holds("alice", drunkName))
	s.givenBy("alice", "drink-coffee")
	require.Zero(t, s.holds("alice", coffeeName), "this cup is not a mark")
	require.Equal(t, 1, timesShown(s.shown("alice"), words))
	require.Zero(t, timesShown(s.shown("bob"), words), "the cup's own words are private")
	for range 3 {
		s.wait("alice")
		require.Equal(t, 1, s.holds("alice", drunkName))
	}
	s.wait("alice")
	checkDrunkEnding(t, s, endsAfterCoffee)
	coffeeRows(t, s, drunkGiven, endedRow(t, s, drunkName, endsAfterCoffee))
}
