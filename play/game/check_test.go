// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func TestCheckAcceptsTheLadysDefinition(t *testing.T) {
	require.NoError(t, game.Check(&game.CheckInput{Definition: ladys()}))
}

func TestCheckRefusesAWordOutsideTheListByName(t *testing.T) {
	def := ladys()
	def.Steps = append(def.Steps, game.Step{Word: "loop"})
	err := game.Check(&game.CheckInput{Definition: def})
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), "loop")
	for _, w := range []string{"setup", "open", "turns", "round", "repeat", "settle"} {
		require.Contains(t, err.Error(), w)
	}
	require.Len(t, game.StepWords(), 6)
}

func TestCheckRefusesAWordNestedInsideAStep(t *testing.T) {
	def := ladys()
	def.Steps = []game.Step{{Word: game.StepRepeat, Steps: []game.Step{{Word: "loop"}}}}
	require.ErrorIs(t, game.Check(&game.CheckInput{Definition: def}), game.ErrUnknownWord)
}

func TestCheckRefusesATestKindOutsideTheList(t *testing.T) {
	def := ladys()
	def.Moves[0].When = []game.Test{{Kind: "greater", Count: "cup", N: 1}}
	err := game.Check(&game.CheckInput{Definition: def})
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), "greater")
	for _, k := range game.TestKinds() {
		require.Contains(t, err.Error(), string(k))
	}

	def = ladys()
	def.Steps[1].Done = []game.Test{{Kind: "greater"}}
	require.ErrorIs(t, game.Check(&game.CheckInput{Definition: def}), game.ErrUnknownWord)
}

func TestCheckRefusesAWinnerOrTieRuleOutsideTheList(t *testing.T) {
	def := ladys()
	def.Winner = "median"
	err := game.Check(&game.CheckInput{Definition: def})
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), "median")

	def = ladys()
	def.Tie = "coin-flip"
	require.ErrorIs(t, game.Check(&game.CheckInput{Definition: def}), game.ErrUnknownWord)
}

func TestCheckRefusesANameUsedTwiceOrANoScore(t *testing.T) {
	cases := map[string]func(*game.Definition){
		"move twice":       func(d *game.Definition) { d.Moves = append(d.Moves, d.Moves[0]) },
		"score twice":      func(d *game.Definition) { d.Scores = append(d.Scores, d.Scores[0]) },
		"uses":             func(d *game.Definition) { d.Moves[2].Uses = "nope" },
		"sets":             func(d *game.Definition) { d.Moves[1].Sets = "nope" },
		"pot":              func(d *game.Definition) { d.Pot = "nope" },
		"carry":            func(d *game.Definition) { d.Carry = "nope" },
		"into":             func(d *game.Definition) { d.Steps[0].Into = "nope" },
		"pot per player":   func(d *game.Definition) { d.Pot = "palm-uses" },
		"carry per player": func(d *game.Definition) { d.Carry = "palm-uses" },
		"into per player":  func(d *game.Definition) { d.Steps[0].Into = "palm-uses" },
		"reaches":          func(d *game.Definition) { d.Moves[0].When = []game.Test{{Kind: game.TestReaches, Count: "nope", N: 1}} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			def := ladys()
			mutate(&def)
			require.ErrorIs(t, game.Check(&game.CheckInput{Definition: def}), game.ErrBadDefinition)
		})
	}
}

func TestCheckRefusesAPerPlayerPotByName(t *testing.T) {
	def := ladys()
	def.Scores[0].PerPlayer = true // the pot, as the reviewer's probe wrote it
	err := game.Check(&game.CheckInput{Definition: def})
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"pot"`)
	require.Contains(t, err.Error(), "shared")
	_, err = game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.ErrorIs(t, err, game.ErrBadDefinition, "the game never starts, so Settle cannot lose a pot")
}

func TestCheckRefusesAGameThatSettlesWithoutItsRules(t *testing.T) {
	// positive first: a game with no settle step and no pot leaves both empty.
	quiet := game.Definition{Moves: []game.Move{{Name: "wave"}}}
	require.NoError(t, game.Check(&game.CheckInput{Definition: quiet}))
	require.NoError(t, game.Check(&game.CheckInput{Definition: ladys()}))

	cases := map[string]struct {
		mutate func(*game.Definition)
		names  string
		lists  []string
	}{
		"no winner": {func(d *game.Definition) { d.Winner = "" }, "winner", []string{"lowest", "highest"}},
		"no tie":    {func(d *game.Definition) { d.Tie = "" }, "tie", []string{"split"}},
		"nested settle": {func(d *game.Definition) {
			d.Steps = []game.Step{{Word: game.StepRepeat, Steps: []game.Step{{Word: game.StepSettle}}}}
			d.Pot, d.Carry, d.Winner = "", "", ""
		}, "winner", []string{"lowest", "highest"}},
		"pot only": {func(d *game.Definition) { d.Steps, d.Winner, d.Tie = nil, "", "" }, "winner", []string{"lowest", "highest"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			def := ladys()
			tc.mutate(&def)
			err := game.Check(&game.CheckInput{Definition: def})
			require.ErrorIs(t, err, game.ErrBadDefinition)
			require.Contains(t, err.Error(), tc.names)
			for _, w := range tc.lists {
				require.Contains(t, err.Error(), w)
			}
		})
	}
}
