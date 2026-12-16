// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// propItemSentence reads the custom-items site back with the peg's item
// rewritten, and returns what is said of the prop that is an item
// (rpg-project#1825).
func propItemSentence(t *testing.T, binding string, names dungeonspec.ItemNames) string {
	t.Helper()
	raw, err := os.ReadFile("../testdata/custom-items/site.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := strings.Replace(string(raw), "        item: lieutenants-cloak\n", binding, 1)
	rb, err := readback.OfWith(&readback.OfInput{Raw: []byte(source), ItemNames: names})
	require.NoError(t, err)
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindPropItem {
			return st.Sentence
		}
	}
	require.FailNow(t, "the site says nothing of the prop as an item")

	return ""
}

var names = dungeonspec.ItemNames{"longsword": "Longsword", "arrows-20": "Arrows (20)"}

// A placed thing that is an item says it can be looted, and what it is by name.
func TestAPlacedRulebookItemSaysItCanBeLootedAndWhatItIs(t *testing.T) {
	require.Equal(t, "The prop The Lieutenant's Cloak (cloak-on-the-peg) is the item “Longsword”. It can be looted.",
		propItemSentence(t, "        item: longsword\n", names))
}

func TestAPlacedRulebookItemSaysItsCount(t *testing.T) {
	require.Equal(t, "The prop The Lieutenant's Cloak (cloak-on-the-peg) is 2 of the item “Arrows (20)”. It can be looted.",
		propItemSentence(t, "        item: arrows-20\n        count: 2\n", names))
}

func TestACustomItemOnAPropSaysItCanBeLootedToo(t *testing.T) {
	require.Equal(t, "The prop The Lieutenant's Cloak (cloak-on-the-peg) is the item “Lieutenant's cloak”. It can be looted.",
		propItemSentence(t, "        item: lieutenants-cloak\n", nil))
}
