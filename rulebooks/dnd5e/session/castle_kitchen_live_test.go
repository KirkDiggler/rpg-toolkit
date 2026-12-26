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

// TestCastleFeastedComingOffAtTheRunsEndLeavesHerAtHerBaseMaximumOnStatuses
// is TestCastleTheRunsEndTakesBothOff with statuses live and the party read
// by statuses alone: alice tastes the feast (her maximum 2 higher, healed to
// it), and her run's end takes Feasted off her saved sheet, leaving her
// maximum at the base and her current hit points capped at it, read over
// the game as the host reads her.
func TestCastleFeastedComingOffAtTheRunsEndLeavesHerAtHerBaseMaximumOnStatuses(t *testing.T) {
	ctx := context.Background()
	compiled, err := dungeonspec.Load(castleSource(t))
	require.NoError(t, err)
	c := &freeRoamCastle{
		live: &actCapture{}, dice: &castleDice{d20s: []int{18}},
		characters: newFakeCharacters(armedFighter("alice"), healingCleric()),
		encounters: newFakeEncounters(), sessions: newFakeSessions(), seats: newFakeSeats(),
	}
	liveManager := func() *session.Manager {
		mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(c.live), Seats: c.seats, CharacterConfig: newFakeCharacterConfig(),
			PresentationIDs: testPresentationIDs{}, Dice: c.dice, TurnDriver: session.Driver(),
			Sessions: c.sessions, Encounters: c.encounters, Characters: c.characters,
		})
		require.NoError(t, err)
		return mgr
	}
	c.mgr = liveManager()
	_, err = hostLaunch(c.mgr, ctx, &session.LaunchInput{Session: "sess", Dungeon: withWorld(&compiled, castleWorld), Party: []string{"alice", "cleric"}})
	require.NoError(t, err)
	for _, sheet := range c.characters.byID {
		toStatuses(sheet)
	}
	require.NoError(t, npcsToStatuses(c.sessions))
	cook, err := c.mgr.Where(ctx, &session.WhereInput{Session: "sess", Member: "cook"})
	require.NoError(t, err)
	require.NoError(t, c.setCell("alice", cook.Position.X-1, cook.Position.Y))

	start, err := c.kitchenSheet("alice")
	require.NoError(t, err)
	require.Equal(t, start.maximum, start.hitPoints, "precondition: she starts at full")
	require.NoError(t, c.sayToTheCook(c.mgr, "alice", "taste"))
	fed, err := c.kitchenSheet("alice")
	require.NoError(t, err)
	require.Equal(t, 1, fed.feasted, "precondition: she is feasted, read by statuses")
	require.Equal(t, start.maximum+2, fed.maximum)
	require.Equal(t, start.maximum+2, fed.hitPoints, "precondition: healed to the raised maximum")

	_, err = liveManager().Exit(ctx, &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	require.NoError(t, err)
	exit, err := c.kitchenSheet("alice")
	require.NoError(t, err)
	require.Zero(t, exit.feasted, "her run's end took Feasted off")
	require.Equal(t, start.maximum, exit.maximum, "the maximum is back to the base")
	require.Equal(t, start.maximum, exit.hitPoints, "and her hit points are capped at it")
	require.Equal(t, start.maximum, c.characters.byID["alice"].HitPoints, "capped on the saved sheet, not only in the read")
}
