// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// The ids of the rulebook's senses: the statuses a creature holds for the
// senses its stat block or its race lists, each given with its range in
// feet as [NumberFeet]. A sense is held, never cast: it has no ending.
const (
	// DarkvisionID is darkvision: sees through natural darkness
	// ([VeilDarkness]) for its feet, and not through a Darkness spell's.
	DarkvisionID = "darkvision"
	// BlindsightID is blindsight: perceives without sight ([VeilAny]) for
	// its feet, so it sees through every veil there, Fog Cloud's too, and
	// still perceives that far when blinded ([SheetRead.WithoutSight]).
	BlindsightID = "blindsight"
	// BlindsightOnlyID is blindsight with "blind beyond this radius": the
	// holder perceives only by blindsight, so it cannot see ([CanSee]) and
	// perceives no farther than its feet ([SheetRead.SightFeet]), the
	// animated armor's.
	BlindsightOnlyID = "blindsight_only"
	// TruesightID is truesight: sees through natural and magical darkness
	// ([VeilDarkness], [VeilMagicalDarkness]) for its feet.
	TruesightID = "truesight"
)

// sensesStatuses is the rulebook's senses: darkvision, blindsight,
// blindsight_only and truesight. Each reads its range from [NumberFeet],
// which only its giving supplies, so a sense given without a range is
// refused. Again is Stack: a creature given one sense twice (a race's
// darkvision and a later one) holds both, and [ReadVeils] reads the
// farther. Tremorsense is not here: it perceives what touches the ground,
// a fact about each creature perceived rather than a veil a place holds,
// which [SeesThrough] cannot say.
func sensesStatuses() []Status {
	sees := func(veil Veil) Do { return SeesThrough{Veil: veil, FeetFrom: NumberFeet} }
	sense := func(id, title, detail string, fx ...Effect) Status {
		return Status{Name: id, Title: title, Detail: detail, Again: effects.Stack, Effects: fx}
	}
	onSight := func(dos ...Do) Effect { return Effect{Name: "sees", On: []effects.Subject{Sight}, Do: dos} }
	return []Status{
		sense(DarkvisionID, "Darkvision",
			"Sees in natural darkness within its range, though not in magical darkness.",
			onSight(sees(VeilDarkness))),
		sense(BlindsightID, "Blindsight",
			"Perceives its surroundings without sight within its range: through fog, darkness and blindness.",
			onSight(sees(VeilAny))),
		sense(BlindsightOnlyID, "Blindsight",
			"Perceives its surroundings only without sight, within its range, and is blind beyond it.",
			onSight(sees(VeilAny)),
			Effect{Name: "sightless", On: []effects.Subject{Can}, Do: []Do{Cannot{What: []effects.Value{CanSee}}}}),
		sense(TruesightID, "Truesight",
			"Sees in natural and magical darkness within its range.",
			onSight(sees(VeilDarkness), sees(VeilMagicalDarkness))),
	}
}
