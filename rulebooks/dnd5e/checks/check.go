// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package checks

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// Check is the whole of what a check is made with, as a sheet is asked
// what its own gear imposes on it: the ability, and the skill when the
// check is a skill's (empty for a plain ability check). Both are carried
// so a rule on the ability alone (armour worn without proficiency: a
// Strength or Dexterity check) can answer from the same question.
type Check struct {
	Ability abilities.Ability
	Skill   skills.Skill
}
