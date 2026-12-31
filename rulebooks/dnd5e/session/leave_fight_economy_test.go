// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// leave_fight_economy_test.go: A MEMBER WHO LEAVES A FIGHT THAT GOES ON
// KEEPS NO ECONOMY (rpg-project#2064, from rpg-toolkit#3238's review). The
// turn clock's economy belongs to the turn clock: whatever door moves a
// member off it — a participation transfer (here: dying out of a fight the
// others keep fighting), a stance settle that leaves somebody opposed to
// nobody — the stored sheet holds no economy afterwards, the way a fight that
// ends clears every member's (exitDissolvedCombatants). Otherwise the next
// fight that member joins starts from the numbers the last one left.

func TestAMemberWhoDiesOutOfAFightThatGoesOnKeepsNoEconomy(t *testing.T) {
	ctx := context.Background()
	characters := newFakeCharacters(armedFighter("fighter"), armedBarbarian("barbarian"))
	rolls := 0
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: literalDeathSaveDice{face: 9, calls: &rolls}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)
	sc := tombWith(12, 6, skeletonAt("skel-1", 2, 0))
	sc.Party = append(sc.Party, seatAt("barbarian", 1, 0))
	spawned := launchScene(t, mgr, sc)
	require.Len(t, spawned.Formed, 1, "precondition: the skeleton starts a fight with both")
	require.Equal(t, "barbarian", mgrTurn(t, mgr, "fighter").Active, "precondition: the barbarian acts first")

	// The barbarian falls with two failures already against her, during her
	// own turn; her next turn is the save that kills her.
	stored := characters.byID["barbarian"]
	stored.HitPoints = 0
	stored.DeathSaveState = &saves.DeathSaveState{Failures: 2}
	for range 4 {
		active := mgrTurn(t, mgr, "fighter").Active
		_, err := mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: active,
			DeclarationID: currentEndTurnID(t, mgr, "sess", active)})
		require.NoError(t, err)
		if mgrTurn(t, mgr, "fighter").Active == "barbarian" {
			break
		}
	}
	require.Equal(t, "barbarian", mgrTurn(t, mgr, "fighter").Active, "precondition: the round came back to her")
	require.NotNil(t, characters.byID["barbarian"].ActionEconomy,
		"precondition: her turn began, so her stored sheet holds an economy")

	save, err := mgr.DeathSave(ctx, &session.DeathSaveInput{Session: "sess", Member: "barbarian",
		DeclarationID: currentDeclaration(t, mgr, "sess", "barbarian", session.VerbDeathSave).ID})
	require.NoError(t, err)
	require.True(t, save.Dead, "precondition: the third failure kills her")

	turn := mgrTurn(t, mgr, "fighter")
	require.Equal(t, session.ClockTurn, turn.Clock, "precondition: the fight goes on for the fighter")
	require.NotContains(t, turn.Order, "barbarian", "precondition: the barbarian left its turn order")

	require.Nil(t, characters.byID["barbarian"].ActionEconomy,
		"a member who leaves a fight that goes on keeps no economy on the stored sheet")
}

func mgrTurn(t *testing.T, mgr *session.Manager, member string) *session.TurnOutput {
	t.Helper()
	turn, err := mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: member})
	require.NoError(t, err)
	return turn
}
