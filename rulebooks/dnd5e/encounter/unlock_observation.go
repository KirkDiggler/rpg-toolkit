// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// UnlockObservationTag names a developer Record receipt, not a player beat
// kind. It has no alpha2 act family. See [Encounter.ReadRecord].
const UnlockObservationTag = "unlock_observation"

// unlockLook is explicit provenance for an existing look: the opening, the
// final look of its paid wake, or a seat's re-look on perceiving this same
// door open. It is never ambient or persisted across commands.
type unlockLook struct {
	door      DoorID
	sourceSeq uint64
	phase     string

	// A re-look belongs only to the seat newly told about this door, even if
	// rebuild visits another observer. Snapshot inside the pass, but append
	// after the reveal has been told rather than backdating its testimony.
	revealSeat MemberID
	revealBody json.RawMessage
	revealAt   uint64

	// Read only by the sight marker writer for this pass. It is replaced on
	// each rebuild and is never carried across a save or an unrelated look.
	replaySight    map[MemberID]UnlockReplaySight
	replayEvidence *[]uint64 // shared with the same operation’s nested reveal looks
}

func newUnlockLook(door DoorID) *unlockLook {
	return &unlockLook{door: door, phase: "opening", replayEvidence: new([]uint64)}
}

func (look *unlockLook) forReveal(seat MemberID) *unlockLook {
	return &unlockLook{door: look.door, sourceSeq: look.sourceSeq, phase: look.phase,
		revealSeat: seat, replayEvidence: look.replayEvidence}
}

// UnlockObservation is a private recipient look at a keyed cut, never an audience grant.
type UnlockObservation struct {
	Schema    int                    `json:"schema"`
	Recipient MemberID               `json:"recipient"`
	SourceSeq uint64                 `json:"source_seq"`
	Phase     string                 `json:"phase"`
	Visible   []spatial.Position     `json:"visible,omitempty"`
	Door      *UnlockDoorObservation `json:"door,omitempty"`
}

// UnlockDoorObservation is the observed state, currency and time of the target door.
type UnlockDoorObservation struct {
	ID         DoorID               `json:"id"`
	State      DoorStateKind        `json:"state"`
	CurrentVia []perception.Channel `json:"current_via"`
	At         uint64               `json:"at"`
}

// retainUnlockObservation records the seat's own answer at this look, not a
// read of the live door. A nil visible set means the existing sweep skipped;
// it does not teach an empty map. A held door can be remembered (no current
// channels), while a door still withheld cannot be named at all.
func (e *Encounter) retainUnlockObservation(look *unlockLook, observer MemberID, visible []spatial.Position, at uint64) error {
	row := UnlockObservation{Schema: 1, Recipient: observer, SourceSeq: look.sourceSeq, Phase: look.phase, Visible: visible}
	if !e.hiddenDoorTo(observer, look.door) {
		held, err := e.intelLog.On(sightMember(observer), sightDoor(look.door))
		if err != nil && !errors.Is(err, perception.ErrNotHeld) {
			return fmt.Errorf("unlock observation: %w", err)
		}
		if err == nil && held.Channel == perception.Sight {
			// Project only these four fields. The held payload also carries
			// geometry and lock approaches, neither of which is a receipt.
			var state struct {
				ID    DoorID        `json:"id"`
				State DoorStateKind `json:"state"`
			}
			if err := json.Unmarshal(held.Payload, &state); err != nil {
				return fmt.Errorf("unlock observation door testimony: %w", ErrInvalidData)
			}
			row.Door = &UnlockDoorObservation{ID: state.ID, State: state.State,
				CurrentVia: append([]perception.Channel{}, held.CurrentVia...), At: held.Observed}
		}
	}
	if row.Visible == nil && row.Door == nil {
		return nil
	}
	body, err := json.Marshal(row)
	if err != nil {
		return fmt.Errorf("unlock observation: %w", err)
	}
	if look.revealSeat != "" {
		look.revealBody, look.revealAt = body, at
		return nil
	}
	return e.appendReplayEvidence(look, UnlockObservationTag, body, at)
}
