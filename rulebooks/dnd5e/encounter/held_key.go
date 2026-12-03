// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import "slices"

// HeldKey is a key a member holds that opens a door's lock.
type HeldKey struct {
	// Key is the key's id: the holdable prop's id a lock's key way names.
	Key string

	// Label is the prop's own words from its scene node, empty when it has none.
	Label string
}

// HeldKeyFor is the first key of a door's lock, in the order written, that a
// member holds now, and its words: THE SCENE ANSWERS FOR A KEY (rpg-project#1492),
// the holding this module already keeps in its journal, with no host asked and no
// sheet read. It reads the same fold [TriggerHolds] reads ([Encounter.heldPropsOf])
// and writes nothing. A door with no lock, an open door, a lock with no key way,
// an unknown door, a member who holds none of its keys: the zero [HeldKey] and
// false. Label is the prop's own words from its scene node, empty when it has
// none, so a host can say "You unlock it with the Brass key."
func (e *Encounter) HeldKeyFor(member MemberID, door DoorID) (HeldKey, bool) {
	d, ok := e.doorsByID[door]
	if !ok {
		return HeldKey{}, false
	}
	lock, locked := d.state.Lock()
	if !locked {
		return HeldKey{}, false
	}
	held := e.heldPropsOf(member)
	for _, key := range lock.Keys() {
		if !slices.Contains(held, PropID(key)) {
			continue
		}

		return HeldKey{Key: key, Label: e.propLabel(PropID(key))}, true
	}

	return HeldKey{}, false
}

// propLabel is a prop's words from its scene node, or "".
func (e *Encounter) propLabel(id PropID) string {
	for _, p := range e.field.propPresentations {
		if p.ID == id {
			return p.Label
		}
	}

	return ""
}
