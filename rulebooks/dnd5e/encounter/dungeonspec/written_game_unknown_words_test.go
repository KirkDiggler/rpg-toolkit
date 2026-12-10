// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_unknown_words_test.go: a word the written game does not know is
// refused BY NAME where it is written, with the words that may be written
// there (rpg-project#1680). The decoder does this for every shape; these pin
// it for the verb, the request kind and a move's own keys, so a catch-all that
// accepted an unknown key would fail here. Green at birth: the mutant is
// KnownFields(false) in DecodeSingleRoom (and any shape that swallows keys).

import "testing"

func TestWrittenGame_AWordOutsideAClosedListOfKeysIsRefusedByName(t *testing.T) {
	runRefusals(t, []refusalCase{
		{name: "a verb outside the list", game: lady, old: "does: { reveal: cup, into: showing }", new: "does: { flip: cup, into: showing }",
			path:    "games.ladys-favor.moves.show.does.flip",
			message: "\"flip\" is not a key this build reads: they are atLeast, into, move, pick, rest, reveal, roll, to, turn"},
		{name: "a request kind outside the list", game: lady, old: "asks: { skill: perception }", new: "asks: { check: perception }",
			path:    "games.ladys-favor.moves.watch.asks.check",
			message: "\"check\" is not a key this build reads: they are save, skill"},
		{name: "an unknown key inside does", game: lady, old: "does: { turn: cup, pick: any }", new: "does: { turn: cup, pick: any, face: 3 }",
			path:    "games.ladys-favor.moves.palm.does.face",
			message: "\"face\" is not a key this build reads: they are atLeast, into, move, pick, rest, reveal, roll, to, turn"},
		{name: "an unknown key on a move", game: lady, old: "oncePerHand: true", new: "oncePerHand: true\n        speed: 3",
			path:    "games.ladys-favor.moves.watch.speed",
			message: "\"speed\" is not a key this build reads: they are asks, does, onYourTurn, oncePerHand, outBelow, pays, sets, when"},
	})
}
