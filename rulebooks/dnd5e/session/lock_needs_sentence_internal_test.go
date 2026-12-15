// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// TestLockNeedsSentenceNamesWhatIsMissing pins the words of the refusal
// (rpg-project#1813): a label when the prop has one, its id when it has none,
// and several distinct things joined with " or " in the order written.
func TestLockNeedsSentenceNamesWhatIsMissing(t *testing.T) {
	cases := map[string]struct {
		missing []encounter.HeldKey
		want    string
	}{
		"one labelled thing": {
			[]encounter.HeldKey{{Key: "picks", Label: "Lockpicks"}},
			`picking the lock on "storeroom" needs the Lockpicks`,
		},
		"a thing with no label is named by its id": {
			[]encounter.HeldKey{{Key: "picks"}},
			`picking the lock on "storeroom" needs the picks`,
		},
		"two things, in the order written": {
			[]encounter.HeldKey{{Key: "picks", Label: "Lockpicks"}, {Key: "gloves"}},
			`picking the lock on "storeroom" needs the Lockpicks or gloves`,
		},
		"the order is the one given, not sorted": {
			[]encounter.HeldKey{{Key: "gloves", Label: "Gloves"}, {Key: "picks", Label: "Lockpicks"}},
			`picking the lock on "storeroom" needs the Gloves or Lockpicks`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, c.want, lockNeedsSentence("storeroom", c.missing))
		})
	}
}
