// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// StepKind names one thing that happened at the table.
type StepKind string

// The closed pass-1 step kinds.
const (
	// StepSat is a player taking a seat.
	StepSat StepKind = "sat"
	// StepLeft is a player leaving the table.
	StepLeft StepKind = "left"
	// StepSatOut is a player asking not to be dealt in.
	StepSatOut StepKind = "sat_out"
	// StepSatIn is a player asking to be dealt in again.
	StepSatIn StepKind = "sat_in"
	// StepDealt is a hand opening; Amount is the pot.
	StepDealt StepKind = "dealt"
	// StepTurn is a seat becoming the active seat.
	StepTurn StepKind = "turn"
	// StepRolled is a seat rolling; Faces are the faces rolled.
	StepRolled StepKind = "rolled"
	// StepKept is a seat keeping dice.
	StepKept StepKind = "kept"
	// StepFolded is a seat leaving the hand with its stake in the pot.
	StepFolded StepKind = "folded"
	// StepOut is a seat put out of the hand because its move failed (the game's
	// OutBelow); Move is the move. It is NEVER a choice: a seat that chooses to
	// leave is StepFolded. Told to everyone, like a fold, and it carries no roll
	// or working.
	StepOut StepKind = "out"
	// StepPaid is coins owed to a seat; Amount is the coins.
	StepPaid StepKind = "paid"
	// StepSettled is the hand closing with its pot paid out.
	StepSettled StepKind = "settled"
	// StepVoided is a hand everyone left; Amount is the coins carried.
	StepVoided StepKind = "voided"
	// StepButton is the button passing to Seat.
	StepButton StepKind = "button"
	// StepCupped is a player's roll going under the cup: the table is told a
	// roll is down, and the faces are told to the roller only.
	StepCupped StepKind = "cupped"
	// StepShown is a roll under the cup coming up in front of the whole table.
	StepShown StepKind = "shown"
	// StepWatched is a seat's Perception roll for the hand; its Total is the
	// seat's score. Told to the watcher.
	StepWatched StepKind = "watched"
	// StepTurned is a seat turning a die under its own cup. Told to the turner.
	StepTurned StepKind = "turned"
	// StepCompared is the turn set against every other seat's score. Record
	// only: no member is told it, guards included.
	StepCompared StepKind = "compared"
	// StepBarred is a member being barred from the table.
	StepBarred StepKind = "barred"
	// StepUnbarred is a bar being lifted.
	StepUnbarred StepKind = "unbarred"
	// StepFined is coins moved from a member to another member or to the pot;
	// Amount is the coins and Payee is who got them.
	StepFined StepKind = "fined"
	// StepCalledOff is a hand closed with no winner and the stakes returned;
	// Amount is the coins returned.
	StepCalledOff StepKind = "called_off"
	// StepClosed is the table closing: it seats no one and deals no hand.
	StepClosed StepKind = "closed"
	// StepReopened is a closed table opening again.
	StepReopened StepKind = "reopened"
	// StepNotDealt is a seat whose creature cannot act sitting a hand out: no
	// stake is taken and no dice are rolled for him. Told to every seat; Seat
	// is who. He keeps his seat and purse.
	StepNotDealt StepKind = "not_dealt"
	// StepNoHand is a deal that opened no hand, because the guards' own
	// answers (that their creatures cannot act) left fewer than two seats.
	// Told to every seat, after a [StepNotDealt] for each seat that sat out;
	// Detail says why in plain words. A caller that sees it knows the deal did
	// not silently do nothing: no hand is open, no coin moved.
	StepNoHand StepKind = "no_hand"
	// StepMoved is what the table did with a guard's answer: Moment is the
	// telling it answered, Detail says in a few words each part made, each
	// part skipped and why, and any fall back to the default keep. RECORD
	// ONLY: nobody is told a guard was asked or what he answered.
	StepMoved StepKind = "moved"
	// StepSpotted is a player seat that beat the cheat being told who turned.
	// Told to that seat alone.
	StepSpotted StepKind = "spotted"
	// StepWatchNext is a seat marking itself, between hands, to watch the next
	// hand. Told to that seat alone: no other seat is told it, and no roll is
	// made yet.
	StepWatchNext StepKind = "watch_next"
	// StepSaved is a seat's saving throw, rolled for a move of an authored game:
	// Seat is who, Move the game's name for the move and Total the save's total,
	// with the working the Checker wrote in Roll. Told to every seat: the table
	// sees who made the move and what they rolled. What the game then did with the total
	// (put the seat out, say) follows as its own steps.
	StepSaved StepKind = "saved"
	// StepSaveWorking is the working the Checker wrote for a save, a sheet's
	// modifiers: Seat, Move and Total as the saved step, and the working in Roll.
	// Told to the saver alone; RECORD ONLY for a guard.
	StepSaveWorking StepKind = "save_working"
	// StepNothingApplied is a change the host made and that applied nothing (a
	// creature immune to the status, or already holding it): Seat is who, Move the
	// move, Detail a fixed sentence naming the kind and what the game wrote. The
	// failed save stands. RECORD ONLY: nobody is told.
	StepNothingApplied StepKind = "nothing_applied"
	// StepStatusRefused is the host refusing a status a failed save asked for:
	// Seat is who, Move the move, Detail the status and the host's reason. The
	// failed save stands. RECORD ONLY: nobody is told.
	StepStatusRefused StepKind = "status_refused"
	// StepGroupResolved is a group step combining the seats' rolls into one
	// result, told to every seat after the last roll of its round: Seat is the
	// winner (empty for a total, or when nobody rolled), Total the result, Method
	// how the rolls were combined (best or total), Target what the result was read
	// against and Met whether it reached the target.
	StepGroupResolved StepKind = "group_resolved"
)

