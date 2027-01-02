// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// TestACompositionThatCannotCarryOutItsAnswerStandsTheCreatureTold pins the
// BehaviorDriver's half of ruling 26a (rpg-project#1949): a composition whose
// pick cannot be turned into an action stands the creature, told, with the
// host's diagnostic, round after round. Every door refuses such a row, so the
// scene swaps the composer for one holding it after the member is seated:
// the blob past validation this branch exists for.
func TestACompositionThatCannotCarryOutItsAnswerStandsTheCreatureTold(t *testing.T) {
	enc, driver := wakeHall(t, monster("m-lost", 6, 2, holds()))
	m := enc.members["m-lost"]
	spec := m.behaviors.input.Instances[0].Instance
	spec.Table = Table{AnswerTime: {{Weight: 1, Flee: true}}}
	vocab := machineVocabulary()
	for beat, definition := range vocabularyFor(&spec.Recipe).Beats {
		vocab.Beats[beat] = definition
	}
	composer, err := behavior.NewComposer(&behavior.ComposerConfig{Vocabulary: vocab, Instances: []behavior.InstanceSpec{spec}})
	require.NoError(t, err)
	m.behaviors.composer = composer

	for round := 1; round <= 2; round++ {
		require.NoError(t, enc.spendWorldAction("alice"), "round %d: the world goes on", round)
		require.Len(t, driver.asked, round, "the creature's turn came round")

		var stayed []map[string]any
		for _, beat := range beatsTagged(t, enc, BeatStayed) {
			if beat["member"] == "m-lost" {
				stayed = append(stayed, beat)
			}
		}
		require.Len(t, stayed, round, "told each turn")
		require.Equal(t, standUnworkable.String(), stayed[round-1]["cause"])
		require.Equal(t, standUnworkableWhy, stayed[round-1]["why"])

		read, err := enc.ReadRecord(&ReadRecordInput{})
		require.NoError(t, err)
		var diags []map[string]any
		for _, entry := range read.Entries {
			if entry.Tags["tag"] == BeatStandDiagnostic {
				var beat map[string]any
				require.NoError(t, json.Unmarshal(entry.Payload, &beat))
				diags = append(diags, beat)
			}
		}
		require.Len(t, diags, round, "the host is told each turn")
		require.Equal(t, "m-lost", diags[round-1]["member"])
		require.Equal(t, `behaviors "m-lost": its "time" table, entry 0: "flee" under `+"`time`"+` cannot be carried out`,
			diags[round-1]["diagnostic"])
	}
}

// TestOnlyAnAnswerThatCannotBeCarriedOutIsAStand pins the classification as a
// value: [ErrBadAnswer] from the translation stands the creature, and any
// other error, a fault, does not.
func TestOnlyAnAnswerThatCannotBeCarriedOutIsAStand(t *testing.T) {
	pick := &behavior.PickOutput{Key: AnswerTime, Path: []int{3, 1}, Answer: Answer{Flee: true}}

	stand, ok := unworkableStand(`table driver "g"`, pick, fmt.Errorf("wrapped: %w", ErrBadAnswer))
	require.True(t, ok)
	require.Equal(t, Pass{Cause: standUnworkable, Why: standUnworkableWhy,
		Diagnostic: `table driver "g": its "time" table, entry 3.1: "flee" under ` + "`time`" + ` cannot be carried out`}, stand)

	for _, fault := range []error{errors.New("the store could not be read"), ErrNoRoller, ErrBadIntent} {
		_, ok := unworkableStand(`table driver "g"`, pick, fault)
		require.False(t, ok, "%v is a fault, and fails", fault)
	}
}
