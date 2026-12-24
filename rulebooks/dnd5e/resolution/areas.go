// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// interactionAreas is what one interaction did to the runtime areas, as the
// host applies it: the area a finished cast opens, and the sources whose
// areas end because their concentration ended.
//
// A runtime area and who stands in it are the encounter's. This reads the
// area set the interaction was handed only to say whether an ended
// concentration's caster opened any — a closure that ends nothing is not
// reported — and never asks who is inside one, nor selects one by its spell.
// Closed sources keep the order their concentration ended in, each once.
//
// ended is every caster whose hold ended, in order: on the legacy path the
// maintainer of each concentration-ended fact, on the statuses path the
// holder of each concentrating or spell_lasting that ended
// ([courier.keepersGone]).
func interactionAreas(
	standing []encounter.SightAreaData, ended []string, outcome Outcome,
) (opened []encounter.SightAreaInput, closed []string) {
	for _, caster := range ended {
		if slices.Contains(closed, caster) {
			continue
		}
		if slices.ContainsFunc(standing, func(area encounter.SightAreaData) bool {
			return area.SourceID == caster
		}) {
			closed = append(closed, caster)
		}
	}
	if cast, ok := outcome.(CastOutcome); ok && cast.openedArea != nil {
		opened = append(opened, *cast.openedArea)
	}
	return opened, closed
}

// maintainersOf is the maintainer of each concentration-ended fact, in
// order.
func maintainersOf(facts []dnd5eEvents.ConcentrationEndedEvent) []string {
	out := make([]string, 0, len(facts))
	for _, fact := range facts {
		out = append(out, fact.MaintainerID)
	}
	return out
}
