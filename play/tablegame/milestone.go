// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame

import "github.com/KirkDiggler/rpg-toolkit/core"

// MilestoneKind names a boundary a table verb crossed.
type MilestoneKind string

// The closed v1 milestone kind set (design: Milestone).
const (
	// SeatTaken marks a seat sitting down.
	SeatTaken MilestoneKind = "seat_taken"
	// SeatLeft marks a seat leaving the table.
	SeatLeft MilestoneKind = "seat_left"
	// SeatFolded marks a seat leaving the hand with its stake in the pot.
	SeatFolded MilestoneKind = "seat_folded"
	// HandOpened marks a hand opening; Amount is the pot.
	HandOpened MilestoneKind = "hand_opened"
	// TurnStarted marks Seat becoming the active seat.
	TurnStarted MilestoneKind = "turn_started"
	// Rolled marks Seat rolling; Faces are the faces rolled.
	Rolled MilestoneKind = "rolled"
	// Kept marks Seat keeping dice; Faces are the faces kept, in pick order.
	Kept MilestoneKind = "kept"
	// FaceSet marks one die changed: Zone, Index, From and To.
	FaceSet MilestoneKind = "face_set"
	// SeatDone marks Seat keeping its last die; Amount is its total.
	SeatDone MilestoneKind = "seat_done"
	// HandReady marks the hand ready to settle.
	HandReady MilestoneKind = "hand_ready"
	// Paid marks coins owed to Seat; Amount is the coins.
	Paid MilestoneKind = "paid"
	// Settled marks the hand closing with its pot paid out.
	Settled MilestoneKind = "settled"
	// HandVoided marks a hand everyone left; Amount is the coins carried.
	HandVoided MilestoneKind = "hand_voided"
	// ButtonMoved marks the button passing to Seat (zero: no one is seated).
	ButtonMoved MilestoneKind = "button_moved"
	// PotAdded marks coins given to the open hand's pot; Amount is the coins.
	PotAdded MilestoneKind = "pot_added"
	// PotTaken marks coins taken from the open hand's pot; Amount is the coins.
	PotTaken MilestoneKind = "pot_taken"
	// HandCalledOff marks a hand closed with no winner; Amount is the coins
	// returned to the seats dealt in.
	HandCalledOff MilestoneKind = "hand_called_off"
)

// Zone names where a die lies: kept by its seat, or showing from the last roll.
type Zone string

const (
	// ZoneKept is the faces a seat has kept.
	ZoneKept Zone = "kept"
	// ZoneRolled is the faces showing from the last roll and not yet kept.
	ZoneRolled Zone = "rolled"
)

// Milestone is a boundary returned, never published, by the verb that caused
// it, in causal order (R4). Fields a kind does not use are zero.
type Milestone struct {
	Kind   MilestoneKind
	Seat   core.EntityID // zero when not about one seat
	Faces  []int         // Rolled: the faces rolled; Kept: the faces kept; else nil
	Zone   Zone          // FaceSet only
	Index  int           // FaceSet only
	From   int           // FaceSet: the face before
	To     int           // FaceSet: the face after
	Amount int           // HandOpened: the pot; SeatDone: the total; Paid: coins paid; HandVoided: coins carried; PotAdded, PotTaken: the coins; HandCalledOff: coins returned
}
