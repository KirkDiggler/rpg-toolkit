// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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
// it adds, the character's training in it, what her held statuses add to
// it, each by name ([Character.CheckBonuses]), what of theirs only the roll
// can say, named, and what the character's own gear imposes on it
// ([Character.CheckImposed]), shown beside the modifier.
type SkillCheck struct {
	Skill skills.Skill
	// Modifier is the whole number a check in the skill adds: the ability
	// modifier, the proficiency bonus at her training, and Bonuses.
	Modifier    int
	Proficiency shared.ProficiencyLevel
	// Bonuses are what her held statuses add to a check in the skill, by
	// the status and its title ("Jack of All Trades", +1), in the order
	// held; already in Modifier.
	Bonuses []status.Sourced
	// Left is what her held statuses do to a check in the skill that only
	// the roll can say, named and not in Modifier ([status.CheckRead].Left):
	// a penalty when she is seen, a die. Empty, Modifier is exactly what
	// the roll adds before its modes and offers.
	Left    []status.LeftToRoll
	Imposed []dnd5eEvents.RollSource
}

// SkillChecks is every skill as the sheet shows it, in [skills.List]'s
// order: the provider's answer for a skill row, so a client shows the
// modifier, what adds to it and the disadvantage the character's gear
// imposes without working any of them out itself.
//
// A held status's flat bonus on a check is shown here, by name, from the
// same question the roll asks ([Character.CheckBonuses], [status.Check]):
// Jack of All Trades on every skill she is not proficient in. What of a
// status's only the roll can say is named on the row (Left). What is read
// only at the roll and not named is an offer on the d20 seen (Guidance,
// Bardic Inspiration) and a mode (exhaustion's disadvantage, rage's
// advantage on Strength).
//
// Errors: the held statuses cannot be read ([Character.CheckBonuses]).
func (c *Character) SkillChecks() ([]SkillCheck, error) {
	all := skills.List()
	out := make([]SkillCheck, 0, len(all))
	for _, skill := range all {
		read, err := c.skillBonuses(skill)
		if err != nil {
			return nil, err
		}
		out = append(out, SkillCheck{
			Skill:       skill,
			Modifier:    c.GetSkillModifier(skill) + sumSourced(read.Bonuses),
			Proficiency: c.SkillProficiency(skill),
			Bonuses:     read.Bonuses,
			Left:        read.Left,
			Imposed:     c.CheckImposed(checks.Check{Ability: skills.Ability(skill), Skill: skill}),
		})
	}
	return out, nil
}

// CheckBonuses is what the character's held statuses do to an ability
// check with ability, made with or without her proficiency bonus: each
// status's flat bonus, by title, in the order held, and, named, what only
// the roll can say ([status.CheckRead]). It asks the held statuses the
// question the roll asks them ([status.CheckFacts], [status.Check]), over
// the game the host gave the sheet or the rulebook's, so what the sheet
// shows is what the roll adds, from the one effect.
//
// What only the roll can say (an effect gated on a fact the sheet is not
// asked, a die) is not counted and is named, by itself; the others still
// show ([status.Game.ReadCheck]).
//
// Errors: the held statuses cannot be read (one the reading game does not
// have, [status.ErrNotInGame]; a step reading a number the sheet lacks).
func (c *Character) CheckBonuses(ability abilities.Ability, proficient bool) (status.CheckRead, error) {
	facts := status.CheckFacts(status.Ability(ability), proficient)
	if c.statusGame == nil {
		return status.RulebookCheck(c.statuses, c.Numbers(), facts)
	}
	return c.statusGame.ReadCheck(c.statuses, c.Numbers(), facts)
}

// skillBonuses is [Character.CheckBonuses] for a check in skill: its
// ability, and whether her training in it adds her proficiency bonus
// (proficient or expert).
func (c *Character) skillBonuses(skill skills.Skill) (status.CheckRead, error) {
	return c.CheckBonuses(skills.Ability(skill), c.SkillProficiency(skill) != shared.NotProficient)
}

// sumSourced is the amounts of bonuses, added.
func sumSourced(bonuses []status.Sourced) int {
	total := 0
	for _, b := range bonuses {
		total += b.Amount
	}
	return total
}
