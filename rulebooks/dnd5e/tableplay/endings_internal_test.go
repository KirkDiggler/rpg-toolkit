// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

func effectRules(e game.Effect) handplay.Rules {
	e.Request = game.Request{Kind: KindGiveStatus}
	return handplay.Rules{Play: game.Definition{On: []game.Effect{e}}}
}

func TestCheckEffectsCarriesOutExactlyTwoShapes(t *testing.T) {
	require.NoError(t, checkEffects(effectRules(game.Effect{Moment: game.AskFailed, To: game.ThePlayer, Move: "drink"}), "g"))
	require.NoError(t, checkEffects(effectRules(game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn}), "g"), "positive first")
	require.NoError(t, checkEffects(effectRules(game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn,
		When: []game.Test{{Kind: game.TestBelow, Count: "dishes", N: 2}}}), "g"))

	for name, e := range map[string]game.Effect{
		"steps_ended to the_player":     {Moment: game.StepsEnded, To: game.ThePlayer},
		"another moment to everyone_in": {Moment: game.HandEnded, To: game.EveryoneIn},
		"ask_failed to everyone_in":     {Moment: game.AskFailed, To: game.EveryoneIn, Move: "drink"},
		"group_resolved to the_player":  {Moment: game.GroupResolved, To: game.ThePlayer},
	} {
		err := checkEffects(effectRules(e), "g")
		require.ErrorIs(t, err, ErrBadSettings, name)
		require.Contains(t, err.Error(), "moment: steps_ended", name)
		require.Contains(t, err.Error(), "moment: ask_failed", name)
	}

	err := checkEffects(effectRules(game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn, Move: "drink"}), "g")
	require.ErrorIs(t, err, ErrBadSettings)
	require.Contains(t, err.Error(), `names the move "drink"`)
	require.Contains(t, err.Error(), "write no `move`")
}

func TestCheckEffectsRefusesAWhenOnAnAskFailedEffect(t *testing.T) {
	when := []game.Test{{Kind: game.TestReaches, Count: "dishes", N: 99}}
	err := checkEffects(effectRules(game.Effect{Moment: game.AskFailed, To: game.ThePlayer, Move: "drink", When: when}), "g")
	require.ErrorIs(t, err, ErrBadSettings)
	require.Contains(t, err.Error(), "on[0]")
	require.Contains(t, err.Error(), "ask_failed")
	require.Contains(t, err.Error(), "takes no `when`")
}

// No real game reaches this: a step that ends on the pot's score is refused
// (checkPotEnds), and an award or a fine is the only thing that changes the pot
// mid-hand. So the test builds the handplay table directly, which does not run
// that check, and seeds a pending ending by putting coins in the pot.
func TestAVerbThatEndsTheStepsWithoutCarryingTheEndingOutFailsByName(t *testing.T) {
	rules := handplay.Rules{Play: game.Definition{
		Steps: []game.Step{
			{Word: game.StepOpen, Cost: "stake", Into: "pot"},
			{Word: game.StepRound, Moves: []string{"go"}, Until: []game.Test{{Kind: game.TestReaches, Count: "pot", N: 5}}},
		},
		Moves:  []game.Move{{Name: "go", OnTurn: true, Ask: &game.Request{Kind: KindSkillCheck, Body: []byte(`{"skill":"x"}`)}}},
		Scores: []game.Score{{Name: "pot"}},
		On: []game.Effect{{Moment: game.StepsEnded, To: game.EveryoneIn,
			Request: game.Request{Kind: KindGiveStatus, Body: []byte(`{"id":"fed"}`)}}},
	}}
	tb, err := handplay.New(&handplay.NewInput{Rules: rules})
	require.NoError(t, err)
	_, err = tb.Deal(&handplay.DealInput{Players: []core.EntityID{"ana", "bo"}})
	require.NoError(t, err)
	for _, p := range []core.EntityID{"ana", "bo"} {
		_, err = tb.Paid(&handplay.PaidInput{Player: p, Amount: 1})
		require.NoError(t, err)
	}
	w := &work{table: tb}
	require.NoError(t, w.refuseEndings("Fine"), "positive first: nothing is held")

	_, err = tb.AddToPot(&handplay.AddToPotInput{Amount: 5})
	require.NoError(t, err)
	err = w.refuseEndings("Fine")
	require.Error(t, err)
	require.Contains(t, err.Error(), "Fine ended the hand's steps")
	require.Contains(t, err.Error(), "2 ending(s)")
}
