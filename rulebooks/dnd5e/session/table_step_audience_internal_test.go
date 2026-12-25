// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_step_audience_internal_test.go is rpg-project#1510 end to end: a table
// step a rulebook tells to one seat reaches that seat's acts and not her
// party friend's, though the party shares what each member sees. An internal
// test, because recording a narrowed step needs the verb's own scope, and no
// production verb names an audience yet.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func TestANarrowedTableStepReachesOnlyItsSeat(t *testing.T) {
	ctx := context.Background()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	characters := &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(&stabilizationStream{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{rolls: []int{10, 12}}, TurnDriver: Pass{},
		Sessions: sessions, Encounters: encounters, Characters: characters,
	})
	require.NoError(t, err)
	launchScene(t, mgr, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 0), seatAt("bob", 1, 3)},
	})
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")

	step := func(told ...encounter.MemberID) {
		data, err := json.Marshal(map[string]any{"kind": "sat", "seat": "bob", "view": map[string]any{}})
		require.NoError(t, err)
		scope, err := mgr.openForChangeBy(ctx, "table_move", "sess", "bob")
		require.NoError(t, err)
		_, err = scope.enc.RecordTrain(&encounter.RecordTrainInput{Units: []encounter.TrainUnit{{Outcome: &encounter.RecordInput{
			Kind: encounter.OutcomeTableStep, Actor: "bob",
			Table: &encounter.TableStepDetail{Table: "t", Step: "sat", Data: data, Told: told},
		}}}})
		require.NoError(t, err)
		scope.touched = true
		_, _, err = mgr.commit(ctx, scope)
		require.NoError(t, err)
	}
	tableActs := func(member string) int {
		out, err := mgr.Acts(ctx, &ActsInput{Session: "sess", Member: member})
		require.NoError(t, err)
		n := 0
		for _, act := range out.Acts {
			if _, ok := act.Body.(TableStepAct); ok {
				n++
			}
		}
		return n
	}

	step("bob")
	require.Equal(t, 1, tableActs("bob"), "the seat it was told to hears it")
	require.Zero(t, tableActs("alice"), "her party friend is not shown it through the dial")

	step() // told to no one named: every member, as today
	require.Equal(t, 2, tableActs("bob"))
	require.Equal(t, 1, tableActs("alice"), "a step told to everyone reaches her, and only that one")
}
