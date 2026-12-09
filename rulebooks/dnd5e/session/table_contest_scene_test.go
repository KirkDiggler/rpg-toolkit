// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE CONTEST SCENE (rpg-project#1647, S19e). The table must not learn the
// contest, so every name and number here is a PLACEHOLDER OF OURS, written the
// way an author would write the game: the pot is called "kitty", the first bar
// is 12 and rises by 1 each round, the move is "drink" and asks a constitution
// save, and the status a failed save asks for is "drunk", a site status that a
// line of the site (the-gifts: drink-me) also gives. None is the operator's.
const (
	contestMove   = "drink"  // (placeholder)
	contestStatus = "drunk"  // (placeholder) declared by the site
	contestBarAt  = 12       // (placeholder)
	contestPot    = "kitty"  // (placeholder)
	contestBar    = "dc"     // (placeholder)
	contestDrinks = "drinks" // (placeholder)
)

// contestRules is the contest as an author writes it. Every call is a fresh copy.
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
				{Name: contestMove, OnTurn: true, Ask: "save:constitution", Sets: contestDrinks, OutBelow: contestBar},
			},
			Scores: []game.Score{
				{Name: contestPot},
				{Name: contestBar, PerHand: true, Start: contestBarAt},
				{Name: contestDrinks, PerPlayer: true, PerHand: true},
			},
			Winner: game.WinHighest,
			Tie:    game.TieSplit,
		},
		FailStatus: map[string]string{contestMove: contestStatus},
	}
}

// drunkStatus is the site's declared status and the line that gives it, spliced
// into the table site: the table gives the status the site declares, never one
// of its own.
var drunkStatus = []string{
	"games:\n  ladys-favor:", `statuses:
  drunk:
    name: Drunk
    changes:
      - disadvantage: attacks
    maintenance: [ { ends_on: rest } ]
    again: ignored
games:
  ladys-favor:`,
	"      - id: hand-key\n", `      - id: drink-me
        say: Pour me a drink.
        success:
          - say: There you go.
            apply_status: { status: drunk, to: speaker }
      - id: hand-key
`,
}

// newContestScene is the table site with the contest played at its first table:
// alice and bob sit, alice holds the button, the guards' purses are empty
// (placeholder) so neither is dealt in, and alice deals. The next move is alice's.
func newContestScene(t *testing.T) *tableScene {
	t.Helper()
	s, err := launchTableScene(t, 100, drunkStatus...)
	require.NoError(t, err)
	s.useTheContest()
	s.script()
	for _, member := range []string{"alice", "bob"} {
		_, err := s.rawMove(member, session.TableMoveSit)
		require.NoError(t, err)
	}
	s.sess.byID["sess"].Tables[0].Button = "alice"
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the contest is dealt, and the first go is alice's")

	return s
}

// useTheContest swaps the first table's game for the contest, and empties each
// guard's purse (placeholder: they are not dealt in).
func (s *tableScene) useTheContest() {
	s.t.Helper()
	stored := s.sess.byID["sess"]
	settings := stored.Tables[0].Settings
	settings.Game = tableplay.Game{ID: "drinking-contest", Name: "The drinking contest (placeholder)", Authored: contestRules()}
	settings.Cheats = nil
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.Money{}
	}
	made, err := tableplay.NewSitting(context.Background(), &tableplay.NewSittingInput{Settings: settings})
	require.NoError(s.t, err)
	stored.Tables[0] = made.Data
	for i := range stored.NPCs {
		stored.NPCs[i].Wallet = currency.Money{}
	}
}
