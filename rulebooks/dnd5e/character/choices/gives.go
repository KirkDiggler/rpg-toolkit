// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
)

// GivenKind is what kind of part a [Given] is.
type GivenKind string

const (
	// GivenFeature is a feature a row gives (the Berserker's Frenzy).
	GivenFeature GivenKind = "feature"
	// GivenStatus is a status a row gives to hold (Improved Critical).
	GivenStatus GivenKind = "status"
	// GivenSpell is a spell or cantrip given outright (a domain spell).
	GivenSpell GivenKind = "spell"
	// GivenProficiency is an armour, weapon, tool or skill proficiency.
	GivenProficiency GivenKind = "proficiency"
	// GivenLanguage is a language given outright (the rogue's Thieves'
	// Cant): it plays, because it is known.
	GivenLanguage GivenKind = "language"
	// GivenChoice is a choice the giving adds to the level (the Knowledge
	// Domain's two skills): it plays, because it is asked.
	GivenChoice GivenKind = "choice"
)

// Given is one part of what an offer gives, as a player reads it, and
// whether it plays (rpg-project#2081). It is DERIVED from the rows the
// level gives ([Gives]), never written beside them, so an offer cannot say
// one thing and the level give another.
type Given struct {
	// Kind is what kind of part it is.
	Kind GivenKind `json:"kind"`
	// Ref is the part's identifier as its row names it: a status's id, a
	// feature's ref, a spell's id, a proficiency's id, a choice's id.
	Ref string `json:"ref"`
	// Title is the part in a player's words: the status's title, the
	// feature's name, the spell's name, the proficiency's name, the
	// choice's label.
	Title string `json:"title"`
	// Plays is false for a part that is given but does nothing yet: a mark
	// whose words begin "Not yet implemented.", a feature on the
	// not-in-play list, a spell not yet implemented. A part the rulebook
	// cannot describe does not play either, and is said by its Ref.
	Plays bool `json:"plays"`
}

// GivesInput is what [Gives] derives from: the grants a level gives and,
// for a subclass chosen at creation, its modifications.
type GivesInput struct {
	// Grants are the rows the level gives, in order.
	Grants []classes.Grant
	// Modifications are a subclass's creation modifications, or nil: what
	// they give outright at Level and the choices they add.
	Modifications *SubclassModifications
	// Level is the class level the modifications are read at: their
	// domain spells granted at that level.
	Level int
}

// Gives is what in is said to give, part by part, in the order a player
// reads it: each row's features, statuses, spells and proficiencies, then
// what the modifications give at the level (spells and cantrips, armour,
// weapons, tools, skills) and the choices they add. A pool is not a part:
// it is what a feature or status spends, and it has no title yet
// (rpg-project#2079).
//
// It is the one derivation an offer and a sheet both read: a subclass offer
// ([SubclassGives]) and the subclass a sheet holds. It never fails: a part
// the rulebook cannot describe is said by its Ref and does not play, and
// the sweep over every offered subclass refuses that.
func Gives(in *GivesInput) []Given {
	if in == nil {
		return nil
	}
	var out []Given
	for _, grant := range in.Grants {
		for _, f := range grant.Features {
			out = append(out, givenFeature(f.Ref))
		}
		for _, st := range grant.Statuses {
			out = append(out, givenStatus(st.ID))
		}
		for _, sp := range grant.Spells {
			out = append(out, givenSpell(spellIDOf(sp.Ref)))
		}
		for _, armor := range grant.ArmorProficiencies {
			out = append(out, givenArmor(string(armor)))
		}
		for _, weapon := range grant.WeaponProficiencies {
			out = append(out, givenWeapon(string(weapon)))
		}
		for _, tool := range grant.ToolProficiencies {
			out = append(out, givenTool(string(tool)))
		}
		for _, skill := range grant.SkillProficiencies {
			out = append(out, Given{Kind: GivenProficiency, Ref: string(skill), Title: skillTitle(skill), Plays: true})
		}
		for _, language := range grant.Languages {
			out = append(out, Given{Kind: GivenLanguage, Ref: string(language), Title: languages.Display(language), Plays: true})
		}
	}
	return append(out, modificationGives(in.Modifications, in.Level)...)
}

// SubclassGives is what sub gives at classLevel: its row at that level
// ([classes.GetSubclassGrantsGainedAtLevel]) and, when its class chooses it
// at creation, its creation modifications' parts for that level (a
// domain's spells at 1, 3 and 5). It is what a subclass offer says, and
// what the sheet says for the subclass it holds at each level taken.
func SubclassGives(sub classes.Subclass, classLevel int) []Given {
	in := &GivesInput{Grants: classes.GetSubclassGrantsGainedAtLevel(sub, classLevel), Level: classLevel}
	if data := classes.ClassData[classes.SubclassParent(sub)]; data != nil && data.SubclassLevel == 1 {
		in.Modifications = GetSubclassModifications(sub)
	}
	return Gives(in)
}

