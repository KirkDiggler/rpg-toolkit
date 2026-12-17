// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import "github.com/KirkDiggler/rpg-toolkit/core"

// EventKind names something that happened at the table. The strings are the
// ones the dice game's milestones carried, so a layer that records them reads
// the same vocabulary.
type EventKind string

// The event kinds.
const (
	// HandOpened marks the hand opening; Amount is the pot.
	HandOpened EventKind = "hand_opened"
	// TurnStarted marks Seat becoming the one to act.
	TurnStarted EventKind = "turn_started"
	// Rolled marks Seat rolling; Faces are the faces rolled.
	Rolled EventKind = "rolled"
	// Kept marks Seat keeping pieces; Faces are the faces kept, in pick order.
	Kept EventKind = "kept"
	// FaceSet marks one piece changed: Zone is the place, Index the piece, From
	// and To the faces before and after.
	FaceSet EventKind = "face_set"
	// SeatDone marks Seat's go over; Amount is its total.
	SeatDone EventKind = "seat_done"
	// HandReady marks the hand waiting on its settle.
	HandReady EventKind = "hand_ready"
	// Paid marks coins owed to Seat at the settle; Amount is the coins.
	Paid EventKind = "paid"
	// Settled marks the hand closing with its pot paid out.
	Settled EventKind = "settled"
	// HandVoided marks a hand everyone left; Amount is the coins carried.
	HandVoided EventKind = "hand_voided"
	// PotAdded marks coins given to the open hand's pot; Amount is the coins.
	PotAdded EventKind = "pot_added"
	// PotTaken marks coins taken from the open hand's pot; Amount is the coins.
	PotTaken EventKind = "pot_taken"
	// HandCalledOff marks a hand closed with no winner; Amount is the coins
	// returned to the seats dealt in.
	HandCalledOff EventKind = "hand_called_off"
	// SeatFolded marks Seat leaving the hand with its stake in the pot.
	SeatFolded EventKind = "seat_folded"
	// SeatOut marks Seat put out of the hand because the ask of its move Move
	// failed (the game's OutBelow). It is never a choice: a seat that chooses to
	// leave is SeatFolded. Like a fold, the stake stays in the pot and the seat
	// leaves the clock.
	SeatOut EventKind = "seat_out"
	// HandClosed marks a hand whose steps ended with no settle: the game waits on
	// the next hand, and the board and the clock are gone. A hand that settles
	// is Settled, one everyone left HandVoided, one called off HandCalledOff.
	HandClosed EventKind = "hand_closed"
	// GroupResolved marks a group step combining the seats' answers: Seat is the
	// winner (none for a total, or when nobody answered), Amount the result, Score
	// the score the answers were read from, Method how they were combined, Target
	// the shared score the result was read against (its value when read), and Met whether it reached it.
	GroupResolved EventKind = "group_resolved"
)

// Event is something that happened, returned in causal order and never
// published. Fields a kind does not use are zero. Faces and From and To count
// from 1; Index counts from 0.
type Event struct {
	Kind   EventKind
	Seat   core.EntityID
	Move   string // SeatOut: the move whose ask failed
	Faces  []int
	Zone   string
	Index  int
	From   int
	To     int
	Amount int
	Score  string // GroupResolved: the score the answers were read from
	Method string // GroupResolved: best or total
	Target int    // GroupResolved: the target the result was read against
	Met    bool   // GroupResolved: the result reached the target
}
