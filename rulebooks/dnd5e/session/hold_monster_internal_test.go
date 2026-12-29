// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Catches the sheet fact read off a bare load (rpg-project#990): a monster
// saved holding the castle's Held status (it takes moving away) answers held
// to the seam, and one holding nothing may move. It replaces the legacy
// TestAMonsterSavedWhileHeldIsAnsweredHeld, which saved the hold as a
// condition blob.
func TestAMonsterSavedHoldingAHoldIsAnsweredHeld(t *testing.T) {
	ctx := context.Background()
	game, err := statusGameOf(map[string]json.RawMessage{"held": json.RawMessage(statusesGameCastle["held"])})
	require.NoError(t, err)
	ogre := func(held ...status.Data) *monster.Data {
		return &monster.Data{ID: "ogre-1", Name: "Ogre", HitPoints: 20, MaxHitPoints: 20, ArmorClass: 11, Statuses: held}
	}

	reads, err := monsterHeldReads(ctx, "ogre-1", ogre(status.Data{ID: "held"}), game)
	require.NoError(t, err)
	require.Equal(t, []string{"Held"}, reads.cannotMove, "the seam answers from the statuses held")

	reads, err = monsterHeldReads(ctx, "ogre-1", ogre(), game)
	require.NoError(t, err)
	require.Empty(t, reads.cannotMove, "a monster holding nothing may move")
}

// Catches the hold dropped between the composition and a hosted driver
// (rpg-project#990): a held creature's view names what holds it, and an
// unheld one's names nothing.
func TestAHeldCreaturesViewNamesWhatHoldsIt(t *testing.T) {
	held := projectMonsterView(encounter.MonsterView{Self: "ogre-1", CannotMove: []string{"Held"}})
	require.Equal(t, []string{"Held"}, held.CannotMove)
	free := projectMonsterView(encounter.MonsterView{Self: "ogre-1"})
	require.Empty(t, free.CannotMove, "a creature nothing holds may move")
}
