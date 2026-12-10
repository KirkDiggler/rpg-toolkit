// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
)

// teller.go is THE TABLE AS A SENDER (rpg-project#1583, rpg-project#851
// rulings 21 and 23-25).
//
// The table referees and rolls for every seat. A guard in a seat is told what
// a player in that seat would be told, and each telling is a moment: his own
// machine steps on it and may answer. This package knows dice and knows no
// machine; the host that owns the machines knows machines and no dice. They
// meet in plain data: a [Telling] goes out, a [Told] with opaque answer bytes
// comes back, and the table itself reads the bytes ([DecodeAnswer]).
//
// THE ORDER OF DRAWS IS FIXED. For each roll a guard makes, a verb draws in
// this order and no other: first, once a hand and before his first roll, the
// Perception roll his answer to `dealt` asks for (through the Checker); then
// the table's own roll of the dice (every face arrives from the caller's
// Roller); then, for each ask at `rolled`, the skill roll his answer causes
// (a turn, through the Checker). Telling and asking draw nothing here;
// whatever the Teller rolls to pick an answer is the host's, and happens
// inside its Tell.
//
// A VERB GIVEN A TELLER AND NO CHECKER IS REFUSED before it draws anything or
// tells anyone, because an answer may need the Checker. An answer to `rolled`
// can only arrive after the table's roll, so one the table cannot carry out
// ends the verb with [ErrBadAnswer] after that draw, and the caller's data is
// untouched.
//
// WHAT FAILS A VERB AND WHAT DOES NOT. Having no turn left is an ordinary
// state of a hand, so an answer that asks for a turn he cannot make is carried
// out without the turn, the skip and its reason recorded in the `moved` step
// (a keep on the same answer is still made; an answer that only turned falls
// back to the best two, recorded). [ErrBadAnswer] is only for an answer that is
// illegal for the game itself: bytes that cannot be read, a face the die lacks,
// a count out of range. Those can arrive only if the host's site check was
// bypassed, so failing loudly, with the caller's data untouched, is right.
//
// ASKING TELLS NOBODY. A telling writes no step anyone is told. What the table
// did with an answer is one record-only [StepMoved].

// Moment is what a guard is told. The words are this table's; the host that
// owns his machine receives them as plain strings.
type Moment string

const (
	// MomentDealing is a hand being dealt, told to each guard seat before his
	// stake is taken. It asks nothing; the one thing he can answer is that his
	// creature cannot act ([Told.CannotAct]).
	MomentDealing Moment = "dealing"
	// MomentTurn is the turn passing to him, told before every roll he makes at a
	// game of pieces, and before each move he makes in his go at a game with no pieces, as a player is
	// told the turn passing to him. At a game of pieces it asks nothing; he can
	// answer that his creature cannot act. At a game with no pieces it asks: his
	// row may `make` a move of the game ([Moment.AsksAt]), and one that names a
	// move he cannot make now is skipped and recorded, the default played.
	MomentTurn Moment = "turn"
	// MomentDealt is a hand dealt to him: he decides whether to watch, once a
	// hand, before his first roll of it. It asks.
	MomentDealt Moment = "dealt"
	// MomentRolled is his roll under his cup, told to him alone: "what do you
	// do now?". It asks, and again after a turn that keeps nothing.
	MomentRolled Moment = "rolled"
	// MomentCaught is a turned die he saw: the telling names the turner. A
	// guard hears it only when his own score beat the cheat. It does not ask.
	MomentCaught Moment = "caught"
	// MomentSat is someone sitting down: the telling names the sitter. It
	// does not ask.
	MomentSat Moment = "sat"
)

// Telling is one thing a guard is told, as plain data.
type Telling struct {
	// Member is the guard seat told.
	Member string
	// Table is the table's id.
	Table string
	// Moment is what he is told.
	Moment Moment
	// About is who the telling is about: the turner for caught, the sitter for
	// sat, empty for nobody (dealt, rolled).
	About string
	// Numbers are the numbers in the open for him at THIS telling, by name
	// ([HandedNumbers]), built from the view a player in his seat would have:
	// never another seat's cupped dice, never a purse. A FRESH MAP PER TELLING,
	// so a Teller that changes it changes nothing at the table.
	Numbers map[string]int
	// Asks is true when the table will carry out an answer to this telling.
	Asks bool
}

// Told is a guard's answer to a telling: opaque bytes the table itself
// decodes, or none.
type Told struct {
	// Answer is the answer in the table's own words ([DecodeAnswer]); nil or
	// empty is no answer, which is not an error.
	Answer json.RawMessage

	// CannotAct says the seat's creature cannot act now (down, or in a fight).
	// At [MomentDealing] he sits the hand out: no stake, no dice, told to every
	// seat. At [MomentDealt] or [MomentTurn] his seat folds for the hand
	// through the path FoldSeat uses, nothing is rolled for him, and the turn
	// passes. He keeps his seat and his purse, and is dealt in again at the
	// next deal where he can act. At [MomentRolled], told when his wait ends and
	// the table plays on, a guard who cannot act folds the same way: his cup is
	// cleared unseen, no use is spent and no skill is rolled (read at his first
	// telling there only). It is read at those four moments and ignored at the
	// rest.
	CannotAct bool
}

// Teller carries a telling to a guard's machine and returns his answer. It
// must not change the Telling. An error ends the verb with that error wrapped
// and changes nothing. A nil Teller means no seat answers: every guard keeps
// the best two, as every guard has since the table began.
//
// An answer to a telling that does not ask is ignored.
type Teller interface {
	Tell(ctx context.Context, in *Telling) (*Told, error)
}
