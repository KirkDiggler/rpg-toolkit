// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestACheckAnswerSpendingASheetlessMonstersDieIsRefusedNamingIt: the
// check door names nobody as not handed in. No verb reaches it with a
// sheetless monster seated (Afford and Speak refuse the monster at sight
// first; see reach_dropped_test.go), so it is called here on the verb's
// scope as the answer path calls it. Alice holds a Guidance die the ogre
// gave, and the ogre's stat block is gone. Her check poses the die; the
// answer takes it, so her copy ends and its giver must be told; the ogre
// was not handed in, so the resume is refused as the run's broken
// invariant, naming the ogre, and no reach is dropped or logged.
func TestACheckAnswerSpendingASheetlessMonstersDieIsRefusedNamingIt(t *testing.T) {
	var logged bytes.Buffer
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	characters := &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	dice := &scriptedDice{rolls: []int{10, 12, 4}}
	mgr, err := NewManager(&Config{Record: DiscardRecord{}, Acts: Told(&stabilizationStream{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: dice, TurnDriver: Pass{}, Sessions: sessions, Encounters: encounters, Characters: characters,
		Logger: slog.New(slog.NewJSONHandler(&logged, nil)),
	})
	require.NoError(t, err)
	launchScene(t, mgr, scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party:    []sceneSeat{seatAt("alice", 1, 0), seatAt("bob", 1, 3)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 5, 3)},
	})
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")
	guided := givenStatuses([]classes.StatusRef{{ID: refs.Conditions.Guided().ID, With: map[string]any{status.GiverHole: "ogre"}}})[0]
	guided.Link = "guide-1"
	characters.byID["alice"].Statuses = append(characters.byID["alice"].Statuses, guided)

	scope, err := mgr.openForChangeBy(context.Background(), "speak", "sess", "alice")
	require.NoError(t, err)
	require.NoError(t, mgr.stageCheck(context.Background(), scope, "checker", "alice"))
	scope.data.NPCs = nil // the stat block goes; the roster row stays
	dice.rolls, dice.next = []int{10, 10, 10, 10}, 0
	outcome, err := mgr.resolveStagedCheckPoseable(scope, "alice", []encounter.CheckApproach{{Ability: "persuasion", DC: 12}})
	require.NoError(t, err)
	require.NotNil(t, outcome.Posed, "positive first: the check poses the Guidance die")
	logged.Reset()

	err = mgr.landCheck(context.Background(), scope,
		pendingWindow{Kind: outcome.Posed.Kind, Audience: "alice", Pause: *outcome.Posed},
		resolution.Take(""), encounter.RollWindowTaken, declineRest)

	require.ErrorIs(t, err, ErrInvalidSession, "a holder the check must reach was not handed in")
	require.Contains(t, err.Error(), "holders not handed in: ogre", "the giver is named")
	require.Empty(t, logged.String(), "no reach is dropped at the check door")
}
