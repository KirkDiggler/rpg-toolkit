// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"slices"
	"strconv"
)

// moments.go is the table's words as a sender: the moments it tells and the
// numbers it hands to notice. Plain strings, so a host can declare them
// without importing anything of ours.

// MomentWord is one moment the table tells, as a host declares it to a
// creature's machine.
type MomentWord struct {
	// Word is the moment as an author writes it on a step's `on`.
	Word string
	// Names is true when the telling names the one it is about (caught, sat),
	// so a row may test what he noted about that one.
	Names bool
	// Asks is true when the table carries out an answer to it.
	Asks bool
	// Full is the moment said in full, a clause that follows a creature.
	Full string
	// Folded is the moment said short.
	Folded string
}

// Moments is every moment the table tells, sorted by word. `dealing` and
// `turn` pick nothing: the one thing a guard answers to them is that he cannot
// act ([Told.CannotAct]).
func Moments() []MomentWord {
	return []MomentWord{
		{Word: string(MomentCaught), Names: true,
			Full:   "sees someone turn a die and is told who it was",
			Folded: "caught someone turning"},
		{Word: string(MomentDealing),
			Full:   "is told a hand is being dealt, before his stake is taken",
			Folded: "a hand is dealt"},
		{Word: string(MomentDealt), Asks: true,
			Full:   "is dealt a hand and decides whether to watch it before the first roll",
			Folded: "dealt a hand"},
		{Word: string(MomentRolled), Asks: true,
			Full:   "sees the roll under the cup and decides what to do with it",
			Folded: "sees the roll"},
		{Word: string(MomentSat), Names: true,
			Full:   "is told that someone sat down",
			Folded: "someone sat"},
		{Word: string(MomentTurn),
			Full:   "is told the turn has come to him, before each roll he makes",
			Folded: "his turn"},
	}
}

// The numbers a guard is handed to notice, besides `showing.<face>`.
const (
	// NumberPot is the coins in the pot, in copper.
	NumberPot = "pot"
	// NumberStake is the table's stake per hand, in copper.
	NumberStake = "stake"
	// NumberKept is the dice he has kept this hand.
	NumberKept = "kept"
	// NumberDiceLeft is the game's dice less those kept.
	NumberDiceLeft = "dice_left"
	// NumberTurnsLeft is the turns he may still make this hand: none when the
	// table allows none, the cheat's own count less those made, and with no
	// limit written the number of dice (a turn improves one die).
	NumberTurnsLeft = "turns_left"
	// NumberRoll is which roll of his hand it is: 0 outside his own turn or
	// before the first roll, 1 on it.
	NumberRoll = "roll"
	// NumberBestShowing is the best score any die showing him counts, 0 with
	// none showing.
	NumberBestShowing = "best_showing"
	// NumberShowingPrefix is `showing.<face>`: how many of his dice show that
	// face.
	NumberShowingPrefix = "showing."
)

// HandedNumbers is every fixed number name a telling hands, sorted. Beside
// them every telling hands `showing.<face>` for each face of the game's die
// ([ShowingNumbers]).
func HandedNumbers() []string {
	return []string{
		NumberBestShowing, NumberDiceLeft, NumberKept, NumberPot,
		NumberRoll, NumberStake, NumberTurnsLeft,
	}
}

// ShowingNumbers is the `showing.<face>` names for a die with this many
// faces, in face order.
func ShowingNumbers(sides int) []string {
	out := make([]string, 0, sides)
	for face := 1; face <= sides; face++ {
		out = append(out, NumberShowingPrefix+strconv.Itoa(face))
	}

	return out
}

// NoticesFor is every number name a telling at this game hands, sorted.
func NoticesFor(game Game) []string {
	out := append(HandedNumbers(), ShowingNumbers(game.Rules.Sides)...)
	slices.Sort(out)

	return out
}
