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

// unlockObservationTag names a developer Record receipt, not a player beat
// kind. It has no alpha2 act family. See [Encounter.ReadRecord].
const unlockObservationTag = "unlock_observation"

// unlockLook is explicit provenance for one existing look. It is passed only
// to the unlock's opening look and the final look of the wake it directly
// pays for, never to nested refreshes, or persisted as pending work.
type unlockLook struct {
	door      DoorID
	sourceSeq uint64
	phase     string
}

type unlockObservation struct {
	Schema    int                    `json:"schema"`
	Recipient MemberID               `json:"recipient"`
	SourceSeq uint64                 `json:"source_seq"`
	Phase     string                 `json:"phase"`
	Visible   []spatial.Position     `json:"visible,omitempty"`
	Door      *unlockDoorObservation `json:"door,omitempty"`
}

type unlockDoorObservation struct {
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
	row := unlockObservation{Schema: 1, Recipient: observer, SourceSeq: look.sourceSeq, Phase: look.phase, Visible: visible}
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
			row.Door = &unlockDoorObservation{ID: state.ID, State: state.State,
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
	return e.appendRecordOnly(unlockObservationTag, body, at)
}
