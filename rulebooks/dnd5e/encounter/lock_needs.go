// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import "slices"

// LockWays is what one member faces at one door's lock now.
type LockWays struct {
	// Open are the rolled ways the member may try: those that need nothing,
	// and those whose needed thing the member holds. In the order written.
	Open []CheckApproach

	// Missing are the things that would open a shut rolled way, one per
	// distinct prop, in the order written, each with its words.
	Missing []HeldKey
}

// LockWaysFor answers, for a door that is locked now, which rolled ways a
// member may try and which are shut to them for want of a thing carried
// (rpg-project#1812). It reads the same fold [Encounter.HeldKeyFor] reads
// ([Encounter.heldPropsOf]), writes nothing and asks no host. Key ways are in
// neither list. False for an unknown door, an open door or a door with no lock.
func (e *Encounter) LockWaysFor(member MemberID, door DoorID) (LockWays, bool) {
	d, ok := e.doorsByID[door]
	if !ok {
		return LockWays{}, false
	}
	lock, locked := d.state.Lock()
	if !locked {
		return LockWays{}, false
	}
	held := e.heldPropsOf(member)
	var out LockWays
	var seen []string
	for _, way := range lock.Checks() {
		if way.Needs == "" || slices.Contains(held, PropID(way.Needs)) {
			out.Open = append(out.Open, way)
			continue
		}
		if slices.Contains(seen, way.Needs) {
			continue
		}
		seen = append(seen, way.Needs)
		out.Missing = append(out.Missing, HeldKey{Key: way.Needs, Label: e.propLabel(PropID(way.Needs))})
	}

	return out, true
}
