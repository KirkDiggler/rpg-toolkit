// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
)

// Numbers is the character's own numbers, by the names a held status reads
// them by ([status.FillFor] and the courier's facts):
//   - "<class>_level" for each class the character has a level in, such as
//     "rogue_level" or "monk_level": its levels in that class. A class it has
//     no level in is left out, never zero, so a status reading it refuses
//     rather than reading level one;
//   - "level": the character's total level;
//   - "<ability>_mod" for each of the six abilities ("str_mod" … "cha_mod"):
//     the modifier of the sheet's score;
//   - "proficiency": the proficiency bonus.
//
// Nothing a held status gives is in it: those are the status's own given
// numbers. Each call returns a new map.
func (c *Character) Numbers() map[string]int {
	levels, _ := c.ClassLevels().Get()
	out := make(map[string]int, len(levels)+2+6)
	for _, level := range levels {
		out[string(level.Class)+"_level"] = level.Levels
	}
	out["level"] = c.GetLevel()
	for _, ability := range abilities.AllAbilities() {
		out[string(ability)+"_mod"] = c.abilityScores.Modifier(ability)
	}
	out["proficiency"] = c.ProficiencyBonus()
	return out
}
