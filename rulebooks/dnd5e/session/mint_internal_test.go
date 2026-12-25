// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAMintedMonsterStoresItsFreeReactions: the monster mint gives the
// reactions every combatant has to the new sheet as statuses, the way the
// character draft does, because a member holds only what its stored record
// says, and writes no condition blob. A mint that skipped this would make a
// monster that never takes an opportunity attack.
func TestAMintedMonsterStoresItsFreeReactions(t *testing.T) {
	skeleton, err := instantiate("skel-1", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)

	require.Empty(t, skeleton.Conditions, "the mint writes no condition blob")
	once := 0
	for _, held := range skeleton.Statuses {
		if held.ID == refs.Conditions.OpportunityAttack().ID {
			once++
		}
	}
	require.Equal(t, 1, once, "held once, so the encounter never sees it held twice")
}

// TestAMintedMonsterIsSeenHoldingItsFreeReactions closes the loop through the
// reader: what the mint stored is what the conditions seam observes, read on
// the session's game.
func TestAMintedMonsterIsSeenHoldingItsFreeReactions(t *testing.T) {
	skeleton, err := instantiate("skel-1", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)
	seam := equipmentBeside(standingSeam{
		ctx:   context.Background(),
		data:  &SessionData{NPCs: []monster.Data{*skeleton}},
		kinds: map[string]encounter.MemberKind{"skel-1": encounter.KindMonster},
		facts: newSheetFactsMemo(func(context.Context, *SessionData) (*status.Game, error) {
			return status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
		}),
	})

	got, err := seam.Conditions([]encounter.MemberID{"skel-1"})
	require.NoError(t, err)

	require.NotNil(t, got["skel-1"])
	refsSeen := make([]string, 0, len(got["skel-1"].Conditions))
	for _, seen := range got["skel-1"].Conditions {
		refsSeen = append(refsSeen, seen.ConditionRef)
	}
	require.Contains(t, refsSeen, status.RefOf(refs.Conditions.OpportunityAttack().ID).String())
}
