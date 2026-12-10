// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_sentences.go is THE ONE PLACE the words a player reads at a game table
// are written. THE OPERATOR READS THESE AND MAY CHANGE THEM: they are second
// person and plain, and never name a package, a member or a key. A sentence is
// told after its sentinel's own words ("not your turn: It is not your turn at
// this table.").

// The refusals TableMove and Tables give before any table verb runs: the
// shape of the ask, who may ask, and what a table that cannot be played is.
const (
	wordsNoTableNamed     = "No table was named."
	wordsNoTimeForTheMove = "The table has no time for this move."
	wordsNotATableMove    = "That is not a move a table accepts."
	wordsPicksOnlyOnAKeep = "Dice can only be picked when keeping."
	// A game's own move is made by name, and only a play carries one.
	wordsMoveNameOnlyOnAPlay = "A move's name goes only with playing the game's own move or turning a die."
	wordsNoMoveNamed         = "No move of the game was named."
	wordsOnlyPlayersMove     = "Only a player of this run can move at a table."
	wordsNoSuchTable         = "There is no such table in this run."
	wordsTooFarToSit         = "You are too far from the table's guards to sit down."
	wordsGuardsOutOfReach    = "The table's guards cannot be reached right now"
	wordsTableCannotBeUsed   = "This table is in a state it cannot be played from"
	// wordsHandCalledOffByAFight is what every seat is told when a fight that
	// includes a seated creature calls the hand in progress off, and
	// wordsNoDealInAFight what a deal is refused with while one is in a fight: today's
	// words, which a game that writes none for the hand says (a game that does has
	// [handCalledOffByAFightWords] and [fightAtTableFor]). Neither names who is fighting:
	// a seat may not be in sight of him. PLACEHOLDERS for the operator (rpg-project#1617).
	wordsHandCalledOffByAFight = "The hand was called off: someone at the table is in a fight."
	wordsNoDealInAFight        = "No hand can be dealt while someone at the table is in a fight."
	// tableFromBeforeWords is what a player reads about a table saved before
	// the table held its guards' coin on their sheets.
	tableFromBeforeWords = "This table was saved before the table changed; start a new run to play at it."
)

// tableSentence is one refusal of a table verb and the sentence for it.
type tableSentence struct {
	// inner is the sentinel the table verb returned.
	inner error
	// sentinel is this package's word the player's error carries.
	sentinel error
	// words is the sentence; it may read who moved, the sitting, and what the
	// door refused in the verb.
	words func(w tableWords) string
}

// tableWords is what a sentence may read.
type tableWords struct {
	member string
	// kind is the move that was tried, so one sentinel that two moves share
	// (a bad pick, no cup) can read true for each.
	kind TableMoveKind
	// move is the name the request carried (a game's move, or the cheat a turn is
	// made by), empty when it named none.
	move    string
	sitting tableplay.SittingData
	refused doorRefusals
}

// plain is a sentence that reads nothing.
func plain(sentence string) func(tableWords) string {
	return func(tableWords) string { return sentence }
}

// notDealtInWords is the sentence for a seat that is not in the hand being played.
func notDealtInWords(sitting tableplay.SittingData) string {
	return "You were not dealt in to this " + gameWord(sitting, thingHand, formOne, false) + ", so you cannot do that."
}

