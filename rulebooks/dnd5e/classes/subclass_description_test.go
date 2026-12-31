// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestTheDraconicBloodlineSaysWhatItGivesAndWhatItDoesNot: the origin's
// description, which the creation screen shows, names Draconic Resilience
// and says in a player's words that the dragon ancestor is not offered.
func TestTheDraconicBloodlineSaysWhatItGivesAndWhatItDoesNot(t *testing.T) {
	require.Equal(t, "Magic inherited from draconic ancestry. Draconic Resilience: your hit point maximum "+
		"rises by 1 for each sorcerer level, and while you wear no armor your armor class is 13 + your "+
		"Dexterity modifier. Choosing your dragon ancestor is not available yet.",
		SubClassDescription(DraconicBloodline))
}
