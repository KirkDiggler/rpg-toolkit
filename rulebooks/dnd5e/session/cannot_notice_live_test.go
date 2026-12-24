// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// cannot_notice_live_test.go is cannot-notice with statuses live: a player
// read from her statuses who holds one that takes noticing away has a
// passive Perception of zero and sees nowhere, as the root says it
// (status.SheetRead.PassivePerception and SightFeet over the sheet's own
// numbers); the session passes the sheet's number and keeps none.
//
// WAITS ON THE ROOT AT 1146568c.

func TestALiveUnnoticingPlayerHasNoPassiveAndNoSight(t *testing.T) {
	s := launchNoticeRunWith(t, scene{Field: noticeHall(), Party: []sceneSeat{seatAt("alice", 2, 1), seatAt("bob", 3, 1)},
		Monsters: []dungeonspec.MonsterPlacement{noticeGuard(2, 2)}}, session.Pass{}, true)
	holdNoConditions(s.config.Characters.(*fakeCharacters), s.config.Sessions.(*fakeSessions), "sess")
	ctx := context.Background()
	before, err := session.SheetFactsForTest(ctx, s.mgr, "sess", "alice")
	require.NoError(t, err)
	require.Positive(t, before.PassivePerception, "positive control: she notices before the line")
	sight, err := session.SightForTest(ctx, s.mgr, "sess", "alice")
	require.NoError(t, err)
	require.Positive(t, sight, "positive control: she sees before the line")

	require.NoError(t, s.say("alice", "guard", "dull-me"))
	require.True(t, heldOf(t, s.mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")

	after, err := session.SheetFactsForTest(ctx, s.mgr, "sess", "alice")
	require.NoError(t, err)
	require.Equal(t, []string{"Unnoticing"}, after.CannotNotice)
	require.Zero(t, after.PassivePerception)
	sight, err = session.SightForTest(ctx, s.mgr, "sess", "alice")
	require.NoError(t, err)
	require.Zero(t, sight)
}
