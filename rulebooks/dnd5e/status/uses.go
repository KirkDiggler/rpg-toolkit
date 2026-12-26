// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "fmt"

// UsesOf is the uses a creature has left of the status id it holds, and
// how many it holds at most: the status's own "uses" pool ([NumberUses]),
// read from held (its saved statuses) as g loads it. That pool is the
// feature's one count: the courier spends it when an offer costs a use,
// and the status's own long-rest fill refills it. A sheet's row for the
// feature is read here, never from a second count on the sheet.
//
// held is false when the creature holds no status id. It fails when the
// held copy does not load in g, when the loaded status is inert (g cannot
// play it; one gone from the world's list is [ErrNotInGame], in the
// list's words, as [Game.Give] refuses it), and when the status has no
// "uses" pool.
func (g *Game) UsesOf(held []Data, id string) (left, most int, holds bool, err error) {
	saved, ok := Find(held, id)
	if !ok {
		return 0, 0, false, nil
	}
	out, err := g.Load(&LoadInput{Saved: saved})
	if err != nil {
		return 0, 0, true, fmt.Errorf("status: held %q does not load: %w", id, err)
	}
	switch why, inert := InertOf(out.Status); {
	case why == InertGone:
		return 0, 0, true, errNotOnTheList{id: id}
	case inert:
		return 0, 0, true, fmt.Errorf("status: held %q is inert (%s)", id, why)
	}
	uses, ok := out.Status.Resources[NumberUses]
	if !ok {
		return 0, 0, true, fmt.Errorf("status %q has no %q pool", id, NumberUses)
	}
	return uses.Have, uses.Max, true, nil
}
