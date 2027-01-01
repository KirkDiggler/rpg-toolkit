// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// Numbers is the monster's own numbers, by the names a held status reads
// them by ([status.FillFor] and the courier's facts): "<ability>_mod" for
// each of the six abilities ("str_mod" … "cha_mod"), the modifier of the
// stat block's score, "proficiency", the stat block's proficiency
// bonus, and "half_proficiency", half of it rounded down
// (status.NumberHalfProficiency), as a character has them.
//
// A stat block has no class levels and no character level, so neither
// "<class>_level" nor "level" is in it: a status that reads one refuses on a
// monster rather than reading level one, as [Monster.ClassLevels] answers
// known-and-empty. Each call returns a new map.
func (m *Monster) Numbers() map[string]int {
	return numbersOf(m.abilityScores, m.proficiencyBonus)
}

// numbersOf is a stat block's numbers ([Monster.Numbers]) from its scores
// and proficiency bonus, for a live sheet and a saved one alike.
func numbersOf(scores shared.AbilityScores, proficiency int) map[string]int {
	out := make(map[string]int, 6+2)
	for _, ability := range abilities.AllAbilities() {
		out[string(ability)+"_mod"] = scores.Modifier(ability)
	}
	out["proficiency"] = proficiency
	out["half_proficiency"] = proficiency / 2
	return out
}
