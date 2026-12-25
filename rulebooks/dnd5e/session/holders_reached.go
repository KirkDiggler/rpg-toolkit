// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

// Reasons a door could not hand a holder in, as the courier's
// HolderNotHandedIn names them.
const (
	// reasonNoSheet is a holder the store does not hold: a player whose
	// sheet is absent, a monster seated with no stat block.
	reasonNoSheet = "no_sheet"
	// reasonUnreadable is a holder whose sheet the store holds and that
	// will not load.
	reasonUnreadable = "unreadable"
)

// heldBy is one holder a door hands the courier and the statuses it
// holds: a member (a player's sheet, a monster's stat block) or a place.
type heldBy struct {
	holder status.Origin
	held   []status.Data
}

// notHandedIn is a holder a handed holder's statuses name that the door
// could not hand in, and why ([reasonNoSheet], [reasonUnreadable]).
type notHandedIn struct {
	holder status.Origin
	reason string
}

// reachOf is who the handed holders' statuses name ([status.HoldersNamed]:
// a hold's reach, a linked copy's giver) that the door passed over, each
// once in the order first named, with the reason skipped gives. It is one
// read, not a walk: every door hands the whole roster, so a named holder
// is handed, passed over, or off the roster. A named holder that is handed
// is not listed; one that is neither handed nor in skipped is off the roster,
// a broken invariant, and is left for the courier, which refuses lazily the
// call that would end or count a link through it. Nor does it load
// anyone: what loads is handed, and the rest is the courier's.
func reachOf(handed []heldBy, skipped map[status.Origin]string) []notHandedIn {
	if len(skipped) == 0 {
		return nil
	}
	var out []notHandedIn
	listed := map[status.Origin]bool{}
	for _, h := range handed {
		for _, named := range status.HoldersNamed(h.holder, h.held) {
			reason, passed := skipped[named]
			if !passed || listed[named] {
				continue
			}
			listed[named] = true
			out = append(out, notHandedIn{holder: named, reason: reason})
		}
	}
	return out
}
