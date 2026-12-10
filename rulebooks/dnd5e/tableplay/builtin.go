// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// BuiltinContest is the word of the built-in drinking contest. THE WORD IS A
// PLACEHOLDER OF OURS (rpg-project#1658), not the author's spelling: it stands
// in until an author can write a game, and is removed then.
const BuiltinContest = "drinking-contest"

// The contest's own names. Placeholders of ours: the table reads none of them.
const (
	contestPot    = "kitty"
	contestBar    = "dc"
	contestDrinks = "drinks"
	contestMove   = "drink"
	contestBarAt  = 12 // the first round's bar
)

// BuiltinToast is the word of the second built-in game, liar's toast. A
// PLACEHOLDER OF OURS, as is everything in it.
const BuiltinToast = "liars-toast"

// toastMove is the toast's second move, beside the contest's drink (a placeholder of ours).
const toastMove = "bluff"

// BuiltinGame is a game the toolkit ships under a word, for a site that names
// it before an author can write one. A failed save gives the status named (a
// status the caller's site declares); an empty status gives none. Every call
// returns a fresh copy. An unknown word is ErrBadSettings, naming the word and
// the valid ones. THE WORDS AND THEIR GAMES ARE PLACEHOLDERS OF OURS.
func BuiltinGame(name, status string) (Game, error) {
	var rules *GameRules
	switch name {
	case BuiltinContest:
		rules = contestGame()
	case BuiltinToast:
		rules = toastGame()
	default:
		return Game{}, fmt.Errorf("%w: no built-in game %q (the built-in games are: %s)", ErrBadSettings, name, strings.Join(BuiltinGames(), ", "))
	}
	if status != "" {
		body, err := json.Marshal(struct {
			ID string `json:"id"`
		}{ID: status})
		if err != nil {
			return Game{}, fmt.Errorf("tableplay: %w", err)
		}
		// A failed save of any of its moves gives the status.
		for _, m := range rules.Play.Moves {
			rules.Play.On = append(rules.Play.On, game.Effect{
				Moment:  game.AskFailed,
				Move:    m.Name,
				To:      game.ThePlayer,
				Request: game.Request{Kind: KindGiveStatus, Body: body},
			})
		}
	}

	return Game{ID: rules.Play.ID, Name: rules.Play.Name, Authored: rules}, nil
}

// contestGame is the drinking contest's rules, a fresh copy, with no status.
func contestGame() *GameRules {
	return &GameRules{
		Play: game.Definition{
			ID:   BuiltinContest,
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
				{Name: contestMove, OnTurn: true, Ask: &game.Request{Kind: KindSavingThrow, Body: []byte(`{"ability":"constitution"}`)}, Sets: contestDrinks, OutBelow: contestBar},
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

// toastGame is liar's toast: the contest, but on his go a seat CHOOSES between a
// drink (a Constitution save) and a bluff (a Charisma save), the bluff once a
// hand. Built from the contest's own words; the bluff is the one new move.
func toastGame() *GameRules {
	rules := contestGame()
	rules.Play.ID = BuiltinToast
	rules.Play.Name = "Liar's toast (placeholder)"
	rules.Play.Steps[1].Steps[0].Moves = []string{contestMove, toastMove}
	rules.Play.Moves = append(rules.Play.Moves, game.Move{
		Name: toastMove, OnTurn: true, OncePerHand: true,
		Ask: &game.Request{Kind: KindSavingThrow, Body: []byte(`{"ability":"charisma"}`)}, Sets: contestDrinks, OutBelow: contestBar,
	})

	return rules
}

// BuiltinGames is the words BuiltinGame knows, in order.
func BuiltinGames() []string { return []string{BuiltinContest, BuiltinToast} }
