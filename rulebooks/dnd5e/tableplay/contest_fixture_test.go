// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE CONTEST FIXTURE. The table must not learn the contest, so every name and
// number here is a PLACEHOLDER OF OURS, written the way an author would write
// the game: the pot is called "kitty" so nothing reads a name the table knows,
// the first bar is 12, each round raises it by 1, the move is "drink", and the
// status a failed save asks for is "tipsy". None of it is the operator's.
const (
	contestPot    = "kitty"  // (placeholder) the shared score the stakes land in
	contestBar    = "dc"     // (placeholder) the shared score a drink's save is judged against
	contestDrinks = "drinks" // (placeholder) a seat's last save, per hand
	contestMove   = "drink"  // (placeholder)
	contestAsk    = "save:constitution"
	contestStatus = "tipsy" // (placeholder) a status the site would declare
	contestBarAt  = 12      // (placeholder) the bar of the first round
)

// contestRules is the contest as an author writes it: a stake into the pot,
// rounds of one move that asks a constitution save against the bar, the bar
// rising each round, a failed save putting the seat out, the last one in taking
// the pot. Every call returns a fresh copy.
func contestRules() *tableplay.GameRules {
	return &tableplay.GameRules{
		Play: game.Definition{
			ID:   "drinking-contest",
			Name: "The drinking contest (placeholder)",
			Steps: []game.Step{
				{Word: game.StepOpen, Cost: "stake", Into: contestPot},
				{
					Word:  game.StepRepeat,
					Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
					Raise: []game.Raise{{Score: contestBar, Amount: 1}},
					Steps: []game.Step{{Word: game.StepRound, Moves: []string{contestMove}}},
				},
				{Word: game.StepSettle, From: contestPot},
			},
			Moves: []game.Move{
				{Name: contestMove, OnTurn: true, Ask: contestAsk, Sets: contestDrinks, OutBelow: contestBar},
			},
			Scores: []game.Score{
				{Name: contestPot},
				{Name: contestBar, PerHand: true, Start: contestBarAt},
				{Name: contestDrinks, PerPlayer: true, PerHand: true},
			},
			Winner: game.WinHighest,
			Tie:    game.TieSplit,
		},
	}
}

// contestSettings is a table that plays the contest: a stake of 20 copper
// (placeholder) and two guards with 300 copper purses (placeholder).
func contestSettings() tableplay.Settings {
	return tableplay.Settings{
		ID:   "contest-table",
		Name: "The contest table (placeholder)",
		Game: tableplay.Game{
			ID:       "drinking-contest",
			Name:     "The drinking contest (placeholder)",
			Authored: contestRules(),
		},
		Stake: currency.FromSilver(2),
		Seats: []tableplay.GuardSeat{
			{Member: "guard-a", Purse: currency.FromGold(3)},
			{Member: "guard-b", Purse: currency.FromGold(3)},
		},
	}
}

// contestAlice is a contest table with alice seated and the button hers, so the
// first go in a hand is a player's (the guards' goes are a later step's).
func contestAlice(t *testing.T) tableplay.SittingData {
	t.Helper()
	data := newTable(t, contestSettings(), "alice")
	data.Button = "alice"
	return data
}
