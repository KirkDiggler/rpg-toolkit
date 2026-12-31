// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// everyoneSeesTheWholeMap is the Sight capability the internal tests install.
//
// Nobody is ever bounded by distance: these tests are about clocks, not about
// light, and the capability is required at construction so they have to say so.
// The rulebook's real answer is the production consumer's business.
type everyoneSeesTheWholeMap struct{}

func (everyoneSeesTheWholeMap) Sight(members []MemberID) (map[MemberID]int, error) {
	out := make(map[MemberID]int, len(members))
	for _, id := range members {
		out[id] = 1_000_000
	}

	return out, nil
}

// lightsUp is a Sight that sees nothing until [lightUp] gives members their
// eyes, then sees the whole map for those members. It is for a scene that
// forms its fight BY HAND ([Encounter.form]) with both sides in one room: in
// the dark at setup, the room starts no fight of its own; once the fight is
// formed, the members lit perceive what they face, as in a fight still being
// fought — a fight whose hunt is given up ends a round on ([ByUnseen]). A
// member left unlit sees nobody, so a free roamer in the same room makes no
// contact.
type lightsUp struct{ seeing map[MemberID]bool }

func (l *lightsUp) Sight(members []MemberID) (map[MemberID]int, error) {
	lit, err := everyoneSeesTheWholeMap{}.Sight(members)
	if err != nil {
		return nil, err
	}
	for _, id := range members {
		if !l.seeing[id] {
			lit[id] = 0
		}
	}

	return lit, nil
}

// lightUp gives the named members of the scene's [lightsUp] their sight and
// looks again for everyone.
func lightUp(t *testing.T, enc *Encounter, members ...MemberID) {
	t.Helper()
	require.NotEmpty(t, members, "name who can see")
	sight, ok := enc.sight.(*lightsUp)
	require.True(t, ok, "the scene's sight is lightsUp")
	if sight.seeing == nil {
		sight.seeing = make(map[MemberID]bool)
	}
	for _, id := range members {
		sight.seeing[id] = true
	}
	_, _, err := enc.refreshSight(enc.rosterIDs())
	require.NoError(t, err)
}

// lightsOut takes every member's sight away again and looks again for
// everyone: what each saw is now a memory.
func lightsOut(t *testing.T, enc *Encounter) {
	t.Helper()
	sight, ok := enc.sight.(*lightsUp)
	require.True(t, ok, "the scene's sight is lightsUp")
	sight.seeing = nil
	_, _, err := enc.refreshSight(enc.rosterIDs())
	require.NoError(t, err)
}