// WalletChange is what the host must add to or take from a player's wallet.
type WalletChange struct {
	Member string `json:"member"`
	Delta  int    `json:"delta"` // copper; negative takes
}

// Step is one thing that happened at the table, for the story.
type Step struct {
	Kind   StepKind `json:"kind"`
	Seat   string   `json:"seat,omitempty"`   // who it is about; the actor for the record
	Faces  []int    `json:"faces,omitempty"`  // rolled: the faces rolled; kept: the faces kept this time
	Kept   []int    `json:"kept,omitempty"`   // kept: every face the seat has kept so far
	Done   bool     `json:"done,omitempty"`   // kept: the seat's hand is complete
	Total  int      `json:"total,omitempty"`  // kept: the seat's total so far; watched: the score; saved: the save's total; compared: the cheat total
	Amount int      `json:"amount,omitempty"` // dealt: the pot; paid: coins paid; voided: coins carried; all copper
	View   View     `json:"view"`             // the table after this step, as this step's audience sees it

	// Told is who this step is told to, by member. Empty means the whole table.
	Told []string `json:"-"`
	// RecordOnly marks a step the record keeps and no one is told. No step of
	// this package sets it; the host passes it on.
	RecordOnly bool            `json:"-"`
	From       int             `json:"from,omitempty"`      // turned: the face before
	To         int             `json:"to,omitempty"`        // turned: the face after
	Payee      string          `json:"payee,omitempty"`     // fined: who got the coins, a member or "pot"
	Die        int             `json:"die,omitempty"`       // turned: which die was turned, counting from 1
	Roll       json.RawMessage `json:"roll,omitempty"`      // watched, turned, save_working: the roll's calculation, as the checker wrote it
	Scores     []SeatScore     `json:"scores,omitempty"`    // compared: every other seat's score and where it came from
	Beaten     []string        `json:"beaten,omitempty"`    // compared: the seats whose score was higher than the cheat, table order
	Spotter    string          `json:"spotter,omitempty"`   // spotted: the seat that beat the cheat and is told
	Shareable  bool            `json:"shareable,omitempty"` // spotted only, and only when the table's sharing is unwritten
	// Note is what the host may leave with those who saw a caught turn: the
	// table's topic, the turner, and every seat that beat the cheat. It is set
	// on the compared step only, which is record only, and it is never written
	// to the step's data: no seat can read it.
	Note *StepNote `json:"-"`
	// Moment is, on a moved step, the telling answered: "dealt" or "rolled".
	Moment string `json:"moment,omitempty"`
	// Detail is, on a moved step, what the table did with the answer, one
	// sentence a part.
	Detail []string `json:"detail,omitempty"`
	// Move is, on a saved step, the game's name for the move the save was made for.
	Move string `json:"move,omitempty"`
	// Slow marks a shown step that came after twice the game's beat, so the
	// table can notice the wait (the lead's placeholder threshold).
	Slow bool `json:"slow,omitempty"`
	// Method is, on a group_resolved step, how the rolls were combined.
	Method string `json:"method,omitempty"`
	// Target is, on a group_resolved step, the shared score the result was read
	// against, as it stood when the verb returned. A target of 0 is left out.
	Target int `json:"target,omitempty"`
	// Met is, on a group_resolved step, whether the result reached the target.
	Met bool `json:"met,omitempty"`
}

