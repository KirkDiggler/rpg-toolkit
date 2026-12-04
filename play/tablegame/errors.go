// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame

import "errors"

// Sentinel errors are the module's error vocabulary (design: Errors). Every
// returned error wraps exactly one of these; callers dispatch with errors.Is.
var (
	// ErrNilInput reports a nil *XxxInput (R3).
	ErrNilInput = errors.New("nil input")
	// ErrBadRules reports a Rules value that breaks a bound (design: Rules).
	ErrBadRules = errors.New("invalid rules")
	// ErrBadSeat reports the zero seat ID.
	ErrBadSeat = errors.New("invalid seat")
	// ErrDuplicateSeat reports a seat that is already seated.
	ErrDuplicateSeat = errors.New("seat is already seated")
	// ErrNotSeated reports a seat that is not at the table.
	ErrNotSeated = errors.New("seat is not seated")
	// ErrNoSeats reports a query that needs a seat at an empty table.
	ErrNoSeats = errors.New("table has no seats")
	// ErrHandOpen reports a hand opened while one is already open.
	ErrHandOpen = errors.New("a hand is already open")
	// ErrNoHand reports a verb or query that needs an open hand.
	ErrNoHand = errors.New("no hand is open")
	// ErrHandNotReady reports a settle before every seat still in is done.
	ErrHandNotReady = errors.New("hand is not ready to settle")
	// ErrBadStake reports a stake below 1.
	ErrBadStake = errors.New("invalid stake")
	// ErrBadSeats reports a hand with fewer than two seats or a repeated seat.
	ErrBadSeats = errors.New("invalid seats for a hand")
	// ErrNotInHand reports a seat that is not in the open hand.
	ErrNotInHand = errors.New("seat is not in the hand")
	// ErrNotActive reports a seat that is not the active seat.
	ErrNotActive = errors.New("seat is not the active seat")
	// ErrMustRoll reports a keep with no faces showing.
	ErrMustRoll = errors.New("seat must roll first")
	// ErrMustKeep reports a roll while faces are still showing.
	ErrMustKeep = errors.New("seat must keep from the faces showing first")
	// ErrBadDice reports a roll with the wrong number of faces.
	ErrBadDice = errors.New("wrong number of dice")
	// ErrBadFace reports a face outside 1..Sides.
	ErrBadFace = errors.New("face out of range")
	// ErrBadPick reports an index out of range or picked twice.
	ErrBadPick = errors.New("invalid pick")
	// ErrBadZone reports a zone that is neither kept nor rolled.
	ErrBadZone = errors.New("invalid zone")
	// ErrKeepTooFew reports a keep of fewer dice than the rules require.
	ErrKeepTooFew = errors.New("must keep more dice")
	// ErrBadAmount reports a pot amount below 1, or a take above the pot.
	ErrBadAmount = errors.New("invalid amount")
	// ErrInvalidData reports persisted state rejected by LoadTable (R9).
	ErrInvalidData = errors.New("invalid table data")
)
