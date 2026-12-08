// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import "errors"

// Sentinel errors are the module's error vocabulary. Every returned error
// wraps at least one of these; callers dispatch with errors.Is.
var (
	// ErrNilInput reports a nil *XxxInput (R3).
	ErrNilInput = errors.New("nil input")
	// ErrUnknownWord reports a step word, test kind, winner rule or tie rule
	// outside the closed lists (R20); the message names it and lists what may
	// be written.
	ErrUnknownWord = errors.New("word is not in the closed list")
	// ErrBadDefinition reports a definition that contradicts itself: a name
	// used twice, or a name that points at no score.
	ErrBadDefinition = errors.New("invalid definition")
	// ErrBadPlayer reports a zero or repeated player, or a missing one where a
	// verb needs a player.
	ErrBadPlayer = errors.New("invalid player")
	// ErrNotOffered reports a move that is not offered to this player now.
	ErrNotOffered = errors.New("move is not offered")
	// ErrWaiting reports a verb refused because an ask is open and waits on
	// its answer.
	ErrWaiting = errors.New("waiting on an ask")
	// ErrNoAsk reports an answer to an ask that is not open.
	ErrNoAsk = errors.New("no such ask is open")
	// ErrNotNow reports a verb that is not what the game is waiting on; the
	// message names the wait's kind. An ask that is open also wraps ErrWaiting.
	ErrNotNow = errors.New("not what the game is waiting on")
	// ErrNoUses reports a move whose uses score is spent. It is wrapped
	// together with ErrNotOffered, so the reason stays readable.
	ErrNoUses = errors.New("no uses left")
	// ErrNotInGame reports a player who is not playing, or has folded.
	ErrNotInGame = errors.New("player is not in the game")
	// ErrInvalidData reports state no verb can produce, or a count a test
	// reads that the caller did not hand in.
	ErrInvalidData = errors.New("invalid data")
)
