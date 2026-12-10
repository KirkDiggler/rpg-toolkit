// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import "errors"

var (
	// ErrNilInput is returned when a verb gets a nil input, an empty member,
	// or a nil Roller where it takes one.
	ErrNilInput = errors.New("dnd5e tableplay: nil input, empty member or nil roller")
	// ErrBadSettings is returned when the authored table cannot be played.
	ErrBadSettings = errors.New("dnd5e tableplay: bad settings")
	// ErrAlreadySeated is returned when the member already holds a seat.
	ErrAlreadySeated = errors.New("dnd5e tableplay: already seated")
	// ErrNotSeated is returned when the member holds no seat.
	ErrNotSeated = errors.New("dnd5e tableplay: not seated")
	// ErrTableFull is returned when all eight seats are taken.
	ErrTableFull = errors.New("dnd5e tableplay: table is full")
	// ErrGuardSeat is returned when a verb is asked of a guard's seat; guards
	// are played by the table.
	ErrGuardSeat = errors.New("dnd5e tableplay: that seat is a guard's")
	// ErrHandOpen is returned when a hand is already open.
	ErrHandOpen = errors.New("dnd5e tableplay: a hand is open")
	// ErrNoHand is returned when no hand is open.
	ErrNoHand = errors.New("dnd5e tableplay: no hand is open")
	// ErrNotEnoughSeats is returned when fewer than two seats can be dealt in.
	ErrNotEnoughSeats = errors.New("dnd5e tableplay: fewer than two seats can be dealt in")
	// ErrCannotCover is returned when the dealer, or a player's coins, cannot
	// be read or cannot cover the stake.
	ErrCannotCover = errors.New("dnd5e tableplay: cannot cover the stake")
	// ErrNotYourTurn is returned when the member is not the hand's active seat.
	ErrNotYourTurn = errors.New("dnd5e tableplay: not your turn")
	// ErrNoCup is returned when the member has no roll under the cup to show.
	ErrNoCup = errors.New("dnd5e tableplay: no roll under the cup")
	// ErrBeatNotPassed is returned when a roll is shown before the game's beat has passed.
	ErrBeatNotPassed = errors.New("dnd5e tableplay: the beat has not passed")
	// ErrNotShown is returned when a roll or a keep is asked while a roll is still under the cup.
	ErrNotShown = errors.New("dnd5e tableplay: the roll under the cup is not shown yet")
	// ErrAlreadyWatching is returned when the member has already watched this hand.
	ErrAlreadyWatching = errors.New("dnd5e tableplay: already watching this hand")
	// ErrAlreadyTurned is returned when the member has used the cheat as many
	// times this hand as the game allows (the game's `<name>-uses` score, when the game
	// holds one; with none there is no limit and it is never returned).
	ErrAlreadyTurned = errors.New("dnd5e tableplay: already turned a die this hand")
	// ErrCheatNotAllowed is returned when the table allows no cheat of the kind asked.
	ErrCheatNotAllowed = errors.New("dnd5e tableplay: this table allows no such cheat")
	// ErrBarred is returned when a barred member asks to sit.
	ErrBarred = errors.New("dnd5e tableplay: the member is barred from this table")
	// ErrTableClosed is returned when a closed table is asked to seat or deal.
	ErrTableClosed = errors.New("dnd5e tableplay: the table is closed")
	// ErrBadAmount is returned for coins below one, or more than a pot holds.
	ErrBadAmount = errors.New("dnd5e tableplay: bad amount")
	// ErrBadAnswer is returned when an answer a guard gave cannot be read, says
	// nothing, asks for what the game cannot do (a face the die does not have,
	// a turn with none left), or arrives where it cannot be carried out. The
	// verb ends with it and nothing has changed.
	ErrBadAnswer = errors.New("dnd5e tableplay: bad answer")
	// ErrCannotPay is returned when the Door refuses a payment the verb cannot
	// go on without: a cheat's use, or a stake paid after the Door said it
	// could. It wraps the host's reason, and nothing at the table has changed.
	ErrCannotPay = errors.New("dnd5e tableplay: the Door refused the payment")
	// ErrNotInHand is returned when a seat is not in the open hand.
	ErrNotInHand = errors.New("dnd5e tableplay: not in this hand")
	// ErrNotOffered is returned when Play is asked for a move the game does not
	// have, or does not offer to the member now (it is not their go).
	ErrNotOffered = errors.New("dnd5e tableplay: the move is not offered")
	// ErrNotPlayable is returned when Play is asked for a move it cannot make:
	// one that moves pieces (its own verb makes it), or one whose ask is not a
	// save.
	ErrNotPlayable = errors.New("dnd5e tableplay: the move cannot be played here")
	// ErrRefused is returned when the host would not make a change the move needs,
	// asked before any roll: the move is refused, nothing was rolled, and nothing
	// changed. It wraps the host's reason.
	ErrRefused = errors.New("dnd5e tableplay: the host would not make the change")

	// The sentinels the table raises for a roll, a pick or a keep that cannot be made.
	// They were the dice game's (the dice game's, since deleted); the table declares them now, in the
	// same words, which the sentences a player reads and the tests pin.

	// ErrBadPick is returned when a pick names a die that is not showing, or names one twice.
	ErrBadPick = errors.New("invalid pick")
	// ErrKeepTooFew is returned when a keep takes fewer dice than the game's floor.
	ErrKeepTooFew = errors.New("must keep more dice")
	// ErrMustRoll is returned when a seat acts before rolling.
	ErrMustRoll = errors.New("seat must roll first")
	// ErrMustKeep is returned when a seat rolls again before keeping from the roll.
	ErrMustKeep = errors.New("seat must keep from the faces showing first")
	// ErrBadFace is returned when a face is not one the die has.
	ErrBadFace = errors.New("face out of range")
	// ErrBadDice is returned when the faces handed in are not the dice's.
	ErrBadDice = errors.New("wrong number of dice")
	// ErrInvalidData is returned when a sitting is not one a verb could have produced.
	ErrInvalidData = errors.New("invalid table data")
)
