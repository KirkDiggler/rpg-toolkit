// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// a_thing_is_used_up_test.go is THE READ-BACK SAYS A THING USED FROM THE PACK
// (rpg-project#1521, story #1448): an item with lets and no slot reads as
// carried and used, never as worn and never as only carried.

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func TestAThingIsUsedUp_TheReadBackSaysCarriedAndUsedNotWorn(t *testing.T) {
	raw, err := os.ReadFile("../../castletest/testdata/a-thing-is-used-up-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	said := map[string]string{}
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindItem {
			said[st.Path] = st.Sentence
		}
	}
	require.Len(t, said, 3, "the draught, the tonic and the cloak are each said")

	const used = "is carried and used, not worn: it has no slot. What it lets its holder do is written in its own words under"
	require.Contains(t, said["customItems.healing-draught"], used)
	require.Contains(t, said["customItems.tonic"], used)
	for _, id := range []string{"healing-draught", "tonic"} {
		s := said["customItems."+id]
		require.NotContains(t, s, "wearer", id)
		require.NotContains(t, s, "lets its holder do nothing", "%s is not an only-carried item", id)
		require.NotContains(t, s, "stays in a character's inventory", "%s is not an only-carried item", id)
	}

	// The cloak reads as it always did.
	require.Equal(t, "The custom item `lieutenants-cloak`, named “Lieutenant's cloak”. What it lets its wearer do is written in its own words "+
		"under `customItems.lieutenants-cloak`, and the rules judge them when a run starts. "+
		"A character can own any number of it: each one looted is its own item.", said["customItems.lieutenants-cloak"])
}
