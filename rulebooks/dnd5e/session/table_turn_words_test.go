// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// table_turn_words_test.go is the review of rpg-toolkit#2882: two sentinels
// that a keep or a show and a turn all return read true for each, chosen by the
// move that was tried.

func TestATurnToADieThatIsNotThereIsToldSoInWords(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20})
	before := asJSON(t, s.sitting())

	_, err := s.turn("alice", 9, 5)
	refusedWith(t, err, session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: There is no such die under your cup.")
	require.Equal(t, before, asJSON(t, s.sitting()), "a refused turn changes nothing")
	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err, "positive first: the same turn to a die that is there goes through")

	// The keep that shares the sentinel still reads for a keep.
	k := newTableScene(t)
	k.script(handScript()...)
	k.move("alice", session.TableMoveSit)
	k.move("bob", session.TableMoveSit)
	k.move("alice", session.TableMoveDeal)
	k.rollAndShow("alice")
	_, err = k.rawMove("alice", session.TableMoveKeep, 9)
	refusedWith(t, err, session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: Those dice cannot be kept. Pick dice that are showing, each only once.")
}

func TestATurnWithNoRollUnderYourCupIsToldSoInWords(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20})

	_, err := s.turn("bob", 0, 5)
	refusedWith(t, err, session.ErrNoCup, "table move: no roll under the cup: You have no roll under your cup to turn.")
	_, err = s.rawMove("bob", session.TableMoveShow)
	refusedWith(t, err, session.ErrNoCup, "table move: no roll under the cup: You have no roll under the cup to show.")
	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err, "positive first: the seat with a roll under the cup turns")
}
