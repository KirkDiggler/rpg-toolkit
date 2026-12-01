// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// taught_line_test.go is slice 8m (rpg-project#1381, step 8 of
// rpg-project#989): what an author is told about a note a line gives that
// names no interaction. There is no fixed list of carriers to name, so the
// sentence says the others who catch the words note it too.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// Test 9: read back to an author, whole.
func TestATaughtLinesNoteIsReadBackToItsAuthor(t *testing.T) {
	raw, _ := theCastle(t)
	const plain = "              - say: In the great hall. You’re expected.\n"
	source := string(raw)
	require.Equal(t, 1, strings.Count(source, plain), "the castle says the captain's plain line once")
	source = strings.Replace(source, plain, plain+
		"                give: { topic: admitted, to: spoken_to, about: speaker, heard_by: carriers_who_witnessed }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var grant readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLineGrant && strings.HasSuffix(st.Path, "monsterBindings.captain.options[8].success[0].give") {
			grant = st
		}
	}
	require.NotEmpty(t, grant.Sentence, "the line's note is said")
	require.Equal(t, "When the line “Where will the feast be, captain?” (`the-way-in`) is said, Guard Captain (captain) — "+
		"the creature the line is said to — is given the topic `admitted`, and notes it about the speaker alone, "+
		"if Guard Captain (captain) sees the speaker (not whoever stands beside the speaker). "+
		"Every other creature whose ears the line's words reached when it was said, that is up and is not of the "+
		"speaker's party, notes `admitted` about the same members too, having heard it, whether or not it sees them "+
		"itself; one the words did not reach notes nothing, even if it saw the line said. "+
		"When the one given it notes it about nobody, nobody else notes anything either.", grant.Sentence)
}
