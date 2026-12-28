// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAnAsksDieIsTheOffersAdds: the die a pause tells is the offer's own
// Adds, filled as the status was given ($die), so the ask and the offer's
// words (status.SayDo) never disagree.
func TestAnAsksDieIsTheOffersAdds(t *testing.T) {
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "inspired", With: map[string]any{"die": "1d10", status.GiverHole: "bard-1"}}}
	out, err := heroSwings(t, hero, &actionRoller{singles: []int{11}})
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	require.Equal(t, "1d10", out.Posed.Ask.Offer.Die)

	h, err := readFrozen(out.Posed.Frozen)
	require.NoError(t, err)
	var frozen frozenStrikeStatus
	require.NoError(t, decodeState(h, &frozen))
	dos, err := status.DecodeDos(frozen.Courier.Offer)
	require.NoError(t, err)
	require.Len(t, dos, 1)
	offer, ok := dos[0].(status.Offer)
	require.True(t, ok)
	require.Equal(t, offer.Adds, out.Posed.Ask.Offer.Die, "the ask's die is the offer's Adds")
	require.Contains(t, status.SayDo(offer), "1d10", "and the offer's own words say the same die")
}
