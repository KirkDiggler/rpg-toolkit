// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// taught_line_test.go is slice 8m (rpg-project#1381, step 8 of
// rpg-project#989): a line's note is heard by those who caught its words, so
// `heard_by` is written on a line that names no interaction.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// teachesAdmitted is a goblin line that names NO interaction and whose success
// gives `admitted` about the speaker, heard by whoever caught its words.
const teachesAdmitted = "          - { id: vouch-me, say: \"Let him through.\", success: [{ say: Aye., " +
	"give: { topic: admitted, to: spoken_to, about: speaker, heard_by: carriers_who_witnessed } }] }\n"

// Test 1: it compiles, and the engine is handed the hearers word.
func TestTaughtLine_AGiveHeardByLoadsOnALineThatNamesNoInteraction(t *testing.T) {
	compiled := loadSource(t, optionsOnGoblin(teachesAdmitted))
	var line *encounter.Option
	for _, o := range monsterNamed(t, compiled, "goblin-1").Options {
		if o.ID == "vouch-me" {
			line = &o
		}
	}
	require.NotNil(t, line, "the goblin carries the line")
	require.Nil(t, line.Advance, "it names no interaction")
	require.Equal(t, []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{Recognize: &encounter.Recognition{
		Topic: "admitted", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
		HeardBy: encounter.RecognitionCarriersWhoWitnessed,
	}}}}, line.Grants)
}

// Test 10: a machine state's note has no line, so it is still refused, in its
// own sentence; and the hearers' word is still the one word.
func TestTaughtLine_AStatesGiveStillHasNoHearers(t *testing.T) {
	outcomes := "    outcomes:\n      back-to-gate:\n        - give:\n            topic: caught-lying\n            to: itself\n" +
		"            about: the_one_named\n            heard_by: carriers_who_witnessed\n"
	requireRefusedAt(t, refusals(t, outcomesSiteWith(outcomesStates, outcomes, "")),
		outcomesAt+".back-to-gate[0].give.heard_by",
		"a state's note has no line, so nobody else hears it: omit heard_by")
}
