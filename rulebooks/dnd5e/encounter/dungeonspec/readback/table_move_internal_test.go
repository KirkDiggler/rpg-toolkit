// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// A table move is said part by part in the order the table plays it, in full
// and folded, and says only the words the author wrote.
func TestATableMoveIsSaidInFullAndFolded(t *testing.T) {
	yes, no := true, false
	for name, c := range map[string]struct {
		move       *behavior.Move
		full, fold string
	}{
		"keep best":   {&behavior.Move{Keep: &behavior.Keep{Best: 2}}, "at a table game keeps the best 2 dice showing", "keeps best 2"},
		"best scores": {&behavior.Move{Keep: &behavior.Keep{BestScores: 3}}, "at a table game keeps every die that scores as well as the 3rd best", "keeps best 3 scores"},
		"faces":       {&behavior.Move{Keep: &behavior.Keep{Faces: []int{3, 1}}}, "at a table game keeps every die showing 3 or 1", "keeps 3, 1"},
		"turn then keep": {&behavior.Move{Turn: "worst", Keep: &behavior.Keep{Best: 2}},
			"at a table game turns his worst die to the best face, then keeps the best 2 dice showing", "turns worst, then keeps best 2"},
		"watch":    {&behavior.Move{Watch: &yes}, "at a table game watches the hand", "watches"},
		"no watch": {&behavior.Move{Watch: &no}, "at a table game does not watch the hand", "does not watch"},
	} {
		require.Equal(t, c.full, moveWords(c.move, true), name)
		require.Equal(t, c.fold, moveWords(c.move, false), name)
	}
	require.Equal(t, []string{"1st", "2nd", "3rd", "4th", "11th", "12th", "13th", "21st"},
		[]string{ordinal(1), ordinal(2), ordinal(3), ordinal(4), ordinal(11), ordinal(12), ordinal(13), ordinal(21)})
}

// A row that moves is said in the row's own words, folded and full, beside its
// weight and condition.
func TestAMoveRowIsFoldedWithItsWeightAndItsCondition(t *testing.T) {
	forty := 40
	b := &builder{names: map[string]string{}, bundleSaid: map[string]string{}}
	require.Equal(t, "keeps best 2", b.shortRow(behavior.Answer{Weight: 1, Move: &behavior.Move{Keep: &behavior.Keep{Best: 2}}}))
	require.Equal(t, "keeps best 2 (weight 3)", b.shortRow(behavior.Answer{Weight: 3, Move: &behavior.Move{Keep: &behavior.Keep{Best: 2}}}))
	got := b.shortRow(behavior.Answer{Weight: 1, Move: &behavior.Move{Turn: "worst"},
		When: []behavior.When{{Number: &behavior.NumberWhen{Name: "pot", AtLeast: &forty}}}})
	require.Contains(t, got, "→ turns worst", got)
	full, _ := b.rowWords(behavior.Answer{Weight: 1, Move: &behavior.Move{Turn: "worst"}}, "the guard")
	require.Contains(t, full, "at a table game turns his worst die to the best face")
}