// tableSentences is every refusal a table verb returns and the sentence a
// player reads for it, in the order they are tried. A sentinel tableplay
// declares has a row here, or is named in the test that lists the faults that
// are never a player's (table_every_sentinel_internal_test.go).
var tableSentences = []tableSentence{
	{tableplay.ErrAlreadySeated, ErrAlreadyAtTable, plain("You are already sitting at this table.")},
	{tableplay.ErrNotSeated, ErrNotAtTable, func(w tableWords) string { return notSeatedWords(w.member, w.sitting) }},
	{tableplay.ErrNotInHand, ErrNotAtTable, func(w tableWords) string { return notDealtInWords(w.sitting) }},
	{tableplay.ErrGuardSeat, ErrNotAtTable, plain("That seat belongs to a guard, not to you.")},
	{tableplay.ErrTableFull, ErrTableFull, plain("Every seat at this table is taken.")},
	{tableplay.ErrHandOpen, ErrHandOpen, func(w tableWords) string {
		return gameWord(w.sitting, thingHand, formA, true) + " is being played, so a new one cannot be dealt until it ends."
	}},
	{tableplay.ErrNoHand, ErrNoHand, func(w tableWords) string {
		return "No " + gameWord(w.sitting, thingHand, formOne, false) + " is being played. Someone must deal first."
	}},
	{tableplay.ErrNotEnoughSeats, ErrNotEnoughSeats, func(w tableWords) string {
		return gameWord(w.sitting, thingHand, formA, true) + " needs at least two players who can be dealt in."
	}},
	{tableplay.ErrCannotCover, ErrCannotCover, func(w tableWords) string {
		return cannotCoverWords(w.member, w.sitting, w.refused)
	}},
	{tableplay.ErrCannotPay, ErrCannotPayAtTable, func(w tableWords) string { return cannotPayWords(w.member, w.sitting, w.refused) }},
	{tableplay.ErrNoCup, ErrNoCup, func(w tableWords) string {
		if w.kind == TableMoveTurn {
			return "You have no roll under your cup to turn."
		}

		return "You have no roll under the cup to show."
	}},
	{tableplay.ErrBeatNotPassed, ErrBeatNotPassed, plain("The roll has not been under the cup long enough to show yet.")},
	{tableplay.ErrNotShown, ErrNotShown, plain("Show the roll under the cup to the table first.")},
	{tableplay.ErrBarred, ErrBarred, plain("You are barred from this table.")},
	{tableplay.ErrTableClosed, ErrTableClosed, plain("This table is closed.")},
	{tableplay.ErrAlreadyWatching, ErrAlreadyWatching, func(w tableWords) string {
		return "You are already watching this " + gameWord(w.sitting, thingHand, formOne, false) + "."
	}},
	{tableplay.ErrAlreadyTurned, ErrAlreadyTurned, func(w tableWords) string { return turnLimitWords(w.sitting, w.move) }},
	{tableplay.ErrCheatNotAllowed, ErrCheatNotAllowed, plain("This table does not allow that.")},
	{tableplay.ErrNotYourTurn, ErrNotYourTurn, func(w tableWords) string {
		return "It is not your " + gameWord(w.sitting, thingTurn, formOne, false) + " at this table."
	}},
	// A game's own move: Play (S19f's entry) refuses one the game does not offer
	// the seat now, or one it cannot make. PLACEHOLDERS for the operator.
	{tableplay.ErrNotOffered, ErrBadTableMove, plain("That is not a move you can make at this table right now.")},
	{tableplay.ErrNotPlayable, ErrBadTableMove, plain("That move cannot be played at this table yet.")},
	// The table asked the host first and was told no, so nothing was rolled or paid.
	{tableplay.ErrRefused, ErrBadTableMove, plain("That move cannot be made at this table right now.")},
	{tableplay.ErrBadAnswer, ErrUnknownContent, plain("This table's guard gave an answer the game cannot carry out.")},
	{tableplay.ErrMustRoll, ErrBadTableMove, plain("You must roll your dice first.")},
	{tableplay.ErrMustKeep, ErrBadTableMove, plain("You must keep dice from your roll before you roll again.")},
	{tableplay.ErrBadPick, ErrBadTableMove, func(w tableWords) string {
		if w.kind == TableMoveTurn {
			return "There is no such die under your cup."
		}

		return "Those dice cannot be kept. Pick dice that are showing, each only once."
	}},
	{tableplay.ErrKeepTooFew, ErrBadTableMove, plain("You must keep more dice than that.")},
	{tableplay.ErrBadFace, ErrBadTableMove, func(w tableWords) string { return badFaceWords(w.sitting) }},
}

// translateTable is [translateTableAt] for a verb whose door refused nothing.
func translateTable(err error, member string, sitting tableplay.SittingData) error {
	return translateTableAt(err, member, "", "", sitting, nil)
}

