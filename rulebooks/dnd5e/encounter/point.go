// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import "github.com/KirkDiggler/rpg-toolkit/tools/spatial"

// PointReachable reports whether a selected floor cell is within the supplied
// range and has a clear geometric path from the origin. Runtime sight-only
// volumes do not obstruct this path; they are not solid cover.
func (e *Encounter) PointReachable(from, to spatial.Position, rangeFeet int) bool {
	if e.canvas == nil || rangeFeet <= 0 || !e.canvas.field.isFloor(from) || !e.canvas.field.isFloor(to) {
		return false
	}
	return e.Distance(from, to) <= float64(CellsFromFeet(rangeFeet)) && !e.canvas.IsLineOfSightBlocked(from, to)
}

// RefreshPerception recomputes every roster member's sight after geometry has
// changed. This updates perception only: the caller must record the outcome
// that caused the change before the normal participation pass may close a
// fight or drive another turn. A pre-record refresh must never do that work.
func (e *Encounter) RefreshPerception() error {
	if e.outcome != nil {
		return nil
	}
	_, err := e.rebuildPercepts(e.rosterIDs())
	return err
}

// SeesWithin answers a pointed visibility and reach question from current
// placements, sight ranges and active volumes, for a rule. Unknown members are
// distinguished from a known pair outside sight or reach.
//
// It is also unknown (known false) where a place the host has no say about
// decides the answer ([PlaceVeil.Unsaid], rpg-project#2050): the pair is read
// with every unsaid place veiling everyone, then veiling no one, and when the
// two differ no rule can be answered. An unsaid place off the lane, or a lane
// blocked anyway, leaves the answer known.
func (e *Encounter) SeesWithin(observer, subject MemberID, rangeFeet int) (bool, bool) {
	from, ok := e.canvas.GetEntityPosition(string(observer))
	if !ok {
		return false, false
	}
	to, ok := e.canvas.GetEntityPosition(string(subject))
	if !ok {
		return false, false
	}
	if e.Distance(from, to) > float64(CellsFromFeet(rangeFeet)) {
		return false, true
	}
	ranges, err := e.sightNow()
	if err != nil {
		return false, false
	}
	veils, err := e.veilsOf(ranges, e.sightAreas)
	if err != nil {
		return false, false
	}
	positions := map[MemberID]spatial.Position{observer: from, subject: to}
	seen := e.newSightReach(positions, ranges, veils).Reaches("sight", observer, subject)
	if seen || !veils.anyUnsaid(e.sightAreas) {
		return seen, true
	}
	if e.newSightReach(positions, ranges, veils.saidOnly(e.sightAreas)).Reaches("sight", observer, subject) {
		return false, false
	}
	return false, true
}
