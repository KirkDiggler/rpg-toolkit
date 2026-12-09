// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_words_test.go is rpg-project#1504 through the verb: the refusals a
// player meets at a real table arrive as the sentinel's own words and then a
// sentence they can read, naming no package and no member.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// refusedWith checks the message and that nothing in it is for a programmer.
func refusedWith(t *testing.T, err error, sentinel error, message string) {
	t.Helper()
	require.ErrorIs(t, err, sentinel)
	require.Equal(t, message, err.Error())
	for _, leak := range []string{"tableplay", "tablegame", "char_", "alice", "bob", "guard-"} {
		require.NotContains(t, err.Error(), leak)
	}
}

func TestAlreadyAtTableIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.move("alice", session.TableMoveSit)
	_, err := s.rawMove("alice", session.TableMoveSit)
	refusedWith(t, err, session.ErrAlreadyAtTable,
		"table move: already seated at this table: You are already sitting at this table.")
}

func TestNotAtTableIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	_, err := s.rawMove("alice", session.TableMoveRoll)
	refusedWith(t, err, session.ErrNotAtTable,
		"table move: not seated at this table: You are not sitting at this table. Sit down first.")
}

func TestNoHandIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.move("alice", session.TableMoveSit)
	_, err := s.rawMove("alice", session.TableMoveRoll)
	refusedWith(t, err, session.ErrNoHand,
		"table move: no hand is being played: No hand is being played. Someone must deal first.")
}

func TestHandOpenIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	_, err := s.rawMove("bob", session.TableMoveDeal)
	refusedWith(t, err, session.ErrHandOpen,
		"table move: a hand is already being played: A hand is being played, so a new one cannot be dealt until it ends.")
}

func TestNotYourTurnIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	_, err := s.rawMove("bob", session.TableMoveRoll)
	refusedWith(t, err, session.ErrNotYourTurn, "table move: not your turn: It is not your turn at this table.")
}

func TestSittingOutDealerIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	_, err := s.rawMove("alice", session.TableMoveSitOut)
	require.NoError(t, err)
	_, err = s.rawMove("alice", session.TableMoveDeal)
	refusedWith(t, err, session.ErrCannotCover,
		"table move: the stake is not covered: You are sitting out of this hand, so you cannot deal it.")
}

func TestAShortDealerIsToldTheStake(t *testing.T) {
	s, err := launchTableScene(t, 100)
	require.NoError(t, err)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	short := s.chars.byID["alice"]
	short.Wallet.Copper = 5
	_, err = s.rawMove("alice", session.TableMoveDeal)
	refusedWith(t, err, session.ErrCannotCover,
		"table move: the stake is not covered: You are 1 sp 5 cp short of the 2 sp stake, so you cannot be dealt in.")
}

func TestARollOutOfOrderIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	_, err := s.rawMove("alice", session.TableMoveKeep, 0)
	refusedWith(t, err, session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: You must roll your dice first.")

	s.rollAndShow("alice")
	_, err = s.rawMove("alice", session.TableMoveRoll)
	refusedWith(t, err, session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: You must keep dice from your roll before you roll again.")
	_, err = s.rawMove("alice", session.TableMoveKeep, 9)
	refusedWith(t, err, session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: Those dice cannot be kept. Pick dice that are showing, each only once.")
	_, err = s.rawMove("alice", session.TableMoveKeep)
	refusedWith(t, err, session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: You must keep more dice than that.")
}

func TestTheShapeRefusalsAreToldInWords(t *testing.T) {
	s := newTableScene(t)
	ctx := context.Background()
	move := func(table string, kind session.TableMoveKind, picks ...int) error {
		_, err := s.mgr.TableMove(ctx, &session.TableMoveInput{
			Session: "sess", Member: "alice", Table: table, Kind: kind, Picks: picks,
		})
		return err
	}
	refusedWith(t, move("", session.TableMoveSit), session.ErrNoTable,
		"table move: no such table: No table was named.")
	refusedWith(t, move("no-such-table", session.TableMoveSit), session.ErrNoTable,
		"table move: no such table: There is no such table in this run.")
	refusedWith(t, move(messHall, "dance"), session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: That is not a move a table accepts.")
	refusedWith(t, move(messHall, session.TableMoveSit, 1), session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: Dice can only be picked when keeping.")
	// The far table's guard is out of alice's sight, so the table is not there
	// for her: the refusal is an unknown id's, word for word (rpg-project#1544).
	// "Too far" is told to a member who sees a seat (TestSitNeedsSightOfASeatAndReach).
	refusedWith(t, move("far-table", session.TableMoveSit), session.ErrNoTable,
		"table move: no such table: There is no such table in this run.")
}

// ghostGuards seats only the named members as the table's guards, as the
// stored sitting says; a name no placed creature has is a guard no longer placed.
func ghostGuards(s *tableScene, members ...string) {
	seats := make([]tableplay.GuardSeat, 0, len(members))
	for _, member := range members {
		seats = append(seats, tableplay.GuardSeat{Member: member, Purse: currency.FromCopper(300)})
	}
	s.sess.byID["sess"].Tables[0].Settings.Seats = seats
}

// TestSitWithAGuardNoLongerPlacedIsAFaultNotARefusal: the reach check's
// non-range branch tells no id, keeps the cause after the sentence, and
// reaches no inner sentinel.
func TestSitWithAGuardNoLongerPlacedIsAFaultNotARefusal(t *testing.T) {
	s := newTableScene(t)
	ghostGuards(s, "ghost-guard")
	_, err := s.rawMove("alice", session.TableMoveSit)
	require.ErrorIs(t, err, session.ErrInvalidSession)
	require.Contains(t, err.Error(), "The table's guards cannot be reached right now: ")
	head, _, _ := strings.Cut(err.Error(), "right now: ")
	for _, id := range []string{"alice", "ghost-guard"} {
		require.NotContains(t, head, id, "the sentence names no one")
	}
	require.NotErrorIs(t, err, session.ErrBadPosition)
	require.NotErrorIs(t, err, session.ErrOutOfRange)
	for _, module := range innerSentinels {
		for name, inner := range module {
			require.NotErrorIs(t, err, inner, "a host can reach %s", name)
		}
	}
}

// TestTooFarIsToldEvenWhenAnotherGuardIsNotPlaced: one guard out of reach and
// another gone, in either order, is "too far", which a player can act on.
func TestTooFarIsToldEvenWhenAnotherGuardIsNotPlaced(t *testing.T) {
	for _, members := range [][]string{{"guard-far", "ghost-guard"}, {"ghost-guard", "guard-far"}} {
		s := newTableScene(t)
		ghostGuards(s, members...)
		_, err := s.rawMove("alice", session.TableMoveSit)
		refusedWith(t, err, session.ErrOutOfRange,
			"table move: target out of range: You are too far from the table's guards to sit down.")
	}
}

// aSecondHandWithBobToPlay is the scene after a settled hand and a second
// deal, alice having kept: bob is active, and the guard after him rolls when
// bob's turn ends or he leaves.
func aSecondHandWithBobToPlay(t *testing.T, s *tableScene) {
	t.Helper()
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	s.rollAndShow("alice")
	s.move("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
	s.rollAndShow("bob")
	s.move("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	s.script(6, 6, 6, 6, 6, 6, 6, 6, 6, 6)
	s.move("bob", session.TableMoveDeal)
	s.rollAndShow("alice")
	s.move("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
}

// requireTableFault checks a fault in taking a leaver off a table: the
// session's word, the cause, and no inner sentinel.
func requireTableFault(t *testing.T, err error, cause string) {
	t.Helper()
	require.ErrorIs(t, err, session.ErrInvalidSession)
	require.Contains(t, err.Error(), cause, "the cause is told")
	for _, module := range innerSentinels {
		for name, inner := range module {
			require.NotErrorIs(t, err, inner, "a host can reach %s", name)
		}
	}
}

// TestALeaverWhoCannotBeTakenOffATableIsAFault: bob leaving passes the turn to
// a guard, and the dice fail. Exit, End and a closed run each report it as the
// session's fault with its cause, not as a refusal in a player's words.
func TestALeaverWhoCannotBeTakenOffATableIsAFault(t *testing.T) {
	ctx := context.Background()
	cause := errors.New("the dice failed")

	t.Run("exit", func(t *testing.T) {
		s := newTableScene(t)
		aSecondHandWithBobToPlay(t, s)
		s.dice.broken = cause
		_, err := s.mgr.Exit(ctx, &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
		requireTableFault(t, err, cause.Error())
	})
	t.Run("end", func(t *testing.T) {
		s := newTableScene(t)
		aSecondHandWithBobToPlay(t, s)
		s.dice.broken = cause
		_, err := s.mgr.End(ctx, &session.EndInput{Session: "sess", Ending: session.EndingWithdrawn})
		requireTableFault(t, err, cause.Error())
	})
	t.Run("a closed run", func(t *testing.T) {
		s, exit := closingTableScene(t)
		aSecondHandWithBobToPlay(t, s)
		s.dice.broken = cause
		_, err := s.mgr.Move(ctx, &session.MoveInput{
			Session: "sess", Member: "alice", Path: []spatial.Position{exit},
		})
		requireTableFault(t, err, cause.Error())
	})
}
