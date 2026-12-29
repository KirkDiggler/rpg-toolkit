// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// heldBy is one holder a door hands the courier and the statuses it
// holds: a member (a player's sheet, a monster's stat block) or a place.
type heldBy struct {
	holder status.Origin
	held   []status.Data
}

// holdersOf is every holder a call hands in, as [reachOf] reads them: the
// call's own sheet (nil for none), each participant, and each place.
func holdersOf(own *character.Data, participants []resolution.Participant, places []resolution.Place) []heldBy {
	out := make([]heldBy, 0, 1+len(participants)+len(places))
	if own != nil {
		out = append(out, heldBy{holder: status.OriginOfMember(own.ID), held: own.Statuses})
	}
	for _, p := range participants {
		switch {
		case p.Character != nil:
			out = append(out, heldBy{holder: status.OriginOfMember(p.Character.ID), held: p.Character.Statuses})
		case p.Monster != nil:
			out = append(out, heldBy{holder: status.OriginOfMember(p.Monster.ID), held: p.Monster.Statuses})
		}
	}
	for _, place := range places {
		out = append(out, heldBy{holder: status.OriginOfPlace(place.ID), held: place.Statuses})
	}
	return out
}

// reachOf is who the handed holders' statuses name ([status.HoldersNamed]:
// a hold's reach, a linked copy's giver) that the door passed over, each
// once in the order first named, with the reason skipped gives: the
// courier's NotHandedIn. It is one read, not a walk: every door hands the
// whole roster, so a named holder is handed, passed over, or off the
// roster. A named holder that is handed is not listed; one that is neither
// handed nor in skipped is off the roster, a broken invariant, and is left
// for the courier, which refuses lazily the call that would end or count a
// link through it ([resolution.ErrHolderNotHandedIn]). Nor does it load
// anyone: what loads is handed, and the rest is the courier's.
//
// The one holder a door passes over is a seated monster with no stat block
// ([Manager.othersPassing], [announcerSeam.boundaryCastPassing]): a seated
// player whose sheet is absent is refused when the write verb opens, so
// the reason is always [resolution.NotHandedInNoSheet]. Only the doors a
// verb reaches with one seated and where an ending can run through it name
// it: depart (End), a short rest, the boundary, and a check with its resume
// (an answer that takes a die a passed-over monster gave ends the copy
// through it). Every other door names nobody (the table's rolls, a death
// save, equip, Join's and Launch's rests, the table's payment): nothing at
// the door can end a reach, or no verb reaches it with one seated. A
// reached holder such a door could not hand in refuses the call
// ([holderNotHandedIn]).
func reachOf(handed []heldBy, skipped map[status.Origin]resolution.NotHandedInReason) []resolution.HolderNotHandedIn {
	if len(skipped) == 0 {
		return nil
	}
	var out []resolution.HolderNotHandedIn
	listed := map[status.Origin]bool{}
	for _, h := range handed {
		for _, named := range status.HoldersNamed(h.holder, h.held) {
			reason, passed := skipped[named]
			if !passed || listed[named] {
				continue
			}
			listed[named] = true
			out = append(out, resolution.HolderNotHandedIn{ID: named.ID, Reason: reason})
		}
	}
	return out
}

// notHandedIn is [reachOf] over what a call hands in: own (nil for none),
// others and places, against who the door passed over.
func notHandedIn(
	own *character.Data, others []resolution.Participant, places []resolution.Place,
	passed map[status.Origin]resolution.NotHandedInReason,
) []resolution.HolderNotHandedIn {
	return reachOf(holdersOf(own, others, places), passed)
}

// logReachDropped tells the host, one structured warning per drop, every
// reach a call let go of because a holder was not handed in
// ([resolution.ReachDrop]): the holder kept a copy (or a giver a hold) the
// call could not reach, so the host's own record of that holder is out of
// step until it is repaired. THE HOST'S LOG AND NOBODY ELSE'S, as a table's
// host fault is ([Manager.logFaults]): no player can repair a sheet the
// store cannot hand in, and no record, act or read carries it.
func (m *Manager) logReachDropped(seam string, drops []resolution.ReachDrop) {
	for _, drop := range drops {
		m.log().Warn("reach dropped",
			"seam", seam, "holder", drop.Holder, "giver", drop.Giver, "link", drop.Link,
			"status", drop.Status, "reason", string(drop.Reason))
	}
}
