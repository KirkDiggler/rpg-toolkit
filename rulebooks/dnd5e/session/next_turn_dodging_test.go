// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// The rulebook's Dodging, rebuilt from parts, beside the site statuses of
// next_turn_test.go. Its ending is not told (nobody gave it by name), so
// these tests read whether the sheet holds it.

// dodge has member take the Dodge action through the session's own door.
func (s *nextTurnScene) dodge(member string) {
	s.t.Helper()
	id := activationSelector(s.t, s.mgr, member, refs.CombatAbilities.Dodge().String())
	_, err := s.mgr.Activate(context.Background(), &session.ActivateInput{Session: s.run, Member: member, DeclarationID: id})
	require.NoError(s.t, err)
}

// dodging reports whether member's saved sheet holds Dodging.
func (s *nextTurnScene) dodging(member string) bool {
	s.t.Helper()
	held, err := conditions.HoldsRef(storedSheet(s.t, s.chars, member).Conditions, refs.Conditions.Dodging())
	require.NoError(s.t, err)
	return held
}

// As built at this commit: a Dodge taken outside a fight announces its wait,
// and the session finds no site status at that application, so it arms
// nothing and Dodging outlasts the world round.
func TestNextTurnDodgingOutsideAFightOutlastsAWaitAsBuilt(t *testing.T) {
	s := newNextTurnScene(t)
	before := s.highWater()
	s.dodge("alice")
	start := s.highWater()
	require.Equal(t, before+1, start, "the Dodge action is itself a round of the world")
	require.True(t, s.dodging("alice"))
	require.Empty(t, s.encs.byID[s.run].Lapses, "no count is armed for Dodging")
	s.wait("alice")
	require.Equal(t, start+1, s.highWater())
	require.True(t, s.dodging("alice"), "Dodging is still held after the world round")
}
