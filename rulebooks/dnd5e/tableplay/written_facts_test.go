// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// THE CUP CODE READS THE WRITTEN GAME, NOT WHAT IS STORED BESIDE IT
// (rpg-project#1682). A written game of pieces is saved with the dice, faces and
// cheats read off it; the table must play by the game as written. The same seeded
// hands are played on the written game and on a copy whose stored dice, faces,
// winning end and cheats are all wrong: every draw, step, hand result, view and
// wallet must be equal.
func TestAWrittenGameIsPlayedByWhatIsWrittenNotWhatIsStoredBesideIt(t *testing.T) {
	right := harnessSettings()
	right.Game, right.Cheats = writtenLadysFavorAsHarness(t), nil

	wrong := harnessSettings()
	wrong.Game, wrong.Cheats = writtenLadysFavorAsHarness(t), nil
	wrong.Game.Rules = tablegame.Rules{Dice: 9, Sides: 3, KeepAtLeast: 2, FaceScores: []int{7, 7, 7}, Low: false}
	wrong.Game.Cheats = nil

	for _, seed := range []int{1, 2} {
		was := runSeedOn(t, seed, 2, right)
		require.NotEmpty(t, was.Hands, "positive first: seed %d settles a hand", seed)
		now := runSeedOn(t, seed, 2, wrong)
		require.Equal(t, withoutGame(t, was.Views), withoutGame(t, now.Views), "seed %d: every viewer's view, the saved game aside", seed)
		was.Views, now.Views = nil, nil
		require.Equal(t, was, now, "seed %d: every draw, step, result, door and wallet", seed)
	}
}
