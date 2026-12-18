// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later
package conditions_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// testdata/wished/dodging_judge.txt is Example_wishedDodging's output at the
// commit where the hand-written Dodging was written down (d9518e3a), copied
// from what running the example printed: one line per step, "<step>: by hand
// <answer>, wished <answer>". It is the judge, and is never edited.
//
// The rebuilt Dodging is given in a world of its own and asked the same
// steps; each answer must be the hand-written one, word for word.
func TestTheRebuiltDodgingAnswersAsTheJudge(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(wishedDir, "dodging_judge.txt"))
	require.NoError(t, err)
	judged := map[string]string{}
	order := []string{}
	for _, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		step, rest, ok := strings.Cut(line, ": by hand ")
		require.True(t, ok, "a judge line names its step: %q", line)
		answer, _, ok := strings.Cut(rest, ", wished ")
		require.True(t, ok, "a judge line names the wished answer: %q", line)
		judged[step] = answer
		order = append(order, step)
	}
	rebuilt, _, again := dodgingGives()
	steps := dodgingSteps(again)
	require.Len(t, steps, len(order), "one step for each judge line")
	answers, err := playAnswers([]func(*definitionWorld) error{rebuilt}, steps)
	require.NoError(t, err)
	for i, step := range steps {
		require.Equal(t, order[i], step.say, "the steps run in the judge's order")
		require.Equal(t, judged[step.say], answers[i][0], step.say)
	}
}
