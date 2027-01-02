// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// level_up_world_status_test.go: A LEVEL TAKEN WHILE HOLDING A WORLD STATUS
// (rpg-project#2020). The rulebook refuses a level when it cannot read the
// hit point maximum before and after it, because a growth it cannot see is
// lost for good. A world status is readable only in the game it was given
// in, so LevelUp reads the sheet in its run's game, as every play verb does.

// feastedAtTheKitchen seats alice, a level-1 fighter who has earned level 2,
// in the kitchen run, and she eats: she holds the world's Feasted (+2
// maximum hit points, healing the 2 it raises).
func feastedAtTheKitchen(t *testing.T) (*session.Manager, *fakeCharacters, *fakeSessions) {
	t.Helper()
	characters := newFakeCharacters(advancingFighter("alice"))
	sessions := newFakeSessions()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)

	cook := monsterAt("cook", refs.Monsters.Goblin().String(), 0, 0)
	cook.Faction = "kitchen"
	cook.Options = []encounter.Option{cookLine("feast", "feasted")}
	sc := ambushWorld(cook)
	sc.Field.Factions = []encounter.FactionInput{{ID: "kitchen"}}
	sc.Field.Dispositions = []encounter.DispositionInput{{
		Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral,
	}}
	launched := launchScene(t, mgr, sc)
	require.Empty(t, launched.Formed, "nobody hostile is in sight: a level is not refused for a fight")

	_, err = mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "feast"})
	require.NoError(t, err)
	return mgr, characters, sessions
}

// TestALevelTakenHoldingAWorldStatusThatRaisesTheMaximumGrowsByTheWholeGain:
// alice, seated in the kitchen run, holds the world's Feasted (+2 maximum
// hit points). She takes level 2 averaged (8: half a d10 plus one, plus 2
// for CON 14). Her maximum and her current hit points each rise by all 8.
func TestALevelTakenHoldingAWorldStatusThatRaisesTheMaximumGrowsByTheWholeGain(t *testing.T) {
	ctx := context.Background()
	mgr, characters, _ := feastedAtTheKitchen(t)

	played := func() (current, maximum int) {
		t.Helper()
		stored, err := characters.GetCharacter(ctx, "alice")
		require.NoError(t, err)
		sheet, err := character.Load(ctx, stored)
		require.NoError(t, err)
		game, err := mgr.StatusGameForTest(ctx, "sess")
		require.NoError(t, err)
		sheet.ReadStatusesIn(game)
		return sheet.GetHitPoints(), sheet.GetMaxHitPoints()
	}
	current, maximum := played()
	require.Equal(t, 14, maximum, "control: her 12 and the world's Feasted +2")
	require.Equal(t, 14, current, "control: Feasted's heal fills the 2 it raised")

	out, err := mgr.LevelUp(ctx, &session.LevelUpInput{Character: "alice", HitPointMethod: session.HitPointsAverage})
	require.NoError(t, err, "a world status is read in the run's game, so its maximum is known")
	require.Equal(t, 8, out.Gained.HitPointGain)

	current, maximum = played()
	require.Equal(t, 22, maximum, "the maximum grew by all 8")
	require.Equal(t, 22, current, "and so did her current hit points")
}

// TestALevelTakenOnASeatWhoseRunIsGoneIsReadOverTheRulebook: alice's seat
// still names the kitchen run, but the run is gone. She has no world, as
// [session.Manager.WorldOf] answers, so her held Feasted reads inert over
// the rulebook's game. The level is still taken, and is not refused as a
// missing session.
func TestALevelTakenOnASeatWhoseRunIsGoneIsReadOverTheRulebook(t *testing.T) {
	mgr, _, sessions := feastedAtTheKitchen(t)
	delete(sessions.byID, "sess")

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{Character: "alice", HitPointMethod: session.HitPointsAverage})
	require.NoError(t, err, "a gone run is no world, not a refusal")
	require.Equal(t, 8, out.Gained.HitPointGain)
}
