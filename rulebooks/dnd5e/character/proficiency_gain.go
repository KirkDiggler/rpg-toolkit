// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// proficiencyGain is what a level gives a sheet's proficiencies: what its
// rows grant outright (armor, weapons, tools, skills, languages) and what
// its answers chose (skills, tools, languages). It is the one applier:
// creation reads it for the class's level-1 rows and the draft's answers
// ([Draft.levelOneGain]); [Character.Advance] reads it for the rows of the
// level taken and that level's answers. Race and background are creation's
// own sources and are not in it. Saving throws are not a grant kind: they
// come from the class's data at creation, and no row carries one.
type proficiencyGain struct {
	armor     []proficiencies.Armor
	weapons   []proficiencies.Weapon
	tools     []proficiencies.Tool
	skills    []skills.Skill
	languages []languages.Language
	// expertise is each skill an answer raises to expert ([expertOnto]).
	expertise []skills.Skill
}

// gainOf is what grants give outright and what recorded chose, each kind in
// the order given. A proficiency named twice is listed twice; the merge
// onto a sheet holds it once ([proficiencyGain.onto]).
func gainOf(grants []classes.Grant, recorded []choices.ChoiceData) proficiencyGain {
	var g proficiencyGain
	for _, grant := range grants {
		g.armor = append(g.armor, grant.ArmorProficiencies...)
		g.weapons = append(g.weapons, grant.WeaponProficiencies...)
		g.tools = append(g.tools, grant.ToolProficiencies...)
		g.skills = append(g.skills, grant.SkillProficiencies...)
		g.languages = append(g.languages, grant.Languages...)
	}
	for _, choice := range recorded {
		switch choice.Category {
		case shared.ChoiceSkills:
			g.skills = append(g.skills, choice.SkillSelection...)
		case shared.ChoiceToolProficiency:
			g.tools = append(g.tools, choice.ToolSelection...)
		case shared.ChoiceLanguages:
			g.languages = append(g.languages, choice.LanguageSelection...)
		case shared.ChoiceExpertise:
			g.expertise = append(g.expertise, choice.ExpertiseSelection...)
		}
	}
	return g
}

// sheetProficiencies is the proficiencies a sheet holds, as [proficiencyGain]
// adds to them.
type sheetProficiencies struct {
	armor     []proficiencies.Armor
	weapons   []proficiencies.Weapon
	tools     []proficiencies.Tool
	skills    map[skills.Skill]shared.ProficiencyLevel
	languages []languages.Language
}

// onto is held with g added: each proficiency held once, in the order it
// first came; a skill g adds is proficient, and one already held keeps its
// rank (an expert stays expert). held is not changed: the lists and the map
// returned are new.
func (g proficiencyGain) onto(held sheetProficiencies) sheetProficiencies {
	out := sheetProficiencies{
		armor:     addOnce(held.armor, g.armor),
		weapons:   addOnce(held.weapons, g.weapons),
		tools:     addOnce(held.tools, g.tools),
		languages: addOnce(held.languages, g.languages),
		skills:    make(map[skills.Skill]shared.ProficiencyLevel, len(held.skills)+len(g.skills)),
	}
	for skill, rank := range held.skills {
		out.skills[skill] = rank
	}
	for _, skill := range g.skills {
		if _, had := out.skills[skill]; !had {
			out.skills[skill] = shared.Proficient
		}
	}
	expertOnto(out.skills, g.expertise)
	return out
}

// expertOnto raises each of expertise that held already has to expert, in
// place: the one rule creation's compiled skills and a level's both apply.
// A skill held does not have is left out; it is refused before this
// ([expertiseRefusal]).
func expertOnto(held map[skills.Skill]shared.ProficiencyLevel, expertise []skills.Skill) {
	for _, skill := range expertise {
		if _, had := held[skill]; had {
			held[skill] = shared.Expert
		}
	}
}

