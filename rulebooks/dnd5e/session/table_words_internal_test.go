// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_words_internal_test.go pins rpg-project#1504: a refused table move is
// told in a sentence a player can read, after the sentinel's own words, with no
// package name and no member id.

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// innerRefusal is an inner error as tableplay words it, with a character id in it.
func innerRefusal(inner error) error { return fmt.Errorf("tableplay: %w: char_8f3a21", inner) }

func sittingStake(copper int, out ...string) tableplay.SittingData {
	return tableplay.SittingData{
		Settings:   tableplay.Settings{Stake: currency.FromCopper(copper)},
		SittingOut: out,
	}
}

// sittingLimited is a sitting whose game writes a turn limit.
func sittingLimited(limit int) tableplay.SittingData {
	data := sittingStake(20)
	data.Settings.Game.Cheats = []tableplay.Cheat{{Name: "palm", Kind: "turn", UsesPerHand: limit}}

	return data
}

// sittingSides is a sitting whose dice have the sides given.
func sittingSides(sides int) tableplay.SittingData {
	data := sittingStake(20)
	data.Settings.Game.Rules.Sides = sides

	return data
}

// refusals is every table refusal with the sentence a player reads.
var refusals = []struct {
	name     string
	inner    error
	sitting  tableplay.SittingData
	sentinel error
	sentence string
}{
	{"already seated", tableplay.ErrAlreadySeated, sittingStake(20), ErrAlreadyAtTable,
		"You are already sitting at this table."},
	{"not seated", tableplay.ErrNotSeated, sittingStake(20), ErrNotAtTable,
		"You are not sitting at this table. Sit down first."},
	{"guard seat", tableplay.ErrGuardSeat, sittingStake(20), ErrNotAtTable,
		"That seat belongs to a guard, not to you."},
	{"table full", tableplay.ErrTableFull, sittingStake(20), ErrTableFull,
		"Every seat at this table is taken."},
	{"hand open", tableplay.ErrHandOpen, sittingStake(20), ErrHandOpen,
		"A hand is being played, so a new one cannot be dealt until it ends."},
	{"no hand", tableplay.ErrNoHand, sittingStake(20), ErrNoHand,
		"No hand is being played. Someone must deal first."},
	{"not enough seats", tableplay.ErrNotEnoughSeats, sittingStake(20), ErrNotEnoughSeats,
		"A hand needs at least two players who can be dealt in."},
	{"already watching", tableplay.ErrAlreadyWatching, sittingStake(20), ErrAlreadyWatching,
		"You are already watching this hand."},
	{"turn limit of two", tableplay.ErrAlreadyTurned, sittingLimited(2), ErrAlreadyTurned,
		"You have turned 2 dice this hand, the most this table's game allows."},
	{"turn limit of one", tableplay.ErrAlreadyTurned, sittingLimited(1), ErrAlreadyTurned,
		"You have turned 1 die this hand, the most this table's game allows."},
	{"cheat not allowed", tableplay.ErrCheatNotAllowed, sittingStake(20), ErrCheatNotAllowed,
		"This table does not allow that."},
	{"barred", tableplay.ErrBarred, sittingStake(20), ErrBarred, "You are barred from this table."},
	{"table closed", tableplay.ErrTableClosed, sittingStake(20), ErrTableClosed, "This table is closed."},
	{"cannot cover, sitting out", tableplay.ErrCannotCover, sittingStake(20, "char_8f3a21"), ErrCannotCover,
		"You are sitting out of this hand, so you cannot deal it."},
	{"cannot cover, short", tableplay.ErrCannotCover, sittingStake(20), ErrCannotCover,
		"You are short of the 2 sp stake, so you cannot be dealt in."},
	{"not your turn", tableplay.ErrNotYourTurn, sittingStake(20), ErrNotYourTurn,
		"It is not your turn at this table."},
	{"not in the hand", tableplay.ErrNotInHand, sittingStake(20), ErrNotAtTable,
		"You were not dealt in to this hand, so you cannot do that."},
	{"the door refused a payment", tableplay.ErrCannotPay, sittingStake(20), ErrCannotPayAtTable,
		"You cannot pay for that."},
	{"a turn to a face no die has", tablegame.ErrBadFace, sittingSides(6), ErrBadTableMove,
		"No die has that face. Turn a die to a face from 1 to 6."},
	{"a turn to a face, the dice not known", tablegame.ErrBadFace, sittingStake(20), ErrBadTableMove,
		"No die has that face."},
	{"must roll", tablegame.ErrMustRoll, sittingStake(20), ErrBadTableMove,
		"You must roll your dice first."},
	{"must keep", tablegame.ErrMustKeep, sittingStake(20), ErrBadTableMove,
		"You must keep dice from your roll before you roll again."},
	{"bad pick", tablegame.ErrBadPick, sittingStake(20), ErrBadTableMove,
		"Those dice cannot be kept. Pick dice that are showing, each only once."},
	{"keep too few", tablegame.ErrKeepTooFew, sittingStake(20), ErrBadTableMove,
		"You must keep more dice than that."},
}

