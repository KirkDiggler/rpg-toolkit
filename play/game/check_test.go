// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func check(def game.Definition) error { return game.Check(&game.CheckInput{Definition: def}) }

func TestCheckAcceptsTheLadysDefinition(t *testing.T) {
	require.NoError(t, check(ladys()))
	require.NoError(t, check(settleDef()))
}

func TestCheckRefusesAWordOutsideTheListByName(t *testing.T) {
	def := ladys()
	def.Steps = append(def.Steps, game.Step{Word: "loop"})
	err := check(def)
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), "loop")
	for _, w := range []string{"setup", "open", "turns", "round", "repeat", "settle", "group"} {
		require.Contains(t, err.Error(), w)
	}
	require.Len(t, game.StepWords(), 7)
}

func TestCheckRefusesAWordNestedInsideAStep(t *testing.T) {
	def := ladys()
	def.Steps = []game.Step{{Word: game.StepRepeat, Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}}, Steps: []game.Step{{Word: "loop"}}}}
	require.ErrorIs(t, check(def), game.ErrUnknownWord)
}

func TestCheckRefusesATestKindOutsideTheList(t *testing.T) {
	def := ladys()
	def.Moves[0].When = []game.Test{{Kind: "greater", Count: "cup", N: 1}}
	err := check(def)
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), "greater")
	for _, k := range game.TestKinds() {
		require.Contains(t, err.Error(), string(k))
	}

	def = ladys()
	def.Steps[1].Done = []game.Test{{Kind: "greater"}}
	require.ErrorIs(t, check(def), game.ErrUnknownWord)
}

func TestCheckRefusesAWinnerOrTieRuleOutsideTheList(t *testing.T) {
	def := ladys()
	def.Winner = "median"
	err := check(def)
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), "median")

	def = ladys()
	def.Tie = "coin-flip"
	require.ErrorIs(t, check(def), game.ErrUnknownWord)
}

func TestCheckRefusesANameUsedTwiceOrANoScore(t *testing.T) {
	cases := map[string]func(*game.Definition){
		"move twice":      func(d *game.Definition) { d.Moves = append(d.Moves, d.Moves[0]) },
		"score twice":     func(d *game.Definition) { d.Scores = append(d.Scores, d.Scores[0]) },
		"uses":            func(d *game.Definition) { d.Moves[3].Uses = "nope" },
		"sets":            func(d *game.Definition) { d.Moves[2].Sets = "nope" },
		"into":            func(d *game.Definition) { d.Steps[0].Into = "nope" },
		"from":            func(d *game.Definition) { d.Steps[2].From = "nope" },
		"into per player": func(d *game.Definition) { d.Steps[0].Into = "palm-uses" },
		"from per player": func(d *game.Definition) { d.Steps[2].From = "palm-uses" },
		"reaches":         func(d *game.Definition) { d.Moves[0].When = []game.Test{{Kind: game.TestReaches, Count: "nope", N: 1}} },
		"until per player": func(d *game.Definition) {
			d.Steps[1].Until = []game.Test{{Kind: game.TestReaches, Count: "palm-uses", N: 1}}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			def := ladys()
			mutate(&def)
			require.ErrorIs(t, check(def), game.ErrBadDefinition)
		})
	}
}

