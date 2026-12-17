// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_edge_internal_test.go is the edge a roll hands the table to break a tie between
// equal totals: what the roll added to its kept d20, a modifier and a die an effect adds
// (Bless's d4) alike.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func rollScore(t *testing.T, total int, components ...encounter.RollComponent) *tableplay.Score {
	t.Helper()
	raw, err := json.Marshal(encounter.RollCalculation{Components: components, Total: total})
	require.NoError(t, err)

	return &tableplay.Score{Total: total, Roll: raw}
}

// d20Component is a d20 pool whose kept die is the one at keptIndex of the faces rolled.
func d20Component(keptIndex int, rolled ...int) encounter.RollComponent {
	return encounter.RollComponent{Dice: &encounter.DiceTrace{
		Notation: "1d20", DieSize: 20, OriginalRolls: rolled, FinalRolls: rolled,
		KeptIndices: []int{keptIndex}, Subtotal: rolled[keptIndex],
	}}
}

func modifierComponent(value int) encounter.RollComponent {
	return encounter.RollComponent{Modifier: &value}
}

func TestAReadingsEdgeIsWhatTheRollAddedToItsKeptD20(t *testing.T) {
	cases := []struct {
		name  string
		score *tableplay.Score
		edge  int
	}{
		{"a modifier", rollScore(t, 15, d20Component(0, 12), modifierComponent(3)), 3},
		{"two modifiers", rollScore(t, 17, d20Component(0, 12), modifierComponent(3), modifierComponent(2)), 5},
		{"advantage keeps the first of two d20", rollScore(t, 18, d20Component(0, 15, 4), modifierComponent(3)), 3},
		{"disadvantage keeps the second of two d20", rollScore(t, 7, d20Component(1, 15, 4), modifierComponent(3)), 3},
		{"a flat penalty is a negative edge", rollScore(t, 10, d20Component(0, 12), modifierComponent(-2)), -2},
		{"a die an effect adds counts with the modifier", rollScore(t, 19, d20Component(0, 12), modifierComponent(3),
			encounter.RollComponent{Dice: &encounter.DiceTrace{Notation: "1d4", DieSize: 4, OriginalRolls: []int{4}, FinalRolls: []int{4}, Subtotal: 4}}), 7},
		{"no d20 in the working: the modifiers", rollScore(t, 5, modifierComponent(5)), 5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := reading(c.score, nil)
			require.NoError(t, err)
			require.Equal(t, c.edge, got.Edge)
			require.Equal(t, c.score.Total, got.Total)
		})
	}
}

func TestAReadingOfARollTheSessionCannotReadIsRefused(t *testing.T) {
	_, err := reading(&tableplay.Score{Total: 9, Roll: json.RawMessage(`{`)}, nil)
	require.ErrorIs(t, err, ErrInvalidSession)
}
