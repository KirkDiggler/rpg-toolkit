// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// kept_giver_launch_live_test.go is a status kept by its giver, given by a
// giver with no sheet, with statuses live: the game keeps the content it
// started with (the world's statuses read at launch), so a status a prop or
// a table game would keep up is refused when the run launches, in the giver's
// words, and no running run is ever asked to give it. The legacy twins
// (TestKeptGivingFromAPropRefusesWithTheGiverReason,
// TestKeptGivingFromATableRecordsTheGiverReason) change a running site and
// keep their own claims.

// liveLaunch launches compiled with statuses live and answers the launch's error.
func liveLaunch(t *testing.T, compiled *dungeonspec.Compiled) error {
	t.Helper()
	sheets := []*character.Data{talkingFighter("alice"), talkingFighter("bob")}
	mgr, err := newTestManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: &tableDice{},
		TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: newFakeCharacters(sheets...),
	})
	require.NoError(t, err)
	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: compiled, Party: []string{"alice", "bob"},
	})
	return err
}

func TestALiveKeptStatusASheetlessGiverWouldKeepIsRefusedAtLaunch(t *testing.T) {
	t.Run("control: an ordinary status from a prop and a game launches", func(t *testing.T) {
		require.NoError(t, liveLaunch(t, compiledSite(t, append(writtenContestPairs(goodTipsy), shelfGivingTipsy()...))))
	})
	t.Run("from a prop", func(t *testing.T) {
		pairs := []string{worldAt, keptTipsyBlock}
		err := liveLaunch(t, compiledSite(t, append(pairs, shelfGivingTipsy()...)))
		require.ErrorIs(t, err, session.ErrUnknownContent)
		require.ErrorContains(t, err, `status "tipsy" at room.room.propBindings.shelf.options[0].success[0].apply_status.status: `+propKeeperSays)
	})
	t.Run("from a table game", func(t *testing.T) {
		err := liveLaunch(t, compiledSite(t, writtenContestPairs(keptTipsyBlock)))
		require.ErrorIs(t, err, session.ErrUnknownContent)
		require.ErrorContains(t, err, `status "tipsy" at games.ladys-favor.on[0].give.status: `+gameKeeperSays)
	})
}