// StepNote is a note for the host to leave: Holders come to hold Topic about
// Subject, by sight. Holders are the seats whose score beat the cheat, in table
// order, guards included; Subject is the turner.
type StepNote struct {
	Topic   string
	Subject string
	Holders []string
}

// stepFor maps one event of the game, or of the table itself, to a step,
// without its view. The game's own bookkeeping (a face set, a seat done, the
// hand ready, coins added to or taken from the pot) makes no step: a kept step
// tells a seat done by its Done and Total, and a ready hand settles at once.
// dealer names the seat that opened the hand; table is read for what a seat
// has kept.
func stepFor(e handplay.Event, dealer string, table *handplay.Table) (Step, bool) {
	seat := string(e.Seat)
	switch e.Kind {
	case eventSeatTaken:
		return Step{Kind: StepSat, Seat: seat}, true
	case eventSeatLeft:
		return Step{Kind: StepLeft, Seat: seat}, true
	case handplay.SeatFolded:
		return Step{Kind: StepFolded, Seat: seat}, true
	case handplay.SeatOut:
		return Step{Kind: StepOut, Seat: seat, Move: e.Move}, true
	case handplay.GroupResolved:
		return Step{Kind: StepGroupResolved, Seat: seat, Total: e.Amount, Method: e.Method, Target: e.Target, Met: e.Met}, true
	case handplay.HandOpened:
		return Step{Kind: StepDealt, Seat: dealer, Amount: e.Amount}, true
	case handplay.TurnStarted:
		return Step{Kind: StepTurn, Seat: seat}, true
	case handplay.Rolled:
		return Step{Kind: StepRolled, Seat: seat, Faces: slices.Clone(e.Faces)}, true
	case handplay.Kept:
		st := Step{Kind: StepKept, Seat: seat, Faces: slices.Clone(e.Faces)}
		if hand, err := table.Hand(); err == nil {
			for _, hs := range hand.Seats {
				if hs.Seat == e.Seat {
					st.Kept = slices.Clone(hs.Kept)
					st.Done, st.Total = hs.Done, hs.Total
				}
			}
		}
		return st, true
	case handplay.Paid:
		return Step{Kind: StepPaid, Seat: seat, Amount: e.Amount}, true
	case handplay.Settled:
		return Step{Kind: StepSettled}, true
	case handplay.HandVoided:
		return Step{Kind: StepVoided, Amount: e.Amount}, true
	case handplay.HandCalledOff:
		return Step{Kind: StepCalledOff, Amount: e.Amount}, true
	case eventButtonMoved:
		return Step{Kind: StepButton, Seat: seat}, true
	default:
		return Step{}, false
	}
}
