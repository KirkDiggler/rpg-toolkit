// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// given_to_who_sees_live_test.go is who is told a thing's giving, with
// statuses live: the status a used thing gives is told to whoever sees its
// holder, as the legacy path tells it, and never rides the use's beat to a
// member who does not. Carol drinks her tonic behind the corner wall; alice,
// who cannot see her, must not learn of it.

func TestALiveThingsGivingIsToldToWhoSeesTheHolderAndNotToWhoDoesNot(t *testing.T) {
	s := launchGivenScene(t, true, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	holdNoConditions(s.chars, s.sess, s.run)
	s.givenBy("carol", "give-quick-tonic")
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: s.run, Member: "carol", Path: []spatial.Position{
		axial(-6, 11), axial(-6, 10), axial(-6, 9), axial(-6, 8), axial(-7, 8), axial(-7, 7), axial(-6, 7),
	}})
	require.NoError(t, err, "carol walks behind the corner wall")
	s.activate("carol", s.rowsNamed("carol", quickTonicRow)[0].ID)
	require.True(t, heldOf(t, s.mgr, s.run, "carol").Statuses, "precondition: carol is read from her statuses")
	require.Equal(t, []given{{Holder: "carol", Name: bullsName}}, s.toldGiven("carol"), "carol is told her own")

	s.say("alice", "guard-1", "drink-me")

	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("alice"),
		"alice is told her own giving, and not carol's, which she did not see")
	require.Equal(t, []given{{Holder: "alice", Name: drunkName}}, s.toldGiven("bob"),
		"bob, who sees alice but not carol, is told alice's alone")
	require.Equal(t, []given{{Holder: "carol", Name: bullsName}}, s.toldGiven("carol"),
		"carol, out of alice's sight, is told of her own and nothing more")
}
