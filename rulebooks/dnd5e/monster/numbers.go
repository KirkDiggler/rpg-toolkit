// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
)

// Numbers is the monster's own numbers, by the names a held status reads
// them by ([status.FillFor] and the courier's facts): "<ability>_mod" for
// each of the six abilities ("str_mod" … "cha_mod"), the modifier of the
// stat block's score, and "proficiency", the stat block's proficiency
// bonus.
//
// A stat block has no class levels and no character level, so neither
// "<class>_level" nor "level" is in it: a status that reads one refuses on a
// monster rather than reading level one, as [Monster.ClassLevels] answers
// known-and-empty. Each call returns a new map.
func (m *Monster) Numbers() map[string]int {
	out := make(map[string]int, 6+1)
	for _, ability := range abilities.AllAbilities() {
		out[string(ability)+"_mod"] = m.abilityScores.Modifier(ability)
	}
	out["proficiency"] = m.proficiencyBonus
	return out
}
