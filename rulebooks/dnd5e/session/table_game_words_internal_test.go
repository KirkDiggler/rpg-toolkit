// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A sitting whose game names its things, and one that names none (the sentences a game
// with no words says are today's, exactly).
func sittingNaming(words map[string]tableplay.Forms) tableplay.SittingData {
	data := sittingLimited(2)
	data.Settings.Game.Words = words

	return data
}

var roundWords = map[string]tableplay.Forms{
	"pot": {One: "kitty"}, "hand": {One: "round", Many: "rounds", A: "a round"},
	"button": {One: "first pour"}, "turn": {One: "go"},
}

// EVERY SENTENCE of the design's toolkit list, with the contest's words and without.
func TestEveryTableSentenceThatNamesAThingReadsTheGamesWords(t *testing.T) {
	cases := []struct {
		name      string
		inner     error
		kind      TableMoveKind
		sitting   func(map[string]tableplay.Forms) tableplay.SittingData
		refused   doorRefusals
		old, want string
	}{
		{"hand open", tableplay.ErrHandOpen, "", sittingNaming, nil,
			"A hand is being played, so a new one cannot be dealt until it ends.", "A round is being played, so a new one cannot be dealt until it ends."},
		{"no hand", tableplay.ErrNoHand, "", sittingNaming, nil,
			"No hand is being played. Someone must deal first.", "No round is being played. Someone must deal first."},
		{"too few seats", tableplay.ErrNotEnoughSeats, "", sittingNaming, nil,
			"A hand needs at least two players who can be dealt in.", "A round needs at least two players who can be dealt in."},
		{"not in the hand", tableplay.ErrNotInHand, "", sittingNaming, nil,
			"You were not dealt in to this hand, so you cannot do that.", "You were not dealt in to this round, so you cannot do that."},
		{"already watching", tableplay.ErrAlreadyWatching, "", sittingNaming, nil,
			"You are already watching this hand.", "You are already watching this round."},
		{"not your turn", tableplay.ErrNotYourTurn, "", sittingNaming, nil,
			"It is not your turn at this table.", "It is not your go at this table."},
		{"turn limit", tableplay.ErrAlreadyTurned, "", sittingNaming, nil,
			"You have turned 2 dice this hand, the most this table's game allows.", "You have turned 2 dice this round, the most this table's game allows."},
		{"cannot cover, sitting out", tableplay.ErrCannotCover, "", func(w map[string]tableplay.Forms) tableplay.SittingData {
			d := sittingNaming(w)
			d.SittingOut = []string{"char_8f3a21"}

			return d
		}, nil, "You are sitting out of this hand, so you cannot deal it.", "You are sitting out of this round, so you cannot deal it."},
		{"someone cannot cover", tableplay.ErrCannotPay, "", sittingNaming, doorRefusals{"guard-a": {member: "guard-a", key: costStake, coin: true, needed: 20, held: 1}},
			"Someone at the table cannot cover the stake, so no hand is dealt.", "Someone at the table cannot cover the stake, so no round is dealt."},
		{"no use left", tableplay.ErrCannotPay, "", sittingNaming, doorRefusals{"char_8f3a21": {member: "char_8f3a21", key: "palm"}},
			"You have no palm left this hand.", "You have no palm left this round."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			read := func(words map[string]tableplay.Forms) string {
				err := translateTableAt(innerRefusal(c.inner), "char_8f3a21", c.kind, "", c.sitting(words), c.refused)
				require.Error(t, err)

				return err.Error()
			}
			require.Contains(t, read(nil), c.old, "positive first: a game with no words says today's")
			require.Contains(t, read(roundWords), c.want)
			require.NotContains(t, read(roundWords), c.old)
		})
	}
}