func TestEveryTableRefusalIsASentenceAPlayerCanRead(t *testing.T) {
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) {
			err := translateTable(innerRefusal(tc.inner), "char_8f3a21", tc.sitting)
			require.ErrorIs(t, err, tc.sentinel)
			require.Equal(t, tc.sentinel.Error()+": "+tc.sentence, err.Error())
			for _, leak := range []string{"tableplay", "tablegame", "char_"} {
				require.NotContains(t, err.Error(), leak)
			}
			require.False(t, errors.Is(err, tableplay.ErrNilInput), "no inner sentinel is reachable")
		})
	}
}

// TestAFailureThatIsNoPlayersRefusalKeepsItsCause: the default branch also
// takes a failing dice seam and a cancelled context, so the cause stays after
// the sentence and no inner sentinel is reachable through it.
func TestAFailureThatIsNoPlayersRefusalKeepsItsCause(t *testing.T) {
	cause := errors.New("the dice seam failed")
	for _, inner := range []error{tableplay.ErrBadSettings, cause} {
		err := translateTable(fmt.Errorf("tableplay: %w", inner), "char_8f3a21", sittingStake(20))
		require.ErrorIs(t, err, ErrInvalidSession)
		require.Contains(t, err.Error(), "This table is in a state it cannot be played from: ")
		require.Contains(t, err.Error(), inner.Error(), "the cause is not lost")
		require.NotErrorIs(t, err, inner, "and is not reachable")
	}
}

func TestCoinWordsReadAsCoins(t *testing.T) {
	require.Equal(t, "0 cp", coinWords(0))
	require.Equal(t, "2 sp", coinWords(20))
	require.Equal(t, "1 gp 2 sp 3 cp", coinWords(123))
	require.Equal(t, "12 gp 4 sp 7 cp", coinWords(1247), "platinum is folded into gold, as the wallet shows it")
	require.Equal(t, "1 ep", coinWords(50), "the wallet's own breakdown: five silver is one electrum")
	require.False(t, strings.Contains(coinWords(1247), "copper"), "a unit is never spelled out")
}

// TestTheFightSentencesAreWordedAndPlain is rpg-project#1617's two sentences,
// placeholders for the operator: each is plain, names no package, no member
// and no one who is fighting (a seat may not be in sight of him), and the
// refusal reaches a player under its own sentinel, never as a fault of the table.
func TestTheFightSentencesAreWordedAndPlain(t *testing.T) {
	err := fightAtTable()
	require.ErrorIs(t, err, ErrFightAtTable)
	require.NotErrorIs(t, err, ErrInvalidSession, "a player's refusal is not the host's fault")
	require.Equal(t, ErrFightAtTable.Error()+": No hand can be dealt while someone at the table is in a fight.", err.Error())
	require.Equal(t, "The hand was called off: someone at the table is in a fight.", wordsHandCalledOffByAFight)
	for _, words := range []string{err.Error(), wordsHandCalledOffByAFight} {
		for _, leak := range []string{"tableplay", "tablegame", "char_", "alice", "bob", "guard"} {
			require.NotContains(t, words, leak)
		}
	}
}
