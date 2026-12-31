// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// CheckImposed is what the character's own worn gear imposes on check:
// the disadvantage sources it brings, each named for the item, or none
// (rpg-project#2043). It is the gear's own data speaking, the way its
// armour class is ([Character.SheetAC]): worn armour whose
// StealthDisadvantage is set imposes on a Stealth check, and is named as
// the source (its ref, its name, label "armor", the character's id). No
// list of armour names is read, and nothing else imposes today.
//
// The check door appends these to its imposed sources beside the
// situation's, and applies them; the sheet rolls nothing. The skill
// decides, not the ability: a Stealth check made with another ability
// still imposes. The whole check (ability and skill) is asked so the
// question can carry an ability-only case (armour worn without
// proficiency); whether that is the gear's fact or a rule is the call of
// the slice that builds it. Each call returns a new slice, nil when
// nothing imposes.
func (c *Character) CheckImposed(check checks.Check) []dnd5eEvents.RollSource {
	worn := c.GetEquippedSlot(SlotArmor).AsArmor()
	if worn == nil || !worn.StealthDisadvantage || check.Skill != skills.Stealth {
		return nil
	}
	return []dnd5eEvents.RollSource{{
		Ref:      &core.Ref{Module: refs.Module, Type: refs.TypeArmor, ID: worn.ID},
		Name:     worn.Name,
		Label:    "armor",
		SourceID: c.id,
	}}
}

// SkillCheck is one skill as the sheet shows it: the modifier a check in
// it adds, the character's training in it, and what the character's own
// gear imposes on it ([Character.CheckImposed]), shown beside the modifier.
type SkillCheck struct {
	Skill       skills.Skill
	Modifier    int
	Proficiency shared.ProficiencyLevel
	Imposed     []dnd5eEvents.RollSource
}

// SkillChecks is every skill as the sheet shows it, in [skills.List]'s
// order: the provider's answer for a skill row, so a client shows the
// modifier and the disadvantage the character's gear imposes without
// working either out itself. A held status's effect on a check (Guidance,
// exhaustion) is the courier's, read at the roll, and is not here.
func (c *Character) SkillChecks() []SkillCheck {
	all := skills.List()
	out := make([]SkillCheck, 0, len(all))
	for _, skill := range all {
		out = append(out, SkillCheck{
			Skill:       skill,
			Modifier:    c.GetSkillModifier(skill),
			Proficiency: c.SkillProficiency(skill),
			Imposed:     c.CheckImposed(checks.Check{Ability: skills.Ability(skill), Skill: skill}),
		})
	}
	return out
}
