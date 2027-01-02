// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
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

// leavingFight is a fight a raging barbarian is in, beside a fighter, against
// a skeleton: her turn began and her Rage spent its bonus action, so her
// stored sheet holds the fight's economy.
type leavingFight struct {
	mgr        *session.Manager
	characters *fakeCharacters
}

func newLeavingFight(t *testing.T, endings ...encounter.EndingInput) *leavingFight {
	t.Helper()
	characters := newFakeCharacters(armedFighter("fighter"), ragingBarbarian("barbarian", 2))
	rolls := 0
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: literalDeathSaveDice{face: 9, calls: &rolls}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)
	sc := tombWith(12, 6, skeletonAt("skel-1", 2, 0))
	sc.Party = append(sc.Party, seatAt("barbarian", 1, 0))
	sc.Endings = endings
	spawned := launchScene(t, mgr, sc)
	require.Len(t, spawned.Formed, 1, "precondition: the skeleton starts a fight with both")
	require.Equal(t, "barbarian", mgrTurn(t, mgr, "fighter").Active, "precondition: the barbarian acts first")
	_, err = mgr.Activate(context.Background(), &session.ActivateInput{Session: "sess", Member: "barbarian",
		DeclarationID: activationSelector(t, mgr, "barbarian", refs.Features.Rage().String())})
	require.NoError(t, err)
	require.NotNil(t, characters.byID["barbarian"].ActionEconomy,
		"precondition: her turn began and Rage spent its bonus action, so her stored sheet holds an economy")
	return &leavingFight{mgr: mgr, characters: characters}
}

// TestEveryDoorThatLeavesAFightClearsTheEconomy: every way a player leaves
// a fight leaves no economy on her stored sheet, through the one clearing
// every leaving door uses (exitCombatIfPlayer): the fight dissolved, her
// death taking her out of a fight that goes on, her exit from the run while
// the fight goes on, the run's end, and an ending closing the run. Otherwise the next fight she joins,
// in this run or the next, starts from the numbers this one left
// (rpg-project#2064, rpg-project#253). A stance turning so she is opposed to
// nobody leaves by the same settlement read as her death.
func TestEveryDoorThatLeavesAFightClearsTheEconomy(t *testing.T) {
	ctx := context.Background()
	doors := []struct {
		name    string
		endings []encounter.EndingInput
		leave   func(t *testing.T, f *leavingFight)
	}{
		{"the fight is dissolved", nil, func(t *testing.T, f *leavingFight) {
			_, err := f.mgr.Dissolve(ctx, &session.DissolveInput{Session: "sess", Member: "barbarian", Cause: session.ByDecision()})
			require.NoError(t, err)
			require.Equal(t, session.ClockWorld, mgrTurn(t, f.mgr, "fighter").Clock, "precondition: the fight is over")
		}},
		{"she dies out of a fight that goes on", nil, func(t *testing.T, f *leavingFight) {
			stored := f.characters.byID["barbarian"]
			stored.HitPoints = 0
			stored.DeathSaveState = &saves.DeathSaveState{Failures: 2}
			for range 4 {
				active := mgrTurn(t, f.mgr, "fighter").Active
				_, err := f.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: active,
					DeclarationID: currentEndTurnID(t, f.mgr, "sess", active)})
				require.NoError(t, err)
				if mgrTurn(t, f.mgr, "fighter").Active == "barbarian" {
					break
				}
			}
			save, err := f.mgr.DeathSave(ctx, &session.DeathSaveInput{Session: "sess", Member: "barbarian",
				DeclarationID: currentDeclaration(t, f.mgr, "sess", "barbarian", session.VerbDeathSave).ID})
			require.NoError(t, err)
			require.True(t, save.Dead, "precondition: the third failure kills her")
			require.Equal(t, session.ClockTurn, mgrTurn(t, f.mgr, "fighter").Clock, "precondition: the fight goes on")
		}},
		{"she exits the run while the fight goes on", nil, func(t *testing.T, f *leavingFight) {
			_, err := f.mgr.Exit(ctx, &session.ExitInput{Session: "sess", Member: "barbarian", At: time.Unix(1_800_000_000, 0)})
			require.NoError(t, err)
			require.Equal(t, session.ClockTurn, mgrTurn(t, f.mgr, "fighter").Clock, "precondition: the fight goes on")
		}},
		{"the run ends", nil, func(t *testing.T, f *leavingFight) {
			_, err := f.mgr.End(ctx, &session.EndInput{Session: "sess", Ending: session.EndingWithdrawn})
			require.NoError(t, err)
		}},
		{"an ending closes the run mid-fight", []encounter.EndingInput{{
			Key: "out", Trigger: encounter.TriggerReachedPosition{Position: spatial.Position{X: 1, Y: 1}, Member: "barbarian"},
		}}, func(t *testing.T, f *leavingFight) {
			_, err := f.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "barbarian",
				Path: []spatial.Position{hexCell(1, 1)}, DeclarationID: currentMoveID(t, f.mgr, "sess", "barbarian")})
			require.NoError(t, err)
			status, err := f.mgr.Status(ctx, &session.StatusInput{Session: "sess"})
			require.NoError(t, err)
			require.False(t, status.Open, "precondition: the ending closed the run")
		}},
	}
	for _, door := range doors {
		t.Run(door.name, func(t *testing.T) {
			f := newLeavingFight(t, door.endings...)
			door.leave(t, f)
			require.Nil(t, f.characters.byID["barbarian"].ActionEconomy,
				"a player who leaves a fight keeps no economy on the stored sheet")
		})
	}
}
