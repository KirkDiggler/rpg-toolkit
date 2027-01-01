// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "slices"

// Rulebook is the rulebook's statuses as data: every condition, feature,
// trait and spell effect 5e gives a creature, written as Go values and
// joined into one set, each named by the bare id of the condition it
// replaces. They are the GameInput.Rulebook of every game ([NewGame]) and
// are never saved with a game: a held status saves its id, and the
// definition it names is read from here, so a fix reaches every game (law
// 18).
//
// The order is stable: the standard conditions and actions, exhaustion, the monster
// traits, the barbarian, monk, rogue and champion features, the fighting
// styles, the spells on a creature, and the spells with clocks and
// markers, the cleric's reactions, the bard's marks, the sorcerer's draconic resilience, the races' traits, concentration, a spell's lasting, and
// the statuses a place holds, each family in its own order. Each call returns a new slice.
func Rulebook() []Status {
	return slices.Concat(
		standardStatuses(),
		exhaustionStatuses(),
		traitsStatuses(),
		martialStatuses(),
		stylesStatuses(),
		spellscreatureStatuses(),
		spellsclocksStatuses(),
		clericStatuses(),
		bardStatuses(),
		sorcererStatuses(),
		racesStatuses(),
		concentrationStatuses(),
		lastingStatuses(),
		placesStatuses(),
		sensesStatuses(),
	)
}
