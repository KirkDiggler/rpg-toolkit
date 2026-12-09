// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// seatDef is ladys plus a per-player score that no hand resets, the shape of a
// mark a member makes for the next hand. Its start of 2 is a placeholder.
func seatDef() game.Definition {
	def := ladys()
	def.Scores = append(def.Scores, game.Score{Name: "mark", PerPlayer: true, Start: 2}) // (placeholder)
	return def
}

// betweenHands is a game whose first hand has been called off.
func betweenHands(t *testing.T, players ...core.EntityID) *game.Game {
	t.Helper()
	g := newGame(t, seatDef(), players...)
	_, err := g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, next(t, g).Kind)
	return g
}

func seat(g *game.Game, p core.EntityID) (*game.SeatOutput, error) {
	return g.Seat(&game.SeatInput{Player: p})
}

func TestSeatGivesEveryPerPlayerScoreItsStart(t *testing.T) {
	g := betweenHands(t, ana, bo)
	_, err := g.Add(&game.AddInput{Score: "mark", Player: cy, Amount: 1})
	require.ErrorIs(t, err, game.ErrNotInGame, "positive first: cy is a stranger before she is seated")

	out, err := seat(g, cy)
	require.NoError(t, err)
	require.Equal(t, []game.Milestone{{Kind: game.PlayerSeated, Player: cy}}, out.Milestones)
	require.Equal(t, game.WaitHand, out.Next.Kind)
	require.Equal(t, 2, score(t, g, "mark", cy))
	require.Equal(t, 3, score(t, g, "palm-uses", cy))
	require.Equal(t, 0, score(t, g, "watch", cy))
	require.Equal(t, []core.EntityID{ana, bo, cy}, g.ToData().Seated)
	require.Equal(t, []core.EntityID{ana, bo}, g.ToData().Players, "seating is not dealing in")

	_, err = g.Add(&game.AddInput{Score: "mark", Player: cy, Amount: 5})
	require.NoError(t, err, "a seated player's score can be changed")
	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	require.Equal(t, 7, score(t, g, "mark", cy), "a score that is not per hand is kept into her first hand")
	require.Equal(t, 3, score(t, g, "palm-uses", cy), "a per-hand score starts again")
}

func TestSeatMidHandIsRefusedNotNow(t *testing.T) {
	_, err := seat(betweenHands(t, ana, bo), cy)
	require.NoError(t, err, "positive first: seating between hands works")

	g := newGame(t, seatDef(), ana, bo) // a hand is open
	before := g.ToData()
	_, err = seat(g, cy)
	require.ErrorIs(t, err, game.ErrNotNow)
	require.Contains(t, err.Error(), "Seat needs the game waiting on hand")
	require.Contains(t, err.Error(), "moves")
	require.Equal(t, before, g.ToData(), "a refused seat changes nothing")
}

func TestSeatTwiceIsRefused(t *testing.T) {
	g := betweenHands(t, ana, bo)
	_, err := seat(g, cy)
	require.NoError(t, err, "positive first")

	before := g.ToData()
	_, err = seat(g, cy)
	require.ErrorIs(t, err, game.ErrBadPlayer)
	require.Contains(t, err.Error(), "already seated")
	_, err = seat(g, ana) // seated by New
	require.ErrorIs(t, err, game.ErrBadPlayer)
	require.Contains(t, err.Error(), "already seated")
	_, err = seat(g, "")
	require.ErrorIs(t, err, game.ErrBadPlayer)
	require.Contains(t, err.Error(), "zero")
	_, err = g.Seat(nil)
	require.ErrorIs(t, err, game.ErrNilInput)
	require.Equal(t, before, g.ToData())
}

func TestSeatedPlayersAreACopyInTheSavedData(t *testing.T) {
	g := betweenHands(t, ana, bo)
	_, err := seat(g, cy)
	require.NoError(t, err)
	d := g.ToData()
	d.Seated[2] = "zed"
	d.PerPlayer["mark"][cy] = 99
	require.Equal(t, []core.EntityID{ana, bo, cy}, g.ToData().Seated)
	require.Equal(t, 2, score(t, g, "mark", cy))
}
