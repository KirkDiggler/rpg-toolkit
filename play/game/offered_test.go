// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func TestOfferedListsAMoveWhoseWhenHolds(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	require.Contains(t, offered(t, g, ana, map[string]int{"cup": 0}), "roll")
}

func TestOfferedLeavesOutAMoveWhoseWhenFails(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	// positive first: the same game offers the move when the test holds.
	require.Contains(t, offered(t, g, ana, map[string]int{"cup": 0}), "roll")
	require.NotContains(t, offered(t, g, ana, map[string]int{"cup": 5}), "roll")
}

func TestOfferedRefusesACountNotHandedIn(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.Offered(&game.OfferedInput{Player: ana, Active: ana})
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "cup")
}

func TestEveryTestKindReadsWhatItNames(t *testing.T) {
	def := game.Definition{
		Moves: []game.Move{
			{Name: "holds", When: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 2}}},
			{Name: "notempty", When: []game.Test{{Kind: game.TestNotEmpty, Count: "kept"}}},
			{Name: "left", When: []game.Test{{Kind: game.TestPlayersLeft, N: 2}}},
			{Name: "reaches", When: []game.Test{{Kind: game.TestReaches, Count: "luck", N: 4}}},
		},
		Scores: []game.Score{{Name: "luck", PerPlayer: true, Start: 3}},
	}
	g := newGame(t, def, ana, bo)
	hold := func(kept int) []string { return offered(t, g, ana, map[string]int{"kept": kept}) }

	require.ElementsMatch(t, []string{"notempty", "left"}, hold(1))
	require.ElementsMatch(t, []string{"notempty", "left"}, hold(3), "holds is exactly N, three is not two")
	require.ElementsMatch(t, []string{"holds", "notempty", "left"}, hold(2))
	require.ElementsMatch(t, []string{"left"}, hold(0))

	_, err := g.Add(&game.AddInput{Score: "luck", Player: ana, Amount: 1})
	require.NoError(t, err)
	require.Contains(t, hold(0), "reaches")
	require.NotContains(t, offered(t, g, bo, map[string]int{"kept": 0}), "reaches", "luck is each player's own")

	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.NotContains(t, hold(0), "left", "one player is left, not two")
}

func TestAnOnTurnMoveIsOfferedOnlyToTheActivePlayer(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	counts := map[string]int{"cup": 0}
	require.ElementsMatch(t, []string{"roll", "watch", "palm"}, offered(t, g, ana, counts))
	other := offered(t, g, bo, counts)
	require.NotContains(t, other, "roll")
	require.Contains(t, other, "watch")
}

func TestOfferedRefusesAPlayerNotInTheGame(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.Offered(&game.OfferedInput{Player: cy, Active: ana, Counts: map[string]int{"cup": 0}})
	require.ErrorIs(t, err, game.ErrNotInGame)

	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	_, err = g.Offered(&game.OfferedInput{Player: bo, Active: ana, Counts: map[string]int{"cup": 0}})
	require.ErrorIs(t, err, game.ErrNotInGame)
}

func TestAMoveMadeOncePerHandIsOfferedOnce(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	counts := map[string]int{"cup": 0}
	require.Contains(t, offered(t, g, ana, counts), "watch")
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "watch", Counts: counts})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 9})
	require.NoError(t, err)
	require.NotContains(t, offered(t, g, ana, counts), "watch")
	require.Contains(t, offered(t, g, bo, counts), "watch", "the other player has not made it")
}

func TestPlayersLeftIsExactlyN(t *testing.T) {
	def := game.Definition{Moves: []game.Move{{Name: "last", When: []game.Test{{Kind: game.TestPlayersLeft, N: 1}}}}}
	g := newGame(t, def, ana, bo)
	require.Empty(t, offered(t, g, ana, nil), "two are in, not one")
	_, err := g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.Equal(t, []string{"last"}, offered(t, g, ana, nil), "positive: one is left")

	three := newGame(t, def, ana, bo, cy)
	require.Empty(t, offered(t, three, ana, nil))
}

func TestAHoldsTestBeyondNDoesNotHold(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	done := func(kept int) bool {
		d, err := g.Done(&game.DoneInput{Player: ana, Counts: map[string]int{"kept": kept}})
		require.NoError(t, err)
		return d
	}
	require.True(t, done(5))
	require.False(t, done(6))
}

func TestOfferedListsNothingWhileAnAskIsOpen(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	require.Contains(t, offered(t, g, bo, empty), "watch") // positive first
	_, err := apply(g, ana, "watch")
	require.NoError(t, err)
	require.Empty(t, offered(t, g, bo, empty))
	require.Empty(t, offered(t, g, ana, empty))
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 3})
	require.NoError(t, err)
	require.Contains(t, offered(t, g, bo, empty), "watch")
}

// TestOfferedAndApplyAgree: whatever Offered lists, Apply does not refuse as
// not offered or waiting, in every state the verbs can reach.
func TestOfferedAndApplyAgree(t *testing.T) {
	states := map[string]func(*game.Game){
		"fresh": func(*game.Game) {},
		"palm spent": func(g *game.Game) {
			for range 3 {
				_, err := apply(g, ana, "palm")
				require.NoError(t, err)
			}
		},
		"ask open": func(g *game.Game) { _, err := apply(g, ana, "watch"); require.NoError(t, err) },
		"watch made": func(g *game.Game) {
			_, err := apply(g, ana, "watch")
			require.NoError(t, err)
			_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 2})
			require.NoError(t, err)
		},
		"asker folded": func(g *game.Game) {
			_, err := apply(g, ana, "watch")
			require.NoError(t, err)
			_, err = g.Fold(&game.FoldInput{Player: ana})
			require.NoError(t, err)
		},
	}
	for name, setup := range states {
		for _, cup := range []int{0, 5} {
			t.Run(name, func(t *testing.T) {
				for _, p := range []core.EntityID{ana, bo} {
					g := newGame(t, ladys(), ana, bo)
					setup(g)
					counts := map[string]int{"cup": cup}
					list, err := g.Offered(&game.OfferedInput{Player: p, Active: ana, Counts: counts})
					if err != nil {
						require.ErrorIs(t, err, game.ErrNotInGame)
						continue
					}
					for _, move := range list {
						fresh := newGame(t, ladys(), ana, bo)
						setup(fresh)
						_, err := fresh.Apply(&game.ApplyInput{Player: p, Active: ana, Move: move, Counts: counts})
						require.NotErrorIs(t, err, game.ErrNotOffered, "%s offered %s", p, move)
						require.NotErrorIs(t, err, game.ErrWaiting, "%s offered %s", p, move)
					}
				}
			})
		}
	}
}
