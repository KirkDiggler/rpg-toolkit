// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// unloadableOwn is a held status the game refuses to load: the rulebook's
// prone, saved with a resource prone does not declare.
var unloadableOwn = status.Data{ID: "prone", Have: map[string]int{"no-such-resource": 1}}

// TestAnUnloadableOwnStatusBlocksTheTurnVisibly: a player whose own sheet
// holds a status the game will not load still gets a panel. Afford does not
// fail; every action is unavailable for that reason (ShortfallUnreadable,
// naming the status) and carries no rows, and ending the turn is still
// possible. The control is the same bard's panel before the status: Cast is
// offered.
func TestAnUnloadableOwnStatusBlocksTheTurnVisibly(t *testing.T) {
	s := castScene(t, castingBardWithSpells("bard", spells.Bane), 2)
	require.True(t, rowOfVerb(t, affordRows(t, s.mgr, "bard"), session.VerbCast).Available, "control: the bard can cast")

	bard := s.characters.byID["bard"]
	bard.Statuses = append(bard.Statuses, unloadableOwn)

	rows := affordRows(t, s.mgr, "bard")
	sawEndTurn := false
	for _, row := range rows {
		require.Empty(t, row.StatusRows, "%s carries no row", row.Verb)
		if row.Verb == session.VerbEndTurn {
			sawEndTurn = true
			require.True(t, row.Available, "ending the turn is still possible")
			continue
		}
		require.False(t, row.Available, "%s is not offered", row.Verb)
		require.NotNil(t, row.Why, row.Verb)
		require.Equal(t, session.ShortfallUnreadable, row.Why.Reason, row.Verb)
		require.Contains(t, row.Why.Text, "no-such-resource", "%s names what will not load", row.Verb)
		require.Nil(t, row.Attack, "no compiled attack to swing: %s", row.Verb)
	}
	require.True(t, sawEndTurn, "the panel offers End Turn")
}
