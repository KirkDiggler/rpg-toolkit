// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// line_option_test.go: a line's statements carry its id as an `option`
// connection, the key of the `spoke` beat a said line writes, so a reader
// joins the beat to the line's grants without reading a sentence.

func optionsOf(st readback.Statement) []string {
	var ids []string
	for _, c := range st.Connects {
		if c.Kind == readback.ConnOption {
			ids = append(ids, c.ID)
		}
	}

	return ids
}

func statementsOf(t *testing.T, path string) map[string]readback.Statement {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)
	out := map[string]readback.Statement{}
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLine || st.Kind == readback.KindLineGrant {
			out[string(st.Kind)+" "+st.Path] = st
		}
	}

	return out
}

func conversationStatements(t *testing.T) map[string]readback.Statement {
	t.Helper()

	return statementsOf(t, conversationsPath)
}

func TestALineWithAGrantCarriesItsIdOnTheLineAndOnTheGrant(t *testing.T) {
	said := statementsOf(t, hailPath)
	line, ok := said["line room.room.monsterBindings.porter.options[0]"]
	require.True(t, ok, "positive first: the line is said")
	grant, ok := said["line.grant room.room.monsterBindings.porter.options[0].success[0].apply_status"]
	require.True(t, ok, "positive first: its status grant is said")
	require.Equal(t, []string{"guest"}, optionsOf(line))
	require.Equal(t, []string{"guest"}, optionsOf(grant))
	require.Contains(t, grant.Connects, readback.Connection{Kind: readback.ConnOption, ID: "guest", Role: readback.RoleOf})
	require.Contains(t, grant.Connects, readback.Connection{Kind: readback.ConnStatus, ID: "welcomed", Role: readback.RoleGives}, "what it already said is kept")
}

func TestANoteGrantNamesItsLineOnceAsItAlwaysDid(t *testing.T) {
	said := conversationStatements(t)
	line, ok := said["line conversations.gate-claims.lines[3]"]
	require.True(t, ok, "positive first: the line is said")
	grant, ok := said["line.grant conversations.gate-claims.lines[3].success[0].give"]
	require.True(t, ok, "positive first: its grant is said")
	require.Equal(t, []string{"vouch"}, optionsOf(line))
	require.Equal(t, []string{"vouch"}, optionsOf(grant), "once: the note's own `on` connection is the line")
	require.Contains(t, grant.Connects, readback.Connection{Kind: readback.ConnOption, ID: "vouch", Role: "on", Is: "said"})
}

func TestEachLineOfAConversationKeepsItsOwnId(t *testing.T) {
	said := conversationStatements(t)
	for path, id := range map[string]string{
		"conversations.gate-claims.lines[0]": "troupe",
		"conversations.gate-claims.lines[1]": "come-quietly",
		"conversations.gate-claims.lines[2]": "never-alive",
		"conversations.gate-claims.lines[3]": "vouch",
	} {
		line, ok := said["line "+path]
		require.True(t, ok, path)
		require.Equal(t, []string{id}, optionsOf(line), path)
	}
}

func TestACreaturesOwnLineCarriesItsIdToo(t *testing.T) {
	said := conversationStatements(t)
	line, ok := said["line room.room.monsterBindings.captain.options[0]"]
	require.True(t, ok)
	require.Equal(t, []string{"guest"}, optionsOf(line))
}

// The conversation the line is written under stays where it was: the line's
// `said-to`. A grant's path names it; no new connection is added for it.
func TestTheConversationIsNamedOnceByTheLineNotRepeatedOnItsGrant(t *testing.T) {
	said := conversationStatements(t)
	line := said["line conversations.gate-claims.lines[3]"]
	require.Contains(t, line.Connects, readback.Connection{Kind: readback.ConnSharedLines, ID: "gate-claims", Role: "said-to"})
	for _, c := range said["line.grant conversations.gate-claims.lines[3].success[0].give"].Connects {
		require.NotEqual(t, readback.ConnSharedLines, c.Kind)
	}
}
