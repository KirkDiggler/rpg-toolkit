// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_playon_test.go is Base game S18b (rpg-project#1638; ruling 33 on
// rpg-project#851): a guard's roll waits under his cup, and any seated player
// may send the nudge that plays the table on.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// playOn is the nudge as the wire's kind names it.
const playOn = session.TableMoveKind("play_on")

// aDealtTable seats alice and bob and has alice deal, so a guard's roll is
// under his cup and the table waits for the nudge.
func aDealtTable(t *testing.T) *tableScene {
	t.Helper()
	s := newTableScene(t)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)

	return s
}

func (s *tableScene) rawMoveOK(member string, kind session.TableMoveKind, picks ...int) *session.TableMoveOutput {
	s.t.Helper()
	out, err := s.rawMove(member, kind, picks...)
	require.NoError(s.t, err)

	return out
}

// guardKept is whether the record holds a guard's kept step.
func guardKept(t *testing.T, s *tableScene) bool {
	t.Helper()
	for _, step := range recordSteps(t, s) {
		if step.Kind == tableplay.StepKept && step.Seat == "guard-1" {
			return true
		}
	}

	return false
}

func TestAnySeatedMemberCanPlayTheTableOn(t *testing.T) {
	for _, nudger := range []string{"alice", "bob"} {
		t.Run(nudger, func(t *testing.T) {
			s := aDealtTable(t)
			require.False(t, guardKept(t, s), "positive first: the guard's go waits under his cup after the deal")
			offered := false
			for _, move := range s.viewFor(nudger).Offered {
				offered = offered || move.Name == string(playOn)
			}
			require.True(t, offered, "the table offers the nudge to a seated player while a guard waits")

			s.rawMoveOK(nudger, playOn)

			require.True(t, guardKept(t, s), "the nudge plays the guard's go on")
		})
	}
}

func TestASpectatorCannotPlayOn(t *testing.T) {
	s := cheatSite(t, cheatTable)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	before := asJSON(t, s.sitting())

	_, err := s.rawMove("carol", playOn)

	require.ErrorIs(t, err, session.ErrNotAtTable)
	require.Contains(t, err.Error(), "You are not sitting at this table. Sit down first.")
	require.Equal(t, before, asJSON(t, s.sitting()), "a refused nudge changes nothing")
}

// aBeatTable is the small site with a three second beat, alice and bob seated
// and alice's deal made: guard-1's roll is under his cup at the scene's time.
func aBeatTable(t *testing.T) *tableScene {
	t.Helper()
	s, err := launchTableScene(t, 100, beatWins, beatLine)
	require.NoError(t, err)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)

	return s
}

// requireNothingDue sends the nudge and says it answered the table as it was:
// no error, no step, no draw, nothing paid, nothing saved.
func (s *tableScene) requireNothingDue(member, why string) {
	s.t.Helper()
	before, records := s.frozen(), recordLen(s.t, s)
	s.dice.mark()
	out, err := s.rawMove(member, playOn)
	require.NoError(s.t, err, "nothing due is no refusal: %s", why)
	require.Empty(s.t, s.dice.log, "no die is drawn: %s", why)
	require.Equal(s.t, records, recordLen(s.t, s), "no step is told: %s", why)
	s.requireHeld(before, why)
	require.Equal(s.t, s.viewFor(member), out.Table, "the answer is the table as the nudger sees it: %s", why)
}

func TestPlayOnWithNothingDueAnswersTheTableUnchanged(t *testing.T) {
	t.Run("before any hand", func(t *testing.T) {
		s := newTableScene(t)
		s.rawMoveOK("alice", session.TableMoveSit)
		s.rawMoveOK("bob", session.TableMoveSit)
		s.requireNothingDue("alice", "no hand is open")
	})
	t.Run("a player's go", func(t *testing.T) {
		s := aDealtTable(t)
		s.playTheTableOn()
		offered := s.viewFor("alice").Offered
		require.NotContains(t, movesOfOffered(offered), string(playOn), "positive first: no guard waits, so nothing is offered")
		s.requireNothingDue("bob", "it is alice's go")
	})
	t.Run("before the wait has ended", func(t *testing.T) {
		s := aBeatTable(t)
		nudge := offeredPlayOn(t, s, "alice")
		require.True(t, nudge.NotBefore.After(s.now), "positive first: the wait is not over at the time of the deal")
		s.requireNothingDue("bob", "the guard's wait has not ended")
		s.now = nudge.NotBefore
		s.rawMoveOK("bob", playOn)
		require.True(t, guardKept(t, s), "and at the end of the wait the same nudge plays him on")
	})
	t.Run("two in a row", func(t *testing.T) {
		s := aBeatTable(t)
		s.now = offeredPlayOn(t, s, "alice").NotBefore
		s.rawMoveOK("alice", playOn)
		s.rawMoveOK("bob", playOn)
		s.requireNothingDue("alice", "the second nudge of a pair")
	})
}

// movesOfOffered is the names of a list of offered moves.
func movesOfOffered(moves []tableplay.OfferedMove) []string {
	names := make([]string, 0, len(moves))
	for _, move := range moves {
		names = append(names, move.Name)
	}

	return names
}

// offeredPlayOn is the nudge as the table offers it to a member now.
func offeredPlayOn(t *testing.T, s *tableScene, member string) tableplay.OfferedMove {
	t.Helper()
	for _, move := range s.viewFor(member).Offered {
		if move.Name == string(playOn) {
			return move
		}
	}
	require.Fail(t, "the nudge is not offered", member)

	return tableplay.OfferedMove{}
}
