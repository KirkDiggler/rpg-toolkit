// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// interactions_test.go: the root `interactions:` key is retired
// (rpg-project#989, road step 8); its refusals are in
// retired_conversation_words_test.go. What stays here is the compiler's
// output carrying none.

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A room with no `interactions:` lowers none.
func TestNoInteractionsLowersNone(t *testing.T) {
	compiled := loadSource(t, optionsOnGoblin(gossipOption))
	require.Nil(t, compiled.Field.Interactions)
}
