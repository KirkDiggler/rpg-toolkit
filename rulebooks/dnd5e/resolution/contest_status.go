// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// contest_status.go is the contest door on the statuses path (courier plan
// R8). Its save is the save door's ([requestSave]), so the saver's statuses
// answer it as they answer any save, and its damage is taken on the
// statuses path ([receiveStatusDamage]: the saver is asked damaged, heard
// dropped_to_zero and hurt; no dealer hears damage, as no attack dealt it).
// A condition and a removal are delivered as condition blobs, which a
// statuses cast does not hold, so a contest declaring one is refused before
// anything is rolled.

// doorShapeFor is the contest's shape in a call over cast, decided per
// call: the statuses path when anyone in cast holds a status, the legacy
// path otherwise ([castHoldsStatuses]); [requireShape] still refuses a cast
// carrying both.
func (m *contestMachine) doorShapeFor(cast *Participants) doorShape {
	if castHoldsStatuses(cast) {
		return shapeStatuses
	}
	return shapeLegacy
}

// statusPreflight refuses, on the statuses path, a contest whose failure
// costs what that path cannot deliver. On the legacy path it refuses
// nothing.
//
// Errors: a condition or a removal declared over a cast holding
// statuses ([ErrStatusesUnheard]).
func (m *contestMachine) statusPreflight(cast *Participants) error {
	if m.doorShapeFor(cast) != shapeStatuses {
		return nil
	}
	in := m.in
	if in.prepared != nil || in.Application.Ref != (core.Ref{}) || in.Removal != nil {
		return fmt.Errorf("%w: a contest over statuses delivers damage and a move; its condition or removal is not built",
			ErrStatusesUnheard)
	}
	return nil
}

// statusCourier is cast's courier when its door is on the statuses path,
// so the damage a contest delivers is taken there; nil otherwise.
func statusCourier(cast *Participants) *courier {
	if castHoldsStatuses(cast) {
		return cast.courier
	}
	return nil
}
