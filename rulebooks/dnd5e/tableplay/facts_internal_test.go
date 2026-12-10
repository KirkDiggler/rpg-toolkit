// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// THE FACTS A GAME GIVES THE CUP CODE ARE ONE NUMBER SET, whichever form the game
// is in (rpg-project#1682): the dice settings and the written Lady's Favor read
// the same dice, faces, keep floor, winning end and cheats, so the table's cup code,
// which now reads them from the written game, reads what it read before.
func TestTheFactsOfTheWrittenLadysFavorAreTheFactsOfTheDiceSettings(t *testing.T) {
	before := ladysFavorBefore()
	written, err := WrittenGame(&WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(writtenLadysFavor)})
	require.NoError(t, err)
	require.True(t, written.Cup)

	now := factsOf(written)
	require.Equal(t, 5, now.Rules.Dice, "positive first: the facts hold something")
	require.Equal(t, factsOf(before.Game), now)

	// They come from the written game and not from what was stored beside it.
	written.Rules.Dice, written.Cheats = 99, nil
	require.Equal(t, factsOf(before.Game), factsOf(written), "the stored settings are not read for a written game")
}
