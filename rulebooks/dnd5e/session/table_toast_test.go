// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE TOAST SCENE (rpg-project#1666, S23d). The second built-in game, liar's
// toast, played whole through Manager.TableMove with two guards dealt in. Every
// word and number is a PLACEHOLDER OF OURS: the moves `drink` and `bluff`, the
// status `tipsy`, the bar of 12.
const toastBluff = "bluff" // (placeholder)

func offeredNames(t *testing.T, s *tableScene, member string) []string {
	t.Helper()
	var names []string
	for _, m := range s.viewFor(member).Offered {
		if m.Name == contestMove || m.Name == toastBluff {
			names = append(names, m.Name)
		}
	}

	return names
}

func TestLiarsToastPlaysWholeThroughTheSessionWithNoNewWireOrScreen(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{bob: true, guards: true, mark: true, toast: true})
	require.Equal(t, coinOfTheRun, s.tableCoins(), "positive first: the run holds its coin, stakes in the pot")

	// TWO PLAY OFFERS ON ONE GO, each sent as the one generic verb "play", by name.
	require.Equal(t, []string{contestMove, toastBluff}, offeredNames(t, s, "alice"), "drink and bluff, in that order")
	require.Equal(t, map[string]string{contestMove: "play", toastBluff: "play"}, pick(sendsOf(t, s, "alice"), contestMove, toastBluff),
		"no new verb, wire word or screen: both are sent as play, by name")

	// ROUND ONE: alice bluffs and passes; bob, then both guards, drink and pass.
	_, err := s.play("alice", toastBluff, 15)
	require.NoError(t, err)
	require.Equal(t, coinOfTheRun, s.tableCoins())
	require.Equal(t, []string{contestMove, toastBluff}, offeredNames(t, s, "bob"), "positive first: bob, who has not bluffed, is offered both on his go")
	s.reload()
	require.Equal(t, []string{contestMove, toastBluff}, offeredNames(t, s, "bob"), "and after a reload")
	_, err = s.play("bob", contestMove, 15, 15, 15)
	require.NoError(t, err)
	require.Equal(t, coinOfTheRun, s.tableCoins())
	require.Equal(t, []string{contestMove}, offeredNames(t, s, "alice"), "alice's bluff is used: gone from her next go")
	s.reload()
	require.Equal(t, []string{contestMove}, offeredNames(t, s, "alice"), "gone after a reload too")
	for _, seat := range []string{"guard-1", "guard-2"} {
		for _, step := range recordStepsOf(t, s, tableplay.StepSaved) {
			if step.Seat == seat {
				require.Equal(t, contestMove, step.Move, "a guard makes the first move the game lists")
			}
		}
	}

	// ROUND TWO: alice drinks and passes; bob bluffs, and he and both guards fail.
	_, err = s.play("alice", contestMove, 15)
	require.NoError(t, err)
	_, err = s.play("bob", toastBluff, 1, 1, 1)
	require.NoError(t, err)
	require.Nil(t, mustView(t, s.sitting()).Hand, "alice is the last in: the hand is over")
	require.Equal(t, coinOfTheRun, s.tableCoins(), "coin conserved to the copper")
	require.Equal(t, map[string]int{"alice": 100 - 20 + 80, "bob": 80, "carol": 100}, s.coinsOf(), "alice took the kitty")

	// A FAILED SAVE OF EITHER MOVE GIVES THE STATUS ONCE.
	require.Equal(t, 1, s.holdsStatus("bob", "Tipsy"), "bob's failed bluff gave it once")
	require.True(t, s.guardHolds("guard-1", markStatus))
	require.True(t, s.guardHolds("guard-2", markStatus))
	require.Equal(t, 0, s.holdsStatus("alice", "Tipsy"), "alice failed nothing")
	require.Empty(t, recordStepsOf(t, s, tableplay.StepNothingApplied), "and no seat was given it a second time")
	s.reload()
	require.Equal(t, 1, s.holdsStatus("bob", "Tipsy"), "it survives a reload")

	// THE NEXT HAND: the bluff is back.
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	view := mustView(t, s.sitting())
	require.NotNil(t, view.Hand)
	active := string(view.Hand.Active)
	require.Equal(t, []string{contestMove, toastBluff}, offeredNames(t, s, active), "the next hand offers bluff again to whoever goes")
	require.Equal(t, coinOfTheRun, s.tableCoins())
}

// pick is the named entries of a map.
func pick(all map[string]string, names ...string) map[string]string {
	out := map[string]string{}
	for _, n := range names {
		out[n] = all[n]
	}

	return out
}
