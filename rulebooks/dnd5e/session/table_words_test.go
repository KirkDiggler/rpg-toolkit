// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_words_test.go is rpg-project#1504 through the verb: the refusals a
// player meets at a real table arrive as the sentinel's own words and then a
// sentence they can read, naming no package and no member.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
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
		"table move: the stake is not covered: You cannot cover the stake of 2 silver, so you cannot be dealt in.")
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

	s.move("alice", session.TableMoveRoll)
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
	refusedWith(t, move("far-table", session.TableMoveSit), session.ErrOutOfRange,
		"table move: target out of range: You are too far from the table's guards to sit down.")
}