// translateTableAt is the one map from a table's refusals to this package's
// words, so no inner sentinel is reachable through the host's error. The
// message is the sentinel's own words, then a sentence a player can read: it
// names no package and no member, and says a fact the inner error carried (who
// is not dealt in, what the stake is, how far short) in words. member is who
// moved, sitting the table they moved at, and refused what the verb's door
// refused, so a refusal about "you" can say which.
func translateTableAt(
	err error, member string, kind TableMoveKind, move string, sitting tableplay.SittingData, refused doorRefusals,
) error {
	for _, row := range tableSentences {
		if errors.Is(err, row.inner) {
			return tableRefusal(row.sentinel, row.words(tableWords{member: member, kind: kind, move: move, sitting: sitting, refused: refused}))
		}
	}
	// Not a player's refusal: a table no verb made, a failing dice seam, a
	// cancelled context. The cause stays after the sentence, in the module's %v
	// pattern, so no inner sentinel is reachable and none is lost.
	return fmt.Errorf("%w: %s: %v", ErrInvalidSession, wordsTableCannotBeUsed, err)
}

// tableRefusal is a refusal told as the sentinel's own words, then a sentence a
// player can read.
func tableRefusal(sentinel error, sentence string) error {
	return fmt.Errorf("%w: %s", sentinel, sentence)
}

// fightAtTable is the refusal of a deal while a seated creature is in a fight, in
// today's words; [fightAtTableFor] says the game's.
func fightAtTable() error { return fightAtTableFor(tableplay.SittingData{}) }

// fightAtTableFor is [fightAtTable] in the words of the sitting's game.
func fightAtTableFor(sitting tableplay.SittingData) error {
	return tableRefusal(ErrFightAtTable, "No "+gameWord(sitting, thingHand, formOne, false)+" can be dealt while someone at the table is in a fight.")
}

// handCalledOffByAFightWords is what every seat is told when a fight calls the hand off,
// in the words of the sitting's game.
func handCalledOffByAFightWords(sitting tableplay.SittingData) string {
	return "The " + gameWord(sitting, thingHand, formOne, false) + " was called off: someone at the table is in a fight."
}

// noSuchTable is the one refusal for a table that is not there, and for one
// that is there and cannot be seen: the same words, so no move can tell them
// apart.
func noSuchTable() error {
	return tableRefusal(ErrNoTable, wordsNoSuchTable)
}

// badFaceWords says a turn was to a face the dice do not have, and which they do: the
// sides are the view's facts, the game's dice as the table derived them.
func badFaceWords(sitting tableplay.SittingData) string {
	if view, err := tableplay.ViewOf(sitting, readHost()); err == nil && view.Facts != nil && view.Facts.Sides > 0 {
		return fmt.Sprintf("No die has that face. Turn a die to a face from 1 to %d.", view.Facts.Sides)
	}

	return "No die has that face."
}

// turnLimitWords says how many dice the seat has turned and that this is the
// most the table's game allows. The number is the limit of the face-turning move the
// request NAMED (move), or of the game's one when it named none: with two the limits
// differ and the number must be the named one's.
func turnLimitWords(sitting tableplay.SittingData, move string) string {
	view, err := tableplay.ViewOf(sitting, readHost())
	if err != nil {
		return "You have turned as many dice this " + gameWord(sitting, thingHand, formOne, false) + " as this table's game allows."
	}
	if move == "" && len(view.Cheats) == 1 {
		move = view.Cheats[0].Name
	}
	for _, turn := range view.Cheats {
		if turn.Kind == "turn" && turn.UsesPerHand > 0 && turn.Name == move {
			noun := "dice"
			if turn.UsesPerHand == 1 {
				noun = "die"
			}

			return fmt.Sprintf("You have turned %d %s this %s, the most this table's game allows.", turn.UsesPerHand, noun, gameWord(sitting, thingHand, formOne, false))
		}
	}

	return "You have turned as many dice this " + gameWord(sitting, thingHand, formOne, false) + " as this table's game allows."
}

