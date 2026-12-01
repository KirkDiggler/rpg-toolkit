// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// castle_gate_bump_test.go is THE BUMP SPEAKS at the session (rpg-project#842,
// S2 of the guard holds the gate, design R2 and R7): a player's attempt a
// body stops is a `barred` beat the body hears at once. The session folds
// the beat into a BarredAct, answers the Move with Barred and a door verb
// with Refused (never an error), and the guard's line reaches the act stream
// as any table pick does. Each test plays one verb and reads the acts it
// published.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// alice and gate1 are the two parties every bump names.
var (
	aliceParty = session.Party{Kind: session.PartyMember, ID: "alice"}
)

// saidBy is every Speech act in acts that names who as its speaker and
// carries their words.
func saidBy(acts []session.Act, who session.Party) []found[session.SpeechAct] {
	return where[session.SpeechAct](acts, func(s session.SpeechAct) bool { return s.Speaker == who && s.Words != nil })
}

// TestCastleAClickOnAPassableBodyIsRefused: the goal R8 opens is a cell a
// body blocks. A body she may pass but not stop on, her ally the cleric or
// the neutral pedlar, is still refused before any step, as the composition's
// ValidateWalkEnd answers: ErrBadPosition, she has not moved, and nothing is
// written. Neither hears a bump.
func TestCastleAClickOnAPassableBodyIsRefused(t *testing.T) {
	for _, who := range []string{"cleric", "pedlar"} {
		t.Run(who, func(t *testing.T) {
			c := openTheGateWithGateOneAlone(t, 18)
			start := c.where(t, "alice")
			path := c.walkInto(t, memberOf(t, c.world(t), encounter.MemberID(who)).Position)
			c.live.mu.Lock()
			c.live.acts = nil
			c.live.mu.Unlock()

			_, err := walkOn(context.Background(), c.mgr, &session.MoveInput{Session: "sess", Member: "alice", Path: path})
			require.ErrorIs(t, err, session.ErrBadPosition, "a passable body's cell is no place to stop")
			require.Equal(t, start, c.where(t, "alice"), "and she has not moved")
			c.live.mu.Lock()
			defer c.live.mu.Unlock()
			require.Empty(t, where[session.BarredAct](c.live.acts, func(session.BarredAct) bool { return true }), "no bump is written")
		})
	}
}
