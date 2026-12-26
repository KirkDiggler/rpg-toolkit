// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_checker_internal_test.go is tableplay's check seam over resolution
// (rpg-project#1524): a seat's skill roll, a standing roll re-made worse and a
// passive Perception, each through the session's own dice, for a character and
// for a guard.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// checkerScene is a run with two players and a guard, and the checker over it.
func checkerScene(t *testing.T) (*tableChecker, *scriptedDice, *SessionData) {
	t.Helper()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	characters := &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	dice := &scriptedDice{rolls: []int{10, 12, 4}}
	mgr, err := newTestManager(&Config{Record: DiscardRecord{}, Acts: Told(&stabilizationStream{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: dice, TurnDriver: Pass{}, Sessions: sessions, Encounters: encounters, Characters: characters,
	})
	require.NoError(t, err)
	launchScene(t, mgr, scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party:    []sceneSeat{seatAt("alice", 1, 0), seatAt("bob", 1, 3)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 5, 3)},
	})
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")
	scope, err := mgr.openForChangeBy(context.Background(), "table_move", "sess", "alice")
	require.NoError(t, err)
	dice.rolls, dice.next = nil, 0

	return &tableChecker{
		scope: scope, sheets: mgr.sheetsFor(scope), held: &pendingSheets{}, dice: &diceSeam{roller: dice},
	}, dice, scope.data
}

// totalWith is a seat's perception total for a d20 face.
func totalWith(t *testing.T, member string, face int) int {
	t.Helper()
	checker, dice, _ := checkerScene(t)
	dice.rolls = []int{face}
	score, err := checker.RollSkill(context.Background(), &skillAsk{Member: member, Skill: "perception"})
	require.NoError(t, err)
	require.Equal(t, 1, dice.next, "one d20, from the session's dice")

	return score.Total
}

func TestTheCheckerRollsAPlayersSkill(t *testing.T) {
	high, low := totalWith(t, "alice", 14), totalWith(t, "alice", 4)
	require.Equal(t, 10, high-low, "the total follows the die the session's roller handed out, with the same modifier")
}

func TestTheCheckerRollsAGuardsSkill(t *testing.T) {
	high, low := totalWith(t, "ogre", 14), totalWith(t, "ogre", 4)
	require.Equal(t, 10, high-low, "a guard rolls through its stat block, on the session's dice")
}

func TestTheCheckerReadsPassivePerception(t *testing.T) {
	checker, _, data := checkerScene(t)
	ctx := context.Background()
	guard, ok := npcSheet(data, "ogre")
	require.True(t, ok)
	passive, err := checker.Passive(ctx, "ogre")
	require.NoError(t, err)
	require.Equal(t, guard.Senses.PassivePerception, passive, "a guard holding nothing reads the number on its stat block")

	game, err := checker.scope.game()
	require.NoError(t, err)
	record, err := checker.held.load(ctx, checker.sheets, "table seat", "alice")
	require.NoError(t, err)
	want, _, err := characterSheetReads(ctx, "alice", record, game)
	require.NoError(t, err)
	got, err := checker.Passive(ctx, "alice")
	require.NoError(t, err)
	require.Equal(t, want, got, "a character's is its sheet's")
}

// TestTheCheckerPassesARealRefForTheTablesSituation: resolution refuses a
// source with no ref, and tableplay leaves the ref to the host.
func TestTheCheckerPassesARealRefForTheTablesSituation(t *testing.T) {
	checker, dice, _ := checkerScene(t)
	ctx := context.Background()
	dice.rolls = []int{12, 3}
	situation := tableplay.Situation{Name: "Watching and cheating at once", Entity: "alice"}

	imposed, err := checker.RollSkill(ctx, &skillAsk{Member: "alice", Skill: "perception", Imposed: []tableplay.Situation{situation}})
	require.NoError(t, err, "a roll at disadvantage carries the table's source")
	require.Contains(t, string(imposed.Roll), "dnd5e:rules:watching_and_cheating")

	dice.rolls, dice.next = []int{15, 6}, 0
	standing, err := checker.RollSkill(ctx, &skillAsk{Member: "alice", Skill: "perception"})
	require.NoError(t, err)
	worse, err := checker.Worsen(ctx, &worsenAsk{Score: *standing, Situation: situation})
	require.NoError(t, err, "a standing roll is re-made at disadvantage")
	require.LessOrEqual(t, worse.Total, standing.Total)
	require.Contains(t, string(worse.Roll), "dnd5e:rules:watching_and_cheating")
}
