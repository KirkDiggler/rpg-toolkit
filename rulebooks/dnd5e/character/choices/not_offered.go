// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
)

// optionKind is the kind of thing a choice offers, in the words a player
// reads it by ("subclass", "fighting style"): what [notOffered] names when
// an answer is no such thing at all.
type optionKind string

// The kinds of thing a choice offers.
const (
	kindSubclass      optionKind = "subclass"
	kindCantrip       optionKind = "cantrip"
	kindSpell         optionKind = "spell"
	kindFightingStyle optionKind = "fighting style"
	kindSkill         optionKind = "skill"
	kindTool          optionKind = "tool"
	kindLanguage      optionKind = "language"
	kindEquipment     optionKind = "equipment"
)

// notOffered is the one refusal for an answer a choice did not offer
// (rpg-project#2019), for every kind of option. A known thing is named as
// a player reads it ([displayName]) and said to be not offered: "Wild
// Magic is not offered". A thing that is no such thing at all has no name
// to give, so what was sent is quoted: `There is no subclass called
// "not-a-thing"`.
func notOffered(kind optionKind, id shared.SelectionID) string {
	if name, ok := displayName(kind, id); ok {
		return name + " is not offered"
	}
	return fmt.Sprintf("There is no %s called %q", kind, id)
}

// notAvailableYet is the refusal for an answer naming a thing the choice
// holds back because it does not play yet (rpg-project#2062): "Way of
// Shadow is not available yet". Only a known thing is held back, so it
// always has a name; one with none is quoted as [notOffered] quotes it.
func notAvailableYet(kind optionKind, id shared.SelectionID) string {
	if name, ok := displayName(kind, id); ok {
		return name + " is not available yet"
	}
	return notOffered(kind, id)
}

// chosenTwice is the one refusal for an answer given more than once
// (rpg-project#2022): twice in one choice, or a bonus pick that repeats
// what another choice took. A known thing is named as a player reads it
// ([displayName]): "Fire Bolt is chosen more than once". A thing no
// catalogue of kind knows is quoted as sent.
func chosenTwice(kind optionKind, id shared.SelectionID) string {
	if name, ok := displayName(kind, id); ok {
		return name + " is chosen more than once"
	}
	return fmt.Sprintf("%q is chosen more than once", id)
}

// EquipmentNotOffered is the refusal for an equipment item a choice does
// not offer, in the words every refused answer uses ([notOffered]): a
// known item named ("Club is not offered"), an id that is no item quoted
// (`There is no equipment called "x"`). It is for the draft, which checks
// an item picked inside a starting-kit bundle as the answer is recorded.
func EquipmentNotOffered(id shared.EquipmentID) string {
	return notOffered(kindEquipment, id)
}

// notInThisChoice is the refusal for an equipment option (a starting-kit
// bundle) the choice does not hold. A bundle exists only inside the choice
// that offers it, where its label is; there is no catalogue to find
// another choice's bundle in, so outside its choice it is no thing, quoted
// as sent.
func notInThisChoice(option OptionID) string {
	return fmt.Sprintf("There is no option %q in this choice", option)
}

// displayName is id's name as a player reads it, and whether id is a known
// thing of kind at all. Each kind's name comes from its own catalogue: a
// subclass's from classes, a spell's or cantrip's from spells, a skill's,
// a language's, a tool's and an equipment item's from theirs. A fighting
// style has no name of its own: its name is its rulebook status's title,
// the word the sheet shows for it.
func displayName(kind optionKind, id shared.SelectionID) (string, bool) {
	switch kind {
	case kindSubclass:
		if classes.SubclassParent(id) == classes.Invalid {
			return "", false
		}
		return classes.SubClassName(id), true
	case kindCantrip, kindSpell:
		name := spells.Name(id)
		return name, name != ""
	case kindFightingStyle:
		return fightingStyleTitle(id)
	case kindSkill:
		skill, err := skills.GetByID(id)
		if err != nil {
			return "", false
		}
		return skills.Display(skill), true
	case kindTool:
		tool, err := tools.GetByID(id)
		if err != nil {
			return "", false
		}
		return tool.Name, true
	case kindLanguage:
		language, err := languages.GetByID(id)
		if err != nil {
			return "", false
		}
		return languages.Display(language), true
	case kindEquipment:
		item, err := equipment.GetByID(id)
		if err != nil {
			return "", false
		}
		return item.EquipmentName(), true
	default:
		return "", false
	}
}

// fightingStyleTitle is the title of the rulebook status a fighting style
// gives ([fightingstyles.StatusID]), and false for a style the package
// does not name.
func fightingStyleTitle(style fightingstyles.FightingStyle) (string, bool) {
	id, ok := fightingstyles.StatusID(style)
	if !ok {
		return "", false
	}
	for _, st := range status.Rulebook() {
		if st.Name == id {
			return st.Title, true
		}
	}
	return "", false
}
