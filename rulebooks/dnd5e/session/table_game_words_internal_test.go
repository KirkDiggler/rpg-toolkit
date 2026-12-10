// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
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
