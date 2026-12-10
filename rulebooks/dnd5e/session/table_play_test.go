// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_play_test.go is rpg-project#1648 (S19f): a game's move is made BY ITS
// OFFERED NAME through Manager.TableMove, the one generic kind "play". The names
// here are ours (placeholders).

// play is a seat's move of the game by name, through the production entry, the
// dice handing the faces scripted.
func (s *tableScene) play(member, move string, faces ...int) (*session.TableMoveOutput, error) {
	s.script(faces...)

	return s.playOn(context.Background(), member, move)
}

// playOn is play on the context given.
func (s *tableScene) playOn(ctx context.Context, member, move string) (*session.TableMoveOutput, error) {
	return s.mgr.TableMove(ctx, &session.TableMoveInput{
		Session: "sess", Member: member, Table: messHall, Kind: session.TableMovePlay, Move: move, At: s.now,
	})
}

// sendsOf is the names of the moves a member is offered at the table now, with
// the verb each is sent as.
func sendsOf(t *testing.T, s *tableScene, member string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, move := range s.viewFor(member).Offered {
		out[move.Name] = move.Sends
	}

	return out
}

func TestASeatedPlayerMakesTheGamesMoveByName(t *testing.T) {
	s := newContestScene(t)
	require.Equal(t, "play", sendsOf(t, s, "alice")[contestMove], "positive first: the game's move is offered, sent as play")

	s.dice.mark()
	_, err := s.play("alice", contestMove, 14)
	require.NoError(t, err)
	require.Equal(t, []int{14}, s.dice.log, "one d20 for the save")
	saved := stepsOfKind(tableActs(t, s.mgr, "bob"), tableplay.StepSaved)
	require.Len(t, saved, 1, "the table sees the save")
	require.Equal(t, contestMove, saved[0].Move)
}

func TestPlayOfAMoveNotOfferedIsRefusedInWords(t *testing.T) {
	s := newContestScene(t)
	before := s.frozen()
	for _, refused := range []struct {
		name, member, move string
		is                 error
		words              string
	}{
		{"off turn", "bob", contestMove, session.ErrBadTableMove, "not a move you can make"},
		{"not seated", "carol", contestMove, session.ErrNotAtTable, "not sitting at this table"},
		{"a name the game does not have", "alice", "quaff (placeholder)", session.ErrBadTableMove, "not a move you can make"},
		{"a dice move's name", "alice", "roll", session.ErrBadTableMove, "not a move you can make"},
		{"a table move's name", "alice", "deal", session.ErrBadTableMove, "not a move you can make"},
	} {
		t.Run(refused.name, func(t *testing.T) {
			s.dice.mark()
			_, err := s.play(refused.member, refused.move, 15)
			require.ErrorIs(t, err, refused.is)
			require.ErrorContains(t, err, refused.words, "refused by its reason")
			require.Empty(t, s.dice.log, "nothing was rolled")
			s.requireHeld(before, refused.name)
		})
	}

	_, err := s.play("alice", contestMove, 15)
	require.NoError(t, err, "on a fresh request the same move is made by the one whose go it is")
	_, err = s.play("alice", contestMove, 15)
	require.ErrorIs(t, err, session.ErrBadTableMove, "and made again out of turn, it is refused")
}

func TestAMoveNameOnAnyOtherKindIsRefused(t *testing.T) {
	s := newContestScene(t)
	before := s.frozen()
	_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: messHall, Kind: session.TableMoveLeave, Move: contestMove, At: s.now,
	})
	require.ErrorIs(t, err, session.ErrBadTableMove)
	s.requireHeld(before, "a move name sent with a kind that takes none")
	_, err = s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: messHall, Kind: session.TableMovePlay, At: s.now,
	})
	require.ErrorIs(t, err, session.ErrBadTableMove, "and a play with no name is no move")
}

func TestAClientCancelAfterTheLockDoesNotCancelThePlay(t *testing.T) {
	s := newContestScene(t)
	s.honorContext()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.dice.onRoll = cancel // the client's context ends as the save is rolled
	s.dice.mark()
	s.script(3)

	_, err := s.playOn(ctx, "alice", contestMove)
	require.NoError(t, err, "past the lock the move commits")
	require.Equal(t, []int{3}, s.dice.log)
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "and the status is given")

	_, err = s.play("alice", contestMove, 15)
	require.Error(t, err)
	require.Equal(t, []int{3}, s.dice.log, "a retry rolls nothing")
}

// THE REVIEWER'S DEADLINE PROBE (rpg-toolkit#2897): a verb that gives a status
// runs longer than one that does not, so a client deadline placed between the two
// would turn failures into no-ops. The deadline cannot reach a move past its lock.
func TestAClientDeadlineBetweenAPassAndAFailureChangesNothing(t *testing.T) {
	for _, face := range []int{3, 20} { // a failure (gives the status) and a pass
		s := newContestScene(t)
		s.honorContext()
		deadline := 40 * time.Millisecond
		ctx, cancel := context.WithTimeout(context.Background(), deadline)
		s.dice.onRoll = func() { time.Sleep(2 * deadline) } // the deadline passes during the save
		s.dice.mark()
		s.script(face)

		_, err := s.playOn(ctx, "alice", contestMove)
		cancel()
		require.NoError(t, err, "face %d: the client's deadline did not reach the move", face)
		require.Equal(t, []int{face}, s.dice.log)
		want := 0
		if face == 3 {
			want = 1
		}
		require.Equal(t, want, s.holdsStatus("alice", "Drunk"), "face %d: the outcome is the roll's, whatever the deadline", face)
	}
}