// modificationGives is what mods give at level: the domain spells granted
// at that level and, at creation (level 1), the rest of what they give
// outright, then the choices they add, each said by its label.
func modificationGives(mods *SubclassModifications, level int) []Given {
	if mods == nil {
		return nil
	}
	var out []Given
	for _, grant := range mods.GrantedSpells {
		if grant.Level != level {
			continue
		}
		for _, sp := range grant.Spells {
			out = append(out, givenSpell(string(sp)))
		}
	}
	if level != 1 {
		return out
	}
	for _, cantrip := range mods.GrantedCantrips {
		out = append(out, givenSpell(cantrip))
	}
	for _, armor := range mods.GrantedProficiencies.Armor {
		out = append(out, givenArmor(string(armor)))
	}
	for _, weapon := range mods.GrantedProficiencies.Weapons {
		out = append(out, givenWeapon(string(weapon)))
	}
	for _, tool := range mods.GrantedProficiencies.Tools {
		out = append(out, givenTool(string(tool)))
	}
	for _, skill := range mods.GrantedProficiencies.Skills {
		out = append(out, Given{Kind: GivenProficiency, Ref: string(skill), Title: skillTitle(skill), Plays: true})
	}
	for _, req := range mods.AdditionalCantrips {
		out = append(out, givenChoice(string(req.ID), req.Label))
	}
	if req := mods.AdditionalSkills; req != nil {
		out = append(out, givenChoice(string(req.ID), req.Label))
	}
	for _, req := range mods.AdditionalLanguages {
		out = append(out, givenChoice(string(req.ID), req.Label))
	}
	if req := mods.AdditionalTools; req != nil {
		out = append(out, givenChoice(string(req.ID), req.Label))
	}
	return out
}

// givenFeature is the feature at ref: its name, and whether the
// not-in-play list holds it. A ref no feature answers is said as itself
// and does not play.
func givenFeature(ref string) Given {
	given := Given{Kind: GivenFeature, Ref: ref, Title: ref}
	parsed, err := core.ParseString(ref)
	if err != nil {
		return given
	}
	made, err := features.CreateFromRef(&features.CreateFromRefInput{Ref: ref, CharacterID: "offer"})
	if err != nil {
		return given
	}
	given.Title = made.Feature.Name()
	_, listed := features.NotInPlay(parsed)
	given.Plays = !listed
	return given
}

// givenStatus is the rulebook status id: its title, and whether it plays:
// a status that says "Not yet implemented." does not. An id the rulebook
// does not hold is said as itself and does not play.
func givenStatus(id string) Given {
	for _, st := range status.Rulebook() {
		if st.Name == id {
			return Given{Kind: GivenStatus, Ref: id, Title: st.Title, Plays: !status.SaysNotInPlay(st)}
		}
	}
	return Given{Kind: GivenStatus, Ref: id, Title: id}
}

// givenSpell is the spell id: its name, and whether it is implemented. A
// spell the catalogue does not hold is said as itself and does not play.
func givenSpell(id string) Given {
	data := spells.GetData(spells.Spell(id))
	if data == nil {
		return Given{Kind: GivenSpell, Ref: id, Title: id}
	}
	return Given{Kind: GivenSpell, Ref: id, Title: data.Name, Plays: !data.NotYetImplemented}
}

// spellIDOf is the id at the end of a spell ref ("dnd5e:spells:bless").
func spellIDOf(ref string) string {
	if parsed, err := core.ParseString(ref); err == nil {
		return string(parsed.ID)
	}
	return ref
}

// givenArmor is an armour proficiency, in Title Case like the parts
// beside it: "Heavy Armor", or "Shields".
func givenArmor(id string) Given {
	title := id + " armor"
	if id == "shields" {
		title = id
	}
	return Given{Kind: GivenProficiency, Ref: id, Title: titleCase(title), Plays: true}
}

// givenWeapon is a weapon proficiency, in Title Case: a category
// ("Martial Weapons") or a kind of weapon, as its id reads ("Hand
// Crossbows").
func givenWeapon(id string) Given {
	title := strings.ReplaceAll(id, "-", " ")
	switch id {
	case "simple", "martial", "simple-melee", "simple-ranged", "martial-melee", "martial-ranged":
		title += " weapons"
	}
	return Given{Kind: GivenProficiency, Ref: id, Title: titleCase(title), Plays: true}
}

// titleCase is words with each one's first letter upper case.
func titleCase(words string) string {
	fields := strings.Fields(words)
	for i, word := range fields {
		fields[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(fields, " ")
}

// givenTool is a tool proficiency, by the tool's name. A tool the
// catalogue does not hold is said as itself and does not play.
func givenTool(id string) Given {
	tool, err := tools.GetByID(tools.ToolID(id))
	if err != nil {
		return Given{Kind: GivenProficiency, Ref: id, Title: id}
	}
	return Given{Kind: GivenProficiency, Ref: id, Title: tool.Name, Plays: true}
}

// givenChoice is a choice the giving adds, said by its label.
func givenChoice(id, label string) Given {
	if label == "" {
		return Given{Kind: GivenChoice, Ref: id, Title: id}
	}
	return Given{Kind: GivenChoice, Ref: id, Title: label, Plays: true}
}

// skillTitle is a skill as a player reads it ("Arcana").
func skillTitle(skill skills.Skill) string { return skills.Display(skill) }
