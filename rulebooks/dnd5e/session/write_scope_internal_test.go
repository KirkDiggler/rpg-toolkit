// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestOnlyAWrittenMonsterIsKeyed pins freshness's cost (rpg-toolkit#1958
// item 16): a monster is keyed for the re-look when a verb writes its sheet,
// and a monster the verb never writes is never keyed, so never read.
func TestOnlyAWrittenMonsterIsKeyed(t *testing.T) {
	scope := &writeScope{data: &SessionData{NPCs: []monster.Data{
		{ID: "goblin-1"}, {ID: "goblin-2"},
	}}}

	require.NoError(t, scope.replaceMonsterSheet(&monster.Data{ID: "goblin-1", Statuses: []status.Data{{ID: "dodging"}}}))
	require.NoError(t, scope.replaceMonsterSheet(&monster.Data{ID: "goblin-1"}))

	require.True(t, scope.npcSheetsReplaced["goblin-1"], "goblin-1's sheet was replaced")
	_, keyed := scope.npcSheetsReplaced["goblin-2"]
	require.False(t, keyed, "goblin-2 was never written, so it is never keyed")
	require.True(t, scope.touched, "a replaced sheet changes the session record")
}

// TestAWrittenCharacterIsTouchedWithoutReadingTheReport: the members freshness
// re-checks are carried on the scope as IDs, and the report names each
// aggregate once however many times it was saved.
func TestAWrittenCharacterIsTouchedWithoutReadingTheReport(t *testing.T) {
	scope := &writeScope{written: []string{"encounter:run"}}

	scope.noteCharacterWritten("alice")
	scope.noteCharacterWritten("alice")

	require.Equal(t, map[encounter.MemberID]bool{"alice": true}, scope.sheetsWritten)
	require.Equal(t, []string{"encounter:run", "character:alice"}, scope.written)
}
