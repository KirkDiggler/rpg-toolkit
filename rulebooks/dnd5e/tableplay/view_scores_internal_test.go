// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAViewClonesItsScores: a step carries cloneView(view), so a step's scores
// must not share a backing array with the view they were copied from. The names
// and values are placeholders of ours.
func TestAViewClonesItsScores(t *testing.T) {
	v := View{Scores: []ScoreView{{Name: "bar (placeholder)", Value: 12}, {Name: "drinks (placeholder)", Member: "alice", Value: 3}}}
	require.NotEmpty(t, v.Scores, "positive first")
	c := cloneView(v)
	assert.Equal(t, v.Scores, c.Scores)
	c.Scores[0].Value = 999
	assert.Equal(t, 12, v.Scores[0].Value, "editing the copy does not move the original")
	assert.Nil(t, cloneView(View{}).Scores, "an empty list stays nil")
}
