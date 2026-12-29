// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"

// GetSubclassGrants returns every grant a subclass gives, each at the class
// level it arrives at, in the same [Grant] shape a class's rows use. A
// subclass with no rows returns nil: what a subclass brings comes only from
// its rows, and one with none brings nothing advancement can apply.
//
// Only the Champion has rows today: Improved Critical at fighter level 3,
// given as the improved_critical status with crit_from 19.
func GetSubclassGrants(sub Subclass) []Grant {
	switch sub {
	case Champion:
		return getChampionGrants()
	default:
		return nil
	}
}

// getChampionGrants is the Champion's rows: Improved Critical at fighter
// level 3, its holder's attacks critical on a 19 or 20.
func getChampionGrants() []Grant {
	return []Grant{{
		Level: 3,
		Statuses: []StatusRef{{
			ID:   refs.Statuses.ImprovedCritical().ID,
			With: map[string]any{"crit_from": 19},
		}},
	}}
}

// GetSubclassGrantsGainedAtLevel returns only the grants a subclass gives AT
// classLevel — the ones whose Level is exactly that class level — the way
// [GetGrantsGainedAtLevel] answers it for a class. classLevel is the level in
// the subclass's class, never the character level.
//
// Returns an empty slice for a level the subclass gives nothing at, and nil
// for a subclass with no rows at all.
func GetSubclassGrantsGainedAtLevel(sub Subclass, classLevel int) []Grant {
	all := GetSubclassGrants(sub)
	if all == nil {
		return nil
	}
	result := make([]Grant, 0)
	for _, grant := range all {
		if grant.Level == classLevel {
			result = append(result, grant)
		}
	}
	return result
}

// SubclassHasGrants reports whether a subclass has any rows. Advancement
// offers only the subclasses that do: a subclass with none would be recorded
// and change nothing on the sheet.
func SubclassHasGrants(sub Subclass) bool {
	return len(GetSubclassGrants(sub)) > 0
}