// expertiseRefusal is why expertise cannot be taken over held, in a
// player's words, or "" when it can: a skill held is not proficient in, one
// it is already expert in, or one skill named twice, the first found in
// the order named.
//
// held is the sheet as the whole level (or creation) leaves it BUT its
// expertise: a level's answers are judged together (rpg-project#1949, call
// 20a), so an expertise may name a skill another answer of the same level
// gives (the College of Lore's three skills at bard 3), in any order. An
// expertise never rests on itself: held carries none, so a skill only the
// expertise names is not proficient. Nothing here depends on the order the
// answers were given.
func expertiseRefusal(expertise []skills.Skill, held map[skills.Skill]shared.ProficiencyLevel) string {
	seen := map[skills.Skill]bool{}
	for _, skill := range expertise {
		rank, had := held[skill]
		switch {
		case !had:
			return choices.ExpertiseNotProficient(skill)
		case rank == shared.Expert:
			return skills.Display(skill) + " is already an expertise; choose another"
		case seen[skill]:
			return skills.Display(skill) + " is chosen for expertise twice; choose another"
		}
		seen[skill] = true
	}
	return ""
}

// levelGain is what the level taken with input gives the sheet's
// proficiencies: its class rows', the rows of the subclass it is taken as
// ([Character.levelSubclass]), and its answers ([gainOf]).
func (c *Character) levelGain(input *AdvanceInput, classLevel int) proficiencyGain {
	grants := slices.Concat(levelRows.grants(input.ClassID, classLevel),
		levelRows.subclassGrants(c.levelSubclass(input), classLevel))
	return gainOf(grants, input.Choices)
}

// checkExpertiseHeld refuses a level whose expertise cannot be taken over
// the sheet the rest of the level leaves ([expertiseRefusal]), in a
// player's words; nothing is changed (rpg-project#1949).
func (c *Character) checkExpertiseHeld(input *AdvanceInput, classLevel int) error {
	gain := c.levelGain(input, classLevel)
	expertise := gain.expertise
	gain.expertise = nil
	words := expertiseRefusal(expertise, gain.onto(c.proficiencies()).skills)
	if words == "" {
		return nil
	}
	return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
		rpgerr.WithMeta("character_id", c.id),
		rpgerr.WithMeta("class", string(input.ClassID)),
		rpgerr.WithMeta("class_level", classLevel),
	}, "%s level %d: %s", input.ClassID, classLevel, words)
}

// addOnce is held followed by each of added it does not already hold, as a
// new slice.
func addOnce[T ~string](held, added []T) []T {
	out := slices.Clone(held)
	if out == nil {
		out = []T{}
	}
	for _, v := range added {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// proficiencies is what the sheet holds, for [proficiencyGain.onto].
func (c *Character) proficiencies() sheetProficiencies {
	return sheetProficiencies{
		armor: c.armorProficiencies, weapons: c.weaponProficiencies, tools: c.toolProficiencies,
		skills: c.skills, languages: c.languages,
	}
}

// setProficiencies puts held on the sheet.
func (c *Character) setProficiencies(held sheetProficiencies) {
	c.armorProficiencies, c.weaponProficiencies, c.toolProficiencies = held.armor, held.weapons, held.tools
	c.skills, c.languages = held.skills, held.languages
}

// checkNothingAlreadyProficient refuses a level whose answers choose a skill,
// tool or language the sheet already holds, naming it. In 2014 a choice
// names something new; the options [Character.NextLevelRequirements] offers
// leave what is held out, so only an answer that ignored them reaches here;
// it runs before the answers are judged, so its words are the ones a player
// reads. A tool is named by its title. What a row grants outright that the
// sheet already holds is not refused: it is held once, and the sheet says so
// ([Character.GrantedTwice]); 2014's "choose another of the same kind" is
// not offered yet.
func (c *Character) checkNothingAlreadyProficient(recorded []choices.ChoiceData, classID classes.Class, classLevel int) error {
	chosen := gainOf(nil, recorded)
	refuse := func(what string) error {
		return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
			rpgerr.WithMeta("character_id", c.id),
			rpgerr.WithMeta("class", string(classID)),
			rpgerr.WithMeta("class_level", classLevel),
		}, "%s level %d: already proficient in %s; choose another", classID, classLevel, what)
	}
	for _, skill := range chosen.skills {
		if _, had := c.skills[skill]; had {
			return refuse(skills.Display(skill))
		}
	}
	for _, tool := range chosen.tools {
		if slices.Contains(c.toolProficiencies, tool) {
			return refuse(toolTitle(tool))
		}
	}
	for _, lang := range chosen.languages {
		if slices.Contains(c.languages, lang) {
			return refuse(languages.Display(lang))
		}
	}
	return nil
}