func TestCheckRefusesAPerPlayerPotByName(t *testing.T) {
	def := ladys()
	def.Scores[0].PerPlayer = true // the pot, as the review's probe wrote it
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"pot"`)
	require.Contains(t, err.Error(), "shared")
	_, err = game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.ErrorIs(t, err, game.ErrBadDefinition, "the game never starts, so Settle cannot lose a pot")
}

func TestCheckRefusesASettleWithNoFromOrNoRules(t *testing.T) {
	// positive first: a game with no settle step leaves both rules empty.
	quiet := game.Definition{
		Steps: []game.Step{{Word: game.StepTurns, Moves: []string{"wave"}, Done: []game.Test{{Kind: game.TestEmpty, Count: "x"}}}},
		Moves: []game.Move{{Name: "wave", OnTurn: true}},
	}
	require.NoError(t, check(quiet))

	cases := map[string]struct {
		mutate func(*game.Definition)
		names  string
		lists  []string
	}{
		"no winner": {func(d *game.Definition) { d.Winner = "" }, "winner", []string{"lowest", "highest"}},
		"no tie":    {func(d *game.Definition) { d.Tie = "" }, "tie", []string{"split"}},
		"no from":   {func(d *game.Definition) { d.Steps[2].From = "" }, "from", nil},
		"nested settle": {func(d *game.Definition) {
			d.Steps = []game.Step{{Word: game.StepRepeat, Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
				Steps: []game.Step{{Word: game.StepSettle, From: "pot"}}}}
			d.Moves, d.Winner = nil, ""
		}, "winner", []string{"lowest", "highest"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			def := ladys()
			tc.mutate(&def)
			err := check(def)
			require.ErrorIs(t, err, game.ErrBadDefinition)
			require.Contains(t, err.Error(), tc.names)
			for _, w := range tc.lists {
				require.Contains(t, err.Error(), w)
			}
		})
	}
}

func TestCheckRefusesAnOpenWithNoCost(t *testing.T) {
	def := ladys()
	def.Steps[0].Cost = ""
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), "cost")
	require.NoError(t, check(ladys()), "positive first")
}

func TestCheckRefusesAStepFieldOnTheWrongWord(t *testing.T) {
	cases := map[string]struct {
		mutate func(*game.Definition)
		names  []string
	}{
		"cost on turns":   {func(d *game.Definition) { d.Steps[1].Cost = "x" }, []string{"cost", "turns"}},
		"moves on settle": {func(d *game.Definition) { d.Steps[2].Moves = []string{"roll"} }, []string{"moves", "settle"}},
		"do on open":      {func(d *game.Definition) { d.Steps[0].Do = []string{"x"} }, []string{"do", "open"}},
		"from on open":    {func(d *game.Definition) { d.Steps[0].From = "pot" }, []string{"from", "open"}},
		"into on settle":  {func(d *game.Definition) { d.Steps[2].Into = "pot" }, []string{"into", "settle"}},
		"done on settle":  {func(d *game.Definition) { d.Steps[2].Done = []game.Test{{Kind: game.TestEmpty, Count: "x"}} }, []string{"done", "settle"}},
		"until on open":   {func(d *game.Definition) { d.Steps[0].Until = []game.Test{{Kind: game.TestPlayersLeft, N: 1}} }, []string{"until", "open"}},
		"steps on turns":  {func(d *game.Definition) { d.Steps[1].Steps = []game.Step{{Word: game.StepSettle, From: "pot"}} }, []string{"steps", "turns"}},
		"done on round": {func(d *game.Definition) {
			d.Steps[1] = game.Step{Word: game.StepRound, Moves: []string{"roll"}, Done: []game.Test{{Kind: game.TestEmpty, Count: "x"}}}
		}, []string{"done", "round"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			def := ladys()
			tc.mutate(&def)
			err := check(def)
			require.ErrorIs(t, err, game.ErrBadDefinition)
			for _, n := range tc.names {
				require.Contains(t, err.Error(), n)
			}
		})
	}
}

func TestCheckRefusesAStepThatLacksWhatItNeeds(t *testing.T) {
	until := []game.Test{{Kind: game.TestPlayersLeft, N: 1}}
	cases := map[string]game.Definition{
		"no steps":         {},
		"setup without do": {Steps: []game.Step{{Word: game.StepSetup}}},
		"turns no done":    {Steps: []game.Step{{Word: game.StepTurns}}},
		"repeat no steps":  {Steps: []game.Step{{Word: game.StepRepeat, Until: until}}},
		"repeat no until":  {Steps: []game.Step{{Word: game.StepRepeat, Steps: []game.Step{{Word: game.StepSetup, Do: []string{"x"}}}}}},
	}
	for name, def := range cases {
		t.Run(name, func(t *testing.T) {
			require.ErrorIs(t, check(def), game.ErrBadDefinition)
		})
	}
}

func TestCheckRefusesAMoveNoStepOffers(t *testing.T) {
	def := ladys()
	def.Moves = append(def.Moves, game.Move{Name: "cheat"})
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"cheat"`)
	require.Contains(t, err.Error(), "no step")

	def = ladys()
	def.Steps[1].Moves = append(def.Steps[1].Moves, "ghost")
	err = check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"ghost"`)
}

func TestCheckRefusesAStepWhoseGoesCanNeverEnd(t *testing.T) {
	chat := game.Move{Name: "chat"}
	bet := game.Move{Name: "bet", OnTurn: true}
	cases := map[string]struct {
		step  game.Step
		moves []game.Move
		word  string
	}{
		"round with no moves":            {game.Step{Word: game.StepRound}, nil, "round"},
		"round with a chat only":         {game.Step{Word: game.StepRound, Moves: []string{"chat"}}, []game.Move{chat}, "round"},
		"turns with no moves":            {game.Step{Word: game.StepTurns, Done: []game.Test{{Kind: game.TestEmpty, Count: "x"}}}, nil, "turns"},
		"turns with a chat only":         {game.Step{Word: game.StepTurns, Moves: []string{"chat"}, Done: []game.Test{{Kind: game.TestEmpty, Count: "x"}}}, []game.Move{chat}, "turns"},
		"turns inside a repeat likewise": {game.Step{Word: game.StepRepeat, Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}}, Steps: []game.Step{{Word: game.StepRound, Moves: []string{"chat"}}}}, []game.Move{chat}, "round"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := check(game.Definition{Steps: []game.Step{tc.step}, Moves: tc.moves})
			require.ErrorIs(t, err, game.ErrBadDefinition)
			require.Contains(t, err.Error(), tc.word)
			require.Contains(t, err.Error(), "OnTurn")
		})
	}
	// positive first: the same round with an OnTurn move beside the chat is fine.
	require.NoError(t, check(game.Definition{
		Steps: []game.Step{{Word: game.StepRound, Moves: []string{"chat", "bet"}}},
		Moves: []game.Move{chat, bet},
	}))
}

func TestCheckLimitsARepeatsUntilToTestsThatNeedNoCounts(t *testing.T) {
	repeat := func(until game.Test) game.Definition {
		return game.Definition{
			Steps:  []game.Step{{Word: game.StepRepeat, Until: []game.Test{until}, Steps: []game.Step{{Word: game.StepRound, Moves: []string{"drink"}}}}},
			Moves:  []game.Move{{Name: "drink", OnTurn: true}},
			Scores: []game.Score{{Name: "pot"}},
		}
	}
	// positive first: the two that need no counts.
	require.NoError(t, check(repeat(game.Test{Kind: game.TestPlayersLeft, N: 1})))
	require.NoError(t, check(repeat(game.Test{Kind: game.TestReaches, Count: "pot", N: 10})))

	for _, kind := range []game.TestKind{game.TestHolds, game.TestEmpty, game.TestNotEmpty} {
		t.Run(string(kind), func(t *testing.T) {
			err := check(repeat(game.Test{Kind: kind, Count: "x", N: 1}))
			require.ErrorIs(t, err, game.ErrBadDefinition)
			require.Contains(t, err.Error(), string(kind))
			require.Contains(t, err.Error(), "repeat")
			require.Contains(t, err.Error(), "players-left")
			require.Contains(t, err.Error(), "reaches")
		})
	}
}
