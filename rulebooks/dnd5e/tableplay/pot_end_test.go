// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE HAND ENDS WHEN THE POT REACHES N is a game an author could not yet write: the
// table's own pot verbs change the pot, and game.Add ends the game's hand inside
// them while the table keeps its board and clock, a state a load refuses. Until
// the table ends the hand properly there, a game whose step can end on the pot's
// score is refused when it is built, by name: an offer the table cannot honour.
func TestAGameThatCanEndOnThePotReachingANumberIsRefusedAtBuildByName(t *testing.T) {
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: contestSettings(), Host: anyHost})
	require.NoError(t, err, "positive first: the contest, whose rounds end on who is left, is accepted")

	potReaches := game.Test{Kind: game.TestReaches, Count: contestPot, N: 100}
	for name, mut := range map[string]func(*tableplay.GameRules){
		"a step's until": func(r *tableplay.GameRules) {
			r.Play.Steps[1].Until = append(r.Play.Steps[1].Until, potReaches)
		},
		"an inner step's until": func(r *tableplay.GameRules) {
			r.Play.Steps[1].Steps[0].Until = []game.Test{potReaches}
		},
		"a turns step's done": func(r *tableplay.GameRules) {
			r.Play.Steps[1].Steps[0].Word = game.StepTurns
			r.Play.Steps[1].Steps[0].Done = []game.Test{potReaches}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := contestSettings()
			mut(s.Game.Authored)
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s, Host: anyHost})
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			assert.Contains(t, err.Error(), `"`+contestPot+`"`, "the pot's score is named")
			assert.Contains(t, err.Error(), "pot", "and why")
		})
	}

	// another shared score no table verb changes may end a step, and a move's `when`
	// may read the pot (it only changes what is offered).
	other := contestSettings()
	other.Game.Authored.Play.Steps[1].Until = append(other.Game.Authored.Play.Steps[1].Until, game.Test{Kind: game.TestReaches, Count: contestBar, N: 30})
	other.Game.Authored.Play.Moves[0].When = []game.Test{potReaches}
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: other, Host: anyHost})
	require.NoError(t, err, "a score the pot verbs cannot change, and a move that reads the pot, are fine")
}
