// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_limit_test.go is rpg-project#1530 at the session: how many dice a seat
// may turn in one hand is the game's to write, on its cheat. The limit is
// written on a test copy of the small site; no authored site writes one.

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestALimitOfTwoAllowsTwoTurnsAndRefusesTheThird(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20, 20}, withLimit(2)...)
	_, err := s.turn("alice", 0, 5)
	require.NoError(t, err, "the first turn is under the limit")
	_, err = s.turn("alice", 1, 5)
	require.NoError(t, err, "the second turn is at it")

	before := asJSON(t, s.sitting())
	s.dice.mark()
	_, err = s.turn("alice", 2, 5)
	refusedWith(t, err, session.ErrAlreadyTurned,
		"table move: already turned a die this hand: You have turned 2 dice this hand, the most this table's game allows.")
	require.Equal(t, before, asJSON(t, s.sitting()), "a refused turn changes nothing")
	require.Empty(t, s.dice.log, "and rolls nothing")
}

func TestNoLimitWrittenAllowsManyTurns(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20, 20, 20})
	for i := 0; i < 4; i++ {
		_, err := s.turn("alice", i%5, 5)
		require.NoError(t, err, "turn %d: nothing is written, so nothing refuses", i+1)
	}
}

// TestTurnsLeftIsOnMyOwnSeatOnly: with a limit written, the turner's own seat
// says how many turns are left, in her table read and in her move's return;
// then no other seat's view says it, in any read or act of any member.
func TestTurnsLeftIsOnMyOwnSeatOnly(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20}, withLimit(2)...)
	turned, err := s.turn("alice", 0, 5)
	require.NoError(t, err)

	ownLeft := func(view tableplay.View) int {
		seat := ownSeat(t, view, "alice")
		require.NotNil(t, seat.TurnsLeft, "a limit is written, so her own seat says how many are left")

		return *seat.TurnsLeft
	}
	require.Equal(t, 1, ownLeft(turned.Table), "her move's return")
	require.Equal(t, 1, ownLeft(everyViewOf(t, s, "alice")["the table read"].view), "her table read")

	for _, who := range []string{"alice", "bob", "carol"} {
		for where, shown := range everyViewOf(t, s, who) {
			noFlagOnAnotherSeat(t, shown.view, who, who+"'s "+where)
		}
	}
	for _, who := range []string{"bob", "carol"} {
		seat := ownSeat(t, everyViewOf(t, s, who)["the table read"].view, who)
		require.NotNil(t, seat.TurnsLeft, "%s's own seat says how many she has", who)
		require.Equal(t, 2, *seat.TurnsLeft, "and it is her own count, untouched by alice's turn")
	}
}

// TestASittingSavedWithTheOldTurnedListLoadsAndPlaysOn: a sitting stored
// mid-hand with the list of seats that had turned counts each as one turn.
func TestASittingSavedWithTheOldTurnedListLoadsAndPlaysOn(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20}, withLimit(2)...)
	_, err := s.turn("alice", 0, 5) // a real turn, so the game counts one
	require.NoError(t, err)
	saved := s.sitting()
	saved.Turned = []string{"alice"} // the old shape: no count
	saved.Turns = nil
	s.sess.byID["sess"].Tables[0] = saved

	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err, "one turn already counted, so a limit of two allows one more")
	s.dice.mark()
	_, err = s.turn("alice", 1, 5)
	refusedWith(t, err, session.ErrAlreadyTurned,
		"table move: already turned a die this hand: You have turned 2 dice this hand, the most this table's game allows.")
	require.Empty(t, s.dice.log)
}

// turnsHand is bob watching (a 20) and alice turning once for each cheat roll
// named, at a limit of three.
func turnsHand(t *testing.T, tableLines string, cheats []int, pairs ...string) *tableScene {
	t.Helper()
	d20s := append([]int{20}, cheats...)
	s := aHand(t, tableLines, d20s, append(withLimit(3), pairs...)...)
	_, err := s.watch("bob")
	require.NoError(t, err)
	for i := range cheats {
		_, err = s.turn("alice", i, 5)
		require.NoError(t, err, "turn %d", i+1)
	}
	_, err = s.rawMove("alice", session.TableMoveShow)
	require.NoError(t, err)

	return s
}

// received is what a member is sent, as one line per act.
func received(t *testing.T, s *tableScene, member string) []string {
	t.Helper()
	var out []string
	for _, act := range actsOf(t, s.mgr, member, "").Acts {
		line := act.Verb + " " + fmt.Sprintf("%T", act.Body) + " " + act.Recipient
		if step, ok := act.Body.(session.TableStepAct); ok {
			line += " " + string(step.Step.Kind) + " " + step.Step.Seat
		}
		out = append(out, line)
	}

	return out
}

// TestASecondTurnLeavesNothingAnotherSeatCanSee extends
// TestNothingAnotherSeatCanSeeDiffersForATurn: one turn against two, with
// nobody beating either cheat roll, the other seats receive the same acts.
func TestASecondTurnLeavesNothingAnotherSeatCanSee(t *testing.T) {
	one := turnsHand(t, ownTable, []int{20}, siteKey, ownParty)
	two := turnsHand(t, ownTable, []int{20, 20}, siteKey, ownParty)
	require.Equal(t, 1, countKind(t, two, "alice", tableplay.StepTurned)-countKind(t, one, "alice", tableplay.StepTurned),
		"precondition: the second turn happened, and the turner holds it")
	for _, who := range []string{"bob", "carol"} {
		require.NotEmpty(t, received(t, one, who))
		require.Equal(t, received(t, one, who), received(t, two, who), "%s receives the same acts for one turn and for two", who)
	}
}

func countKind(t *testing.T, s *tableScene, member string, kind tableplay.StepKind) int {
	t.Helper()
	n := 0
	for _, k := range kindsOf(t, s, member) {
		if k == kind {
			n++
		}
	}

	return n
}

// TestTheTurnerCannotTellACatchOnTheSecondTurn extends
// TestTheTurnerCannotTellACatchAtEitherSetting: a catch on the second turn only
// against no catch at all. A reader that told the turner from her second turn
// on would fail it. Positive first: the spotter holds the second turn's catch.
func TestTheTurnerCannotTellACatchOnTheSecondTurn(t *testing.T) {
	for name, setting := range map[string]struct {
		table string
		pairs []string
	}{
		"default": {cheatTable, nil},
		"own":     {ownTable, []string{siteKey, ownParty}},
	} {
		t.Run(name, func(t *testing.T) {
			caught := turnsHand(t, setting.table, []int{nobodyBeatsIt, bobAloneBeatsIt}, setting.pairs...)
			uncaught := turnsHand(t, setting.table, []int{nobodyBeatsIt, nobodyBeatsIt}, setting.pairs...)
			require.Contains(t, kindsOf(t, caught, "bob"), tableplay.StepSpotted, "the spotter holds the second turn's catch")
			require.NotContains(t, kindsOf(t, uncaught, "bob"), tableplay.StepSpotted)

			read := func(s *tableScene) string {
				out := map[string]any{"acts": received(t, s, "alice")}
				tables, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
				require.NoError(t, err)
				out["read"] = tables

				return asJSON(t, out)
			}
			require.Equal(t, read(uncaught), read(caught), "the turner reads the same, caught on her second turn or not")
		})
	}
}