// THE FIGHT SENTENCES: the refusal of a deal, and what every seat is told when a fight
// calls a hand off, read the game's word for the hand; a game with no words says the
// constants above, exactly.
func TestTheFightSentencesReadTheGamesWords(t *testing.T) {
	require.Equal(t, wordsNoDealInAFight, fightAtTableFor(tableplay.SittingData{}).Error()[len(ErrFightAtTable.Error())+2:], "positive first: no words, today's")
	require.Equal(t, wordsNoDealInAFight, fightAtTable().Error()[len(ErrFightAtTable.Error())+2:])
	require.Equal(t, wordsHandCalledOffByAFight, handCalledOffByAFightWords(tableplay.SittingData{}))

	named := sittingNaming(roundWords)
	require.ErrorContains(t, fightAtTableFor(named), "No round can be dealt while someone at the table is in a fight.")
	require.Equal(t, "The round was called off: someone at the table is in a fight.", handCalledOffByAFightWords(named))
}

// A NAME IS CAPITALISED ONLY WHERE IT STARTS A LINE AND ITS FIRST LETTER IS LOWER-CASE;
// nothing else is derived from it. Mutants: capitalise mid-line; capitalise a capital, a
// digit or a quote (they are left as written).
func TestAGamesWordIsCapitalisedOnlyAtTheStartOfALine(t *testing.T) {
	game := func(one string) tableplay.SittingData {
		return sittingNaming(map[string]tableplay.Forms{"hand": {One: one, Many: one + "s", A: "a " + one}})
	}
	require.Equal(t, "round", gameWord(game("round"), thingHand, formOne, false), "mid-line, as written")
	require.Equal(t, "Round", gameWord(game("round"), thingHand, formOne, true), "at the start of a line")
	for _, kept := range []string{"Round", "3rd round", "\"round\"", "Über"} {
		require.Equal(t, kept, gameWord(game(kept), thingHand, formOne, true), "%q is left as written", kept)
	}
	require.Equal(t, "round", gameWord(game("round"), thingHand, formOne, false))
	require.Equal(t, "a round", gameWord(game("round"), thingHand, formA, false), "the a form is carried whole, no article made")
	require.Equal(t, "A round", gameWord(game("round"), thingHand, formA, true))
	require.Equal(t, "a hand", gameWord(tableplay.SittingData{}, thingHand, formA, false), "no words: today's")
}

// AN OLDER SAVED SITTING, written before a game could name things, says today's words.
func TestAnOlderSavedSittingSaysTodaysWords(t *testing.T) {
	raw, err := os.ReadFile("testdata/table_sitting_builtin_v0.276.11.json")
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"words"`, "positive first: it is a save from before words")
	var saved tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &saved))
	err = translateTable(innerRefusal(tableplay.ErrHandOpen), "char_8f3a21", saved)
	require.ErrorContains(t, err, "A hand is being played, so a new one cannot be dealt until it ends.")
}

// THE a FORM IS THE AUTHOR'S, NOT "a " + ONE: a hand written `{ one: hour, many: hours, a: an hour }`
// is "an hour" where a sentence uses the `a` form, mid-line and at the start of a line.
func TestTheAFormIsTheAuthorsAndIsNotMadeFromOne(t *testing.T) {
	hours := sittingNaming(map[string]tableplay.Forms{"hand": {One: "hour", Many: "hours", A: "an hour"}})
	require.NotEqual(t, "a "+"hour", "an hour", "positive first: the author's form cannot be made from one")

	require.Equal(t, "an hour", gameWord(hours, thingHand, formA, false))
	require.Equal(t, "An hour", gameWord(hours, thingHand, formA, true))
	err := translateTable(innerRefusal(tableplay.ErrHandOpen), "char_8f3a21", hours)
	require.ErrorContains(t, err, "An hour is being played, so a new one cannot be dealt until it ends.")
	err = translateTable(innerRefusal(tableplay.ErrNotEnoughSeats), "char_8f3a21", hours)
	require.ErrorContains(t, err, "An hour needs at least two players who can be dealt in.")
	err = translateTable(innerRefusal(tableplay.ErrNoHand), "char_8f3a21", hours)
	require.ErrorContains(t, err, "No hour is being played. Someone must deal first.", "the one form is still the one form")
}
