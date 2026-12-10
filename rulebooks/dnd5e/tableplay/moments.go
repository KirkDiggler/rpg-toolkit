// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"slices"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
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

// Moments is every moment the table tells, sorted by word. `dealing` picks
// nothing: the one thing a guard answers to it is that he cannot act
// ([Told.CannotAct]). `turn` picks only in a game with no pieces, where a guard's
// go is his own machine's choice of a move ([Moment.AsksAt]); in a game of pieces
// it picks nothing either.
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
			Full:   "is told the turn has come to him, before each roll he makes at a game of pieces and before each move he makes in his go at a game with no pieces, where he may name the move he makes",
			Folded: "his turn"},
	}
}

// The fixed numbers a guard is handed to notice. Beside them every telling
// hands every score of the game by its own name, and `<place>.<face>` for each
// place the seat sees ([NoticesFor]).
const (
	// NumberPot is the coins in the pot, in copper.
	NumberPot = "pot"
	// NumberStake is the table's stake per hand, in copper.
	NumberStake = "stake"
	// NumberKept is the dice he has kept this hand.
	NumberKept = "kept"
	// NumberDiceLeft is the game's dice less those kept.
	NumberDiceLeft = "dice_left"
	// NumberRoll is which roll of his hand it is: 0 outside his own turn or
	// before the first roll, 1 on it.
	NumberRoll = "roll"
	// NumberBestShowing is the best score any die showing him counts, 0 with
	// none showing.
	NumberBestShowing = "best_showing"
)

// RetiredNumber says what to write instead of a number name a row may not use
// any more, and whether the name is retired. `turns_left` was a number only a
// cheat had: every score is handed by its own name now.
func RetiredNumber(name string) (instead string, ok bool) {
	if name == "turns_left" {
		return "the move's own uses score by its name (for a move `Palm`, `Palm-uses`)", true
	}

	return "", false
}

// HandedNumbers is every fixed number name a telling hands, sorted. Beside
// them every telling hands each score of the game and `<place>.<face>` for each
// place the seat sees ([NoticesFor]).
func HandedNumbers() []string {
	return []string{
		NumberBestShowing, NumberDiceLeft, NumberKept, NumberPot,
		NumberRoll, NumberStake,
	}
}

// scoreNumbers is the scores of a game's rules that a telling hands by their own
// name, in declaration order: every score except the pot (it is `pot`, the open
// hand's own), the table's own (the watch, the rolls, the mark to watch next and
// the count each move made: an author may not use these names), and any whose
// name is one of the fixed numbers.
func scoreNumbers(rules handplay.Rules) []game.Score {
	pot := handplay.PotNameOf(rules)
	var out []game.Score
	for _, def := range rules.Play.Scores {
		switch {
		case def.Name == pot, tableOwnScore(rules, def.Name), slices.Contains(HandedNumbers(), def.Name):
			continue
		}
		out = append(out, def)
	}

	return out
}

// tableOwnScore says a score name is one the table keeps for itself: the watch, the
// rolls, the mark to watch next, and the count of each move of the game that turns
// a face. Any other name is the author's, whatever it ends with.
func tableOwnScore(rules handplay.Rules, name string) bool {
	switch name {
	case scoreWatch, scoreRolls, scoreWatchNext, scoreWatchMarked:
		return true
	}

	return slices.ContainsFunc(rules.Verbs, func(v handplay.MoveVerbs) bool {
		return v.Verb == handplay.VerbTurn && madeScore(v.Move) == name
	})
}

// placeNumber is `<place>.<face>`: how many of his pieces in that place show that face.
func placeNumber(place string, face int) string { return place + "." + strconv.Itoa(face) }

// rulesForNumbers is the rules a game's numbers are read from: the game as written.
func rulesForNumbers(g Game) (handplay.Rules, bool) {
	rules, err := rulesOf(Settings{Game: g})

	return rules, err == nil
}

// NoticesFor is every number name a telling at this game hands, sorted: the
// fixed names, each score of the game by its name, and `<place>.<face>` for each
// place a seat sees and each face of the die.
func NoticesFor(g Game) []string {
	out := HandedNumbers()
	if rules, ok := rulesForNumbers(g); ok {
		for _, def := range scoreNumbers(rules) {
			out = append(out, def.Name)
		}
		for _, place := range seenPlaces(rules) {
			for face := 1; face <= factsOf(g).Rules.Sides; face++ {
				out = append(out, placeNumber(place, face))
			}
		}
	}
	slices.Sort(out)

	return slices.Compact(out)
}

// seenPlaces is the places of the rules a seat sees the faces of.
func seenPlaces(rules handplay.Rules) []string {
	var out []string
	for _, pl := range rules.Pieces.Places {
		if !pl.CountOnly && pl.Seen != pieces.SeenNobody {
			out = append(out, pl.ID)
		}
	}

	return out
}

// AsksAt says whether a telling at this moment asks a guard at this game: whether
// the table carries out an answer to it. `dealt` and `rolled` ask at a game of
// pieces (his watch, his keep and his palm); `turn` asks at a game with no pieces
// (the move he makes); the others never ask. The table's own words ([Moments])
// say each moment once for every game, so this is the question per game.
func (m Moment) AsksAt(g Game) bool {
	switch m {
	case MomentTurn:
		return g.pieceless()
	case MomentDealt, MomentRolled:
		return !g.pieceless()
	}

	return false
}
