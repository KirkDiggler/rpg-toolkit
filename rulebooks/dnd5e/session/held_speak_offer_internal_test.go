// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

// This isolates the real Speak menu from the unrelated Attack and Cast rows
// of Afford, which separately require the participants' conditions to load.
func TestSpeakMenuKeepsListenerWhenOnlyTheHoldHintFails(t *testing.T) {
	ctx := context.Background()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	mgr, err := NewManager(&Config{
		Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: &scriptedDice{}, TurnDriver: Pass{},
		Sessions: sessions, Encounters: &strikeEncounters{byID: map[string]*encounter.EncounterData{}},
		Characters: &strikeCharacters{byID: map[string]*character.Data{"alice": strikeFixtureFighter("alice")}},
	})
	require.NoError(t, err)
	cook := monsterAt("cook", "dnd5e:monsters:brown-bear", 2, 1)
	cook.Faction = "kitchen"
	cook.Options = []encounter.Option{{ID: "chat", Say: "Hello."}}
	launchScene(t, mgr, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)},
			Factions: []encounter.FactionInput{{ID: "kitchen"}}, Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral,
			}}},
		Party: []sceneSeat{seatAt("alice", 1, 1)}, Monsters: []dungeonspec.MonsterPlacement{cook},
	})
	// LEGACY SUBJECT: the hint's conditions loader. The mint writes no
	// condition blob, so the cook is given one here, as a sheet from before
	// the flip held it; the test goes with that loader.
	reaction, err := conditions.NewOpportunityAttackCondition("cook").ToJSON()
	require.NoError(t, err)
	sessions.byID["sess"].NPCs[0].Conditions = append(sessions.byID["sess"].NPCs[0].Conditions, reaction)
	line := &SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "chat"}
	_, err = mgr.Speak(ctx, line)
	require.NoError(t, err)
	menuTargets := func() []targetPreflight {
		t.Helper()
		data, err := mgr.loadSessionData(ctx, "sess")
		require.NoError(t, err)
		enc, err := mgr.loadWorld(ctx, data)
		require.NoError(t, err)
		game, err := mgr.statusesGame(ctx, data)
		require.NoError(t, err)
		menu, err := mgr.readSpeakMenu(ctx, enc, data, "alice", nil, game)
		require.NoError(t, err)
		require.Len(t, menu.lines, 1, "the same creature line is offered")
		return menu.targets
	}
	require.Equal(t, []targetPreflight{{member: "cook", available: true}}, menuTargets())
	stored := sessions.byID["sess"]
	require.Len(t, stored.NPCs, 1)
	require.NotEmpty(t, stored.NPCs[0].Conditions, "the hint really reads a stored condition")
	// Fail only the session's held-facts loader. A missing sheet or a blob
	// that cannot attach would fail an independent, required read earlier.
	originalLoad := loadMonsterForSheet
	t.Cleanup(func() { loadMonsterForSheet = originalLoad })
	unreadable := errors.New("test: held conditions cannot be read")
	loadMonsterForSheet = func(ctx context.Context, record *monster.Data) (*monster.Monster, error) {
		if record.ID == "cook" {
			return nil, unreadable
		}
		return originalLoad(ctx, record)
	}
	require.Equal(t, []targetPreflight{{member: "cook", available: true}}, menuTargets())
	_, err = mgr.Speak(ctx, line)
	require.ErrorContains(t, err, `monster "cook"`)
	require.ErrorIs(t, err, unreadable, "the real door still reads the condition")
}

func TestHeldBareEncounterSentinelsTranslate(t *testing.T) {
	for _, tc := range []struct{ inner, outer error }{
		{encounter.ErrCannotAct, ErrCannotAct},
		{encounter.ErrCannotSpeak, ErrCannotSpeak},
		{encounter.ErrCannotAnswer, ErrCannotAnswer},
	} {
		t.Run(tc.outer.Error(), func(t *testing.T) {
			got := translate(fmt.Errorf("door: %w", tc.inner))
			require.ErrorIs(t, got, tc.outer)
			require.NotErrorIs(t, got, tc.inner)
		})
	}
}

func TestHeldRefusalSentencesJoinNames(t *testing.T) {
	for _, tc := range []struct {
		name               string
		holds              []string
		act, speak, answer string
	}{
		{"none", nil, "You cannot act.", "You cannot speak.", "They cannot answer."},
		{"one", []string{"Asleep"}, "You are Asleep; you cannot act.", "You are Asleep; you cannot speak.", "They are Asleep; they cannot answer."},
		{"two", []string{"Asleep", "Held"}, "You are Asleep and Held; you cannot act.", "You are Asleep and Held; you cannot speak.", "They are Asleep and Held; they cannot answer."},
		{"three", []string{"Asleep", "Held", "Stunned"}, "You are Asleep, Held and Stunned; you cannot act.", "You are Asleep, Held and Stunned; you cannot speak.", "They are Asleep, Held and Stunned; they cannot answer."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.EqualError(t, &CannotActError{HeldBy: tc.holds}, tc.act)
			require.EqualError(t, &CannotSpeakError{HeldBy: tc.holds}, tc.speak)
			require.EqualError(t, &CannotAnswerError{HeldBy: tc.holds}, tc.answer)
		})
	}
}

func TestCapacityShortfallShowsTheFirstKeyInStableOrder(t *testing.T) {
	sheet, err := character.Load(context.Background(), dwarfCharacterRecord("alice", 10))
	require.NoError(t, err)
	profile := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{
		combat.CapacityMovement: 5, combat.CapacityAttack: 1,
	}}
	for range 128 {
		why := shortfallForPay(sheet, profile, nil)
		require.Equal(t, "attack: 1 needed, 0 left", why.Text)
	}
}

func TestHeldFactsMemoDoesNotAliasActOrSpeakLists(t *testing.T) {
	memo := newSheetFactsMemo(nil)
	fresh := func(encounter.MemberID) (encounter.SheetFacts, error) {
		return encounter.SheetFacts{CannotAct: []string{"Asleep"}, CannotSpeak: []string{"Silenced"}}, nil
	}
	first, err := memo.read("alice", fresh)
	require.NoError(t, err)
	first.CannotAct[0], first.CannotSpeak[0] = "changed act", "changed speech"
	shouldNotRead := func(encounter.MemberID) (encounter.SheetFacts, error) {
		return encounter.SheetFacts{}, fmt.Errorf("memo missed")
	}
	for range 2 {
		cached, err := memo.read("alice", shouldNotRead)
		require.NoError(t, err)
		require.Equal(t, []string{"Asleep"}, cached.CannotAct)
		require.Equal(t, []string{"Silenced"}, cached.CannotSpeak)
		cached.CannotAct[0], cached.CannotSpeak[0] = "changed act again", "changed speech again"
	}
}
