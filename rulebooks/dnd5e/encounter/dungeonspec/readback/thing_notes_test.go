// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// TestAWriteAndAReadInAThingAreSaidAsWhatTheyAre (rpg-project#1409): the
// author reads back that the guard writes in the book and that the other
// goes to the book and reads it, never that either "notes" something about
// someone.
func TestAWriteAndAReadInAThingAreSaidAsWhatTheyAre(t *testing.T) {
	raw, err := os.ReadFile("../testdata/gate-book-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)
	said := map[string]string{}
	for _, st := range rb.Statements() {
		said[st.Path] = st.Sentence
	}

	require.Contains(t, said["behaviorDefinitions.gate-writer.outcomes.admitted[0]"], "writes `admitted` as `yes`")
	require.Equal(t, "Entering `reading`, it reads `admitted` in `gate-book`, where it lies, and comes to note each note written "+
		"there, about whomever it was written about, as read, with its writer. A read is done after the state's other outcomes.",
		said["behaviorDefinitions.gate-reader.outcomes.reading[0]"])
}
