// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_blessed_test.go is rpg-toolkit#2897 part 1: a player blessed by another
// member (the cleric keeps Bless up) rolls at the dice table. The skill roll
// hands in the run's other sheets beside the roller, as the save does, or
// resolution refuses a roller whose caster is not in the cast.

func TestABlessedPlayerCanWatch(t *testing.T) {
	s := blessedHand(t, "bob", 20)
	require.True(t, holdsBless(t, s, "bob"), "positive first: bob carries Bless, kept up by carol")

	_, err := s.watch("bob")
	require.NoError(t, err, "a blessed player's Watch is rolled")
	watched, ok := actOf(t, s, "bob", tableplay.StepWatched)
	require.True(t, ok, "and told to him")
	require.Positive(t, watched.Step.Total)
}

func TestABlessedPlayerCanTurnADie(t *testing.T) {
	s := blessedHand(t, "alice", 20, 10)
	require.True(t, holdsBless(t, s, "alice"), "positive first: alice carries Bless")

	_, err := s.turn("alice", 0, 5)
	require.NoError(t, err, "a blessed player's Turn is rolled")
	_, ok := actOf(t, s, "alice", tableplay.StepTurned)
	require.True(t, ok, "and told to her")
}

// holdsBless is whether a member's stored sheet carries the Blessed condition.
func holdsBless(t *testing.T, s *tableScene, member string) bool {
	t.Helper()
	if held := heldOf(t, s.mgr, "sess", member); held.Statuses {
		return rowOf(held.Rows, refs.Conditions.Blessed().ID)
	}
	stored, err := s.chars.GetCharacter(context.Background(), member)
	require.NoError(t, err)
	for _, condition := range stored.Conditions {
		if strings.Contains(string(condition), "blessed") {
			return true
		}
	}

	return false
}
