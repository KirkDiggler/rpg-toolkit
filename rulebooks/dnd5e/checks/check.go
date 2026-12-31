// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package checks

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// Check is the whole of what a check is made with, as a sheet is asked
// what its own gear imposes on it: the ability, and the skill when the
// check is a skill's (empty for a plain ability check). Where the gear
// speaks to a skill, the skill decides: a Stealth check made with another
// ability is still a Stealth check. Both are carried so the question can
// carry an ability-only case (armour worn without proficiency) when a
// slice decides whether that is the gear's fact or a rule.
type Check struct {
	Ability abilities.Ability
	Skill   skills.Skill
}
