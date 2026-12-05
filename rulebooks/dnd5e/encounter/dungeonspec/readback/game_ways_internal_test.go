// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// Every built-in way (the list mirrored from tableplay) has its words, and
// nothing else does: a new built-in with no sentence fails here, and so does a
// sentence for a way that is gone.
func TestEveryBuiltInWayHasItsWordsAndNoOtherDoes(t *testing.T) {
	var said []string
	for name := range builtInWayWords {
		said = append(said, name)
	}
	sort.Strings(said)
	want := append([]string(nil), dungeonspec.BuiltInWays...)
	sort.Strings(want)
	require.Equal(t, want, said)
}
