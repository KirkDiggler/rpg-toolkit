// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/require"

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
