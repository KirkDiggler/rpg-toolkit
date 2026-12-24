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

// perCallShape marks the contest as running on the call's path
// ([callOnStatuses]) until the legacy path is deleted at R13.
func (m *contestMachine) perCallShape() {}

// statusPreflight refuses, on the statuses path, a contest whose failure
// costs what that path cannot deliver. On the legacy path it refuses
// nothing.
//
// Errors: a condition or a removal declared over a cast holding
// statuses ([ErrStatusesUnheard]).
func (m *contestMachine) statusPreflight(cast *Participants) error {
	if callShape(cast) != shapeStatuses {
		return nil
	}
	in := m.in
	if in.prepared != nil || in.Application.Ref != (core.Ref{}) || in.Removal != nil {
		return fmt.Errorf("%w: a contest over statuses delivers damage and a move; its condition or removal is not built",
			ErrStatusesUnheard)
	}
	return nil
}