// notSeatedWords says why a member is refused as not seated: not at the table
// at all, or seated but not dealt in to the hand being played.
func notSeatedWords(member string, sitting tableplay.SittingData) string {
	view, err := tableplay.ViewFor(sitting, member, readHost())
	if err == nil && view.Hand != nil {
		atTable := slices.ContainsFunc(view.Seats, func(s tableplay.SeatView) bool { return s.Member == member })
		inHand := slices.ContainsFunc(view.Hand.Seats, func(s tableplay.HandSeatView) bool { return s.Member == member })
		if atTable && !inHand {
			return notDealtInWords(sitting)
		}
	}

	return "You are not sitting at this table. Sit down first."
}

// coinWords is an amount of copper the way the web's wallet reads it
// (src/utils/money.ts: formatMoney), largest coin first and gold the largest
// ("2 sp", "1 gp 2 sp 3 cp", "12 gp 4 sp 7 cp"; platinum is folded into gold,
// electrum is kept). Every amount a player reads is written here, so no
// sentence shows a bare copper number.
func coinWords(copper int) string {
	parts := currency.FromCopper(copper).Breakdown()
	var out []string
	for _, coin := range []struct {
		n    int
		name string
	}{
		{parts.Platinum*10 + parts.Gold, "gp"}, {parts.Electrum, "ep"},
		{parts.Silver, "sp"}, {parts.Copper, "cp"},
	} {
		if coin.n > 0 {
			out = append(out, fmt.Sprintf("%d %s", coin.n, coin.name))
		}
	}
	if len(out) == 0 {
		return "0 cp"
	}
	return strings.Join(out, " ")
}

// refusalWords is what the door says when it will not pay: a coin cost is the
// amount short against the cost, a cheat's use is its name.
func refusalWords(r doorRefusal) string { return refusalWordsIn(tableplay.SittingData{}, r) }

// refusalWordsIn is [refusalWords] in the words of the sitting's game.
func refusalWordsIn(sitting tableplay.SittingData, r doorRefusal) string {
	if !r.coin {
		return fmt.Sprintf("You have no %s left this %s.", r.key, gameWord(sitting, thingHand, formOne, false))
	}
	if short := r.needed - r.held; short > 0 {
		return fmt.Sprintf("You are %s short of the %s %s.", coinWords(short), coinWords(r.needed), r.key)
	}

	return fmt.Sprintf("You cannot pay the %s %s.", coinWords(r.needed), r.key)
}

// cannotCoverWords says why the dealer is not dealt in: sitting out, or short
// of the stake by so much.
func cannotCoverWords(member string, sitting tableplay.SittingData, refused doorRefusals) string {
	if slices.Contains(sitting.SittingOut, member) {
		return "You are sitting out of this " + gameWord(sitting, thingHand, formOne, false) + ", so you cannot deal it."
	}
	if r, ok := refused[member]; ok && r.coin {
		if r.key != costStake {
			// A refusal of something else (a fine) is told for what it was.
			return refusalWordsIn(sitting, r)
		}
		if r.needed > r.held {
			return fmt.Sprintf("You are %s short of the %s %s, so you cannot be dealt in.",
				coinWords(r.needed-r.held), coinWords(r.needed), r.key)
		}
	}

	return fmt.Sprintf("You are short of the %s stake, so you cannot be dealt in.", coinWords(sitting.Settings.Stake.Copper))
}

// cannotPayWords says why a payment the table asked for was refused, for the
// member who moved: their own shortfall in coin, or the cheat they have no use
// of. A refusal that was another seat's (a guard's, or one who only sat out)
// names no one and no amount of theirs: only that the stake was not covered.
func cannotPayWords(member string, sitting tableplay.SittingData, refused doorRefusals) string {
	if r, ok := refused[member]; ok {
		return refusalWordsIn(sitting, r)
	}
	for _, r := range refused {
		if r.coin && r.key == costStake {
			return "Someone at the table cannot cover the stake, so no " + gameWord(sitting, thingHand, formOne, false) + " is dealt."
		}
	}

	return "You cannot pay for that."
}

// costStake is the key the table asks a stake's payment by (tableplay's own).
const costStake = "stake"
