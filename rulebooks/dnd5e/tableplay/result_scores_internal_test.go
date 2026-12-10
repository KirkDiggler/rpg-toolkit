// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAResultClonesItsScores: the view's Last and Past are copies of the kept
// results, so a result's scores must not share a backing array with the original
// (mutant: drop the clone of Scores in cloneResult). Names and values are
// placeholders of ours.
func TestAResultClonesItsScores(t *testing.T) {
	r := HandResult{Hand: 1, Scores: []ScoreView{{Name: "drinks (placeholder)", Member: "alice", Value: 3}}}
	require.NotEmpty(t, r.Scores, "positive first")
	c := cloneResult(r)
	assert.Equal(t, r.Scores, c.Scores)
	c.Scores[0].Value = 999
	assert.Equal(t, 3, r.Scores[0].Value, "editing the copy does not move the original")
	assert.Nil(t, cloneResult(HandResult{}).Scores, "an empty list stays nil")

	all := cloneResults([]HandResult{r})
	all[0].Scores[0].Value = 777
	assert.Equal(t, 3, r.Scores[0].Value)
}
