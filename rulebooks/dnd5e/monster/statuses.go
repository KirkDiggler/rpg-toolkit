// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"reflect"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Statuses returns a copy of the statuses this monster holds, as they are
// saved (see [Data.Statuses]). Changing the copy does not change the sheet;
// write a changed list back with [Monster.SetStatuses]. A monster that holds
// none returns nil.
func (m *Monster) Statuses() []status.Data {
	return status.CloneAll(m.statuses)
}

// SetStatuses replaces the statuses this monster holds with a copy of
// statuses, so the caller may keep changing its own list afterwards. The
// sheet does not check them against any game's statuses: it only carries
// them to [Monster.ToData]. It marks the sheet dirty when the new list differs
// from the old one, so a write-back that changed nothing does not make the
// sheet save itself; nil and an empty list are the same.
//
// After the statuses are set, current hit points never exceed the
// maximum they now give: a status that raised the maximum and ended takes
// the hit points above the new maximum with it, and marks the sheet dirty
// (as removing a condition always has). Every writer gets this, the
// courier's write-back and a rest alike. When the maximum cannot be read,
// the cap is skipped and the hit points are left alone: a site's status
// read with no game set ([Monster.ReadStatusesIn]) is unreadable, and capping
// to the base would take hit points the monster rightly has. Statuses that
// are all the rulebook's read the same with or without a game, so they are
// capped either way. A load never caps: a saved sheet keeps its hit
// points until its statuses are set.
func (m *Monster) SetStatuses(statuses []status.Data) {
	next := status.CloneAll(statuses)
	if !reflect.DeepEqual(m.statuses, next) {
		m.statuses = next
		m.dirty = true
	}
	// The cap is skipped when the maximum cannot be read, on purpose: see
	// the godoc. Its error is that reason, not a failure of the write.
	_ = m.capHPAtMaximum()
}
