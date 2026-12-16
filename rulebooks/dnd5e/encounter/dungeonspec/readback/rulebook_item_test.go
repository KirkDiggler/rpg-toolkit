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
	rb, err := readPropItem(t, binding, names)
	require.NoError(t, err)
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindPropItem {
			return st.Sentence
		}
	}
	require.FailNow(t, "the site says nothing of the prop as an item")

	return ""
}

func readPropItem(t *testing.T, binding string, names dungeonspec.ItemNames) (*readback.ReadBack, error) {
	t.Helper()
	raw, err := os.ReadFile("../testdata/custom-items/site.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := strings.Replace(string(raw), "        item: lieutenants-cloak\n", binding, 1)

	return readback.OfWith(&readback.OfInput{Raw: []byte(source), ItemNames: names})
}

var names = dungeonspec.ItemNames{"dnd5e:weapons:longsword": "Longsword", "dnd5e:equipment:arrows-20": "Arrows (20)"}

// Read-back says what the table names by ref, but never treats a bare word as a rulebook item.
func TestAPlacedRulebookItemSaysItCanBeLootedAndWhatItIs(t *testing.T) {
	withLegacyKey := dungeonspec.ItemNames{"dnd5e:weapons:longsword": "Longsword", "longsword": "Legacy entry"}
	require.Equal(t, "The prop The Lieutenant's Cloak (cloak-on-the-peg) is the item “Longsword”. It can be looted.",
		propItemSentence(t, "        item: dnd5e:weapons:longsword\n", withLegacyKey))

	_, err := readPropItem(t, "        item: longsword\n", withLegacyKey)
	var invalid *dungeonspec.ValidationError
	require.ErrorAs(t, err, &invalid)
}

func TestAPlacedRulebookItemSaysItsCount(t *testing.T) {
	require.Equal(t, "The prop The Lieutenant's Cloak (cloak-on-the-peg) is 2 of the item “Arrows (20)”. It can be looted.",
		propItemSentence(t, "        item: dnd5e:equipment:arrows-20\n        count: 2\n", names))
}

func TestACustomItemOnAPropSaysItCanBeLootedToo(t *testing.T) {
	require.Equal(t, "The prop The Lieutenant's Cloak (cloak-on-the-peg) is the item “Lieutenant's cloak”. It can be looted.",
		propItemSentence(t, "        item: lieutenants-cloak\n", nil))
}
