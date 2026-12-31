// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// refused_rider_driven_test.go is a driven monster whose strike carries a
// rider its target cannot hold (rpg-project#2072, resolution's
// courier.riderNotHeld): the blow lands, the rider is not given, the target
// is told so once, and the fighter's EndTurn passes the monster's turn and
// hands it back. Before resolution told such a rider, the strike failed its
// whole resolution with ErrGivingRefused, every retry drove the same strike,
// and the fight could never pass that turn.

// unholdableBite makes the wolf's bite give, with no save, a status a
// fighter cannot hold: Unarmored Movement reads a monk level she lacks
// (test-only; no rulebook monster carries it).
func unholdableBite(t *testing.T, sessions *fakeSessions, wolf string) {
	t.Helper()
	for i := range sessions.byID["sess"].NPCs {
		npc := &sessions.byID["sess"].NPCs[i]
		if npc.ID != wolf {
			continue
		}
		for j := range npc.Actions {
			if attack := npc.Actions[j].Attack; attack != nil && len(attack.OnHitStatuses) > 0 {
				attack.OnHitStatuses = []combatActions.StatusGiving{{ID: refs.Statuses.UnarmoredMovement().ID}}
				attack.OnHitSave = nil
				return
			}
		}
	}
	require.Fail(t, "no wolf bite to change on "+wolf)
}

// TestADrivenStrikesRiderItsTargetCannotHoldIsToldAndTheTurnPasses:
// the control first, the plain bite, whose turn passes; then the bite
// giving what she cannot hold, whose turn passes too, her hit points fall
// by the same blow, she holds no Unarmored Movement, and she is shown the
// refusal once, named by the status's title.
func TestADrivenStrikesRiderItsTargetCannotHoldIsToldAndTheTurnPasses(t *testing.T) {
	for _, unholdable := range []bool{false, true} {
		stream := &fakeStream{}
		sessions := newFakeSessions()
		characters := newFakeCharacters(armedFighter("fighter"))
		mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(stream),
			Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
			Dice: testDice{}, TurnDriver: session.Driver(),
			Sessions: sessions, Encounters: newFakeEncounters(), Characters: characters,
		})
		require.NoError(t, err)
		spawned := launchScene(t, mgr, tombWith(8, 4, monsterAt("wolf-1", refs.Monsters.Wolf().String(), 1, 0)))
		require.NotEmpty(t, spawned.Formed, "precondition: the wolf beside her starts the fight")
		if unholdable {
			unholdableBite(t, sessions, "wolf-1")
		}
		stream.published = nil
		before := characters.byID["fighter"].HitPoints

		_, err = mgr.EndTurn(context.Background(), &session.EndTurnInput{
			Session: "sess", Member: "fighter", DeclarationID: currentEndTurnID(t, mgr, "sess", "fighter"),
		})

		require.NoError(t, err, "unholdable=%v: the wolf's turn passes", unholdable)
		require.Less(t, characters.byID["fighter"].HitPoints, before, "unholdable=%v: the bite lands", unholdable)
		currentEndTurnID(t, mgr, "sess", "fighter") // her turn again: the row is offered
		_, held := status.Find(characters.byID["fighter"].Statuses, refs.Statuses.UnarmoredMovement().ID)
		require.False(t, held, "unholdable=%v: nothing she cannot hold is given", unholdable)

		var told []string
		for _, act := range stream.published {
			if show, ok := act.Body.(session.ShowAct); ok && strings.Contains(show.Words, "cannot be held") {
				require.Equal(t, "fighter", act.Recipient, "the refusal is told to its receiver alone")
				told = append(told, show.Words)
			}
		}
		if !unholdable {
			require.Empty(t, told, "control: nothing refused")
			continue
		}
		require.Len(t, told, 1, "told once")
		require.True(t, strings.HasPrefix(told[0], "Unarmored Movement: cannot be held: "),
			"named by the status's title: %q", told[0])
	}
}
