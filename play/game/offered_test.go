// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

var empty = map[string]int{"cup": 0}

func apply(g *game.Game, player core.EntityID, move string) (*game.ApplyOutput, error) {
	return g.Apply(&game.ApplyInput{Player: player, Active: ana, Move: move, Counts: empty})
}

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

// turnsOf is a turns step offering moves, and a "pass" that is OnTurn so the
// step's goes can end; offered leaves "pass" out of what it returns.
func turnsOf(moves ...game.Move) game.Definition {
	moves = append(moves, game.Move{Name: "pass", OnTurn: true})
	names := make([]string, len(moves))
	for i, m := range moves {
		names[i] = m.Name
	}
	return game.Definition{
		Steps:  []game.Step{{Word: game.StepTurns, Moves: names, Done: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 1}}}},
		Moves:  moves,
		Scores: []game.Score{{Name: "luck", PerPlayer: true, Start: 3}},
	}
}

func TestEveryTestKindReadsWhatItNames(t *testing.T) {
	g := newGame(t, turnsOf(
		game.Move{Name: "holds", When: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 2}}},
		game.Move{Name: "notempty", When: []game.Test{{Kind: game.TestNotEmpty, Count: "kept"}}},
		game.Move{Name: "left", When: []game.Test{{Kind: game.TestPlayersLeft, N: 2}}},
		game.Move{Name: "reaches", When: []game.Test{{Kind: game.TestReaches, Count: "luck", N: 4}}},
	), ana, bo)
	hold := func(kept int) []string { return offered(t, g, ana, map[string]int{"kept": kept}) }

	require.ElementsMatch(t, []string{"notempty", "left"}, hold(1))
	require.ElementsMatch(t, []string{"holds", "notempty", "left"}, hold(2))
	require.ElementsMatch(t, []string{"notempty", "left"}, hold(3), "holds is exactly N, three is not two")
	require.ElementsMatch(t, []string{"left"}, hold(0))

	_, err := g.Add(&game.AddInput{Score: "luck", Player: ana, Amount: 1})
	require.NoError(t, err)
	require.Contains(t, hold(0), "reaches")
	require.NotContains(t, offered(t, g, bo, map[string]int{"kept": 0}), "reaches", "luck is each player's own")

	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.NotContains(t, hold(0), "left", "one player is left, not two")
}

func TestPlayersLeftIsExactlyN(t *testing.T) {
	def := turnsOf(game.Move{Name: "last", When: []game.Test{{Kind: game.TestPlayersLeft, N: 1}}})
	two := newGame(t, def, ana, bo)
	require.Empty(t, offered(t, two, ana, nil), "two are in, not one")
	_, err := two.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.Equal(t, []string{"last"}, offered(t, two, ana, nil), "positive: one is left")

	three := newGame(t, def, ana, bo, cy)
	require.Empty(t, offered(t, three, ana, nil))
}

func TestAnOnTurnMoveIsOfferedOnlyToTheActivePlayer(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	require.ElementsMatch(t, []string{"roll", "keep", "watch", "palm"}, offered(t, g, ana, empty))
	other := offered(t, g, bo, empty)
	require.NotContains(t, other, "roll")
	require.NotContains(t, other, "keep")
	require.ElementsMatch(t, []string{"watch", "palm"}, other)
}

func TestOfferedRefusesAPlayerNotInTheGame(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.Offered(&game.OfferedInput{Player: cy, Active: ana, Counts: empty})
	require.ErrorIs(t, err, game.ErrNotInGame)

	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	_, err = g.Offered(&game.OfferedInput{Player: bo, Active: ana, Counts: empty})
	require.ErrorIs(t, err, game.ErrNotInGame)
}

func TestAMoveMadeOncePerHandIsOfferedOnce(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	require.Contains(t, offered(t, g, ana, empty), "watch")
	_, err := apply(g, ana, "watch")
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 9})
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 0}})
	require.NoError(t, err)
	require.NotContains(t, offered(t, g, ana, empty), "watch")
	require.Contains(t, offered(t, g, bo, empty), "watch", "the other player has not made it")
}

func TestAHoldsTestBeyondNDoesNotHold(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "keep")
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 6}})
	require.NoError(t, err)
	require.Equal(t, game.WaitMoves, next(t, g).Kind)
	require.Contains(t, next(t, g).Players, ana, "six kept is not five: the go is not over")

	_, err = apply(g, ana, "keep")
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 5}})
	require.NoError(t, err)
	require.NotContains(t, next(t, g).Players, ana, "five kept ends the go")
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
	require.Empty(t, offered(t, g, bo, empty), "the game now waits on ana's counts")
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 0}})
	require.NoError(t, err)
	require.Contains(t, offered(t, g, bo, empty), "watch")
}

func TestOfferedIsEmptyWhileWaitingOnAPayment(t *testing.T) {
	g := newUnpaid(t, ladys(), ana, bo)
	require.Equal(t, game.WaitPay, next(t, g).Kind)
	require.Empty(t, offered(t, g, ana, empty))
	_, err := apply(g, ana, "roll")
	require.ErrorIs(t, err, game.ErrNotNow)
	require.Contains(t, err.Error(), "pay")

	payAll(t, g) // positive control: paid, the move is offered
	require.Contains(t, offered(t, g, ana, empty), "roll")
}

// TestOfferedAndApplyAgree: whatever Offered lists, Apply does not refuse as
// not offered, not now or waiting, in every state the verbs can reach.
func TestOfferedAndApplyAgree(t *testing.T) {
	states := map[string]func(*game.Game){
		"fresh": func(*game.Game) {},
		"palm spent": func(g *game.Game) {
			for range 3 {
				_, err := apply(g, ana, "palm")
				require.NoError(t, err)
				_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 0}})
				require.NoError(t, err)
			}
		},
		"ask open":   func(g *game.Game) { _, err := apply(g, ana, "watch"); require.NoError(t, err) },
		"counts due": func(g *game.Game) { _, err := apply(g, ana, "palm"); require.NoError(t, err) },
		"asker folded": func(g *game.Game) {
			_, err := apply(g, ana, "watch")
			require.NoError(t, err)
			_, err = g.Fold(&game.FoldInput{Player: ana})
			require.NoError(t, err)
		},
		"go over": func(g *game.Game) {
			_, err := apply(g, ana, "keep")
			require.NoError(t, err)
			_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 5}})
			require.NoError(t, err)
		},
		"unpaid": func(*game.Game) {},
	}
	for name, setup := range states {
		for _, cup := range []int{0, 5} {
			t.Run(name, func(t *testing.T) {
				for _, p := range []core.EntityID{ana, bo} {
					build := func() *game.Game {
						g := newGame(t, ladys(), ana, bo)
						setup(g)
						return g
					}
					if name == "unpaid" {
						build = func() *game.Game { return newUnpaid(t, ladys(), ana, bo) }
					}
					counts := map[string]int{"cup": cup}
					list, err := build().Offered(&game.OfferedInput{Player: p, Active: ana, Counts: counts})
					if err != nil {
						require.ErrorIs(t, err, game.ErrNotInGame)
						continue
					}
					for _, move := range list {
						_, err := build().Apply(&game.ApplyInput{Player: p, Active: ana, Move: move, Counts: counts})
						require.NotErrorIs(t, err, game.ErrNotOffered, "%s offered %s", p, move)
						require.NotErrorIs(t, err, game.ErrNotNow, "%s offered %s", p, move)
						require.NotErrorIs(t, err, game.ErrWaiting, "%s offered %s", p, move)
					}
				}
			})
		}
	}
}
