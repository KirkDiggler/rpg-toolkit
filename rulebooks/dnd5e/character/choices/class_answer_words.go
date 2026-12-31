// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// The refusals the draft gives as a class answer is recorded
// (rpg-project#2038), in a player's words: the draft lives in the character
// package, and these are the doors it reaches the choice words through.

// NoEquipmentChoice is the refusal for an equipment answer under a choice
// id nothing asks: `There is no equipment choice called "x"`.
func NoEquipmentChoice(id ChoiceID) string {
	return fmt.Sprintf("There is no equipment choice called %q", id)
}

// OptionNotInChoice is the refusal for an equipment option (a starting-kit
// bundle) the choice does not hold ([notInThisChoice]).
func OptionNotInChoice(option OptionID) string {
	return notInThisChoice(option)
}

// WrongPickCount is the refusal for a bundle answered with the wrong number
// of category picks, named by the option's label: "A martial weapon and a
// shield asks you to choose 1, and 0 were chosen". An option with no label
// is "This option".
func WrongPickCount(label string, want, got int) string {
	if label == "" {
		label = "This option"
	}
	verb := "were"
	if got == 1 {
		verb = "was"
	}
	return fmt.Sprintf("%s asks you to choose %d, and %d %s chosen", label, want, got, verb)
}

// NotDeclared is the refusal for an answer under a choice id its source
// does not declare, in the words [Unasked] gives: "Your subclass does not
// ask you to choose a cantrip".
func NotDeclared(source shared.ChoiceSource, category shared.ChoiceCategory) string {
	return sourceWords(source) + " does not ask you to choose " + categoryWords(category)
}

// AnsweredTwice is the refusal for one choice answered by two submissions:
// "Your subclass's choice of a skill is answered twice".
func AnsweredTwice(source shared.ChoiceSource, category shared.ChoiceCategory) string {
	return sourceWords(source) + "'s choice of " + categoryWords(category) + " is answered twice"
}

// BundlePicksRefusal judges the category picks given with a bundle option
// taken: the refusal of a wrong count ([WrongPickCount], counted across
// the option's category choices), else the first pick its category choice
// does not offer ([CategoryPickRefusal]), and "" when the picks are right.
// Picks are in the order of the option's category choices. A bundle
// answered as it is set and a bundle as it was saved are both judged here
// (rpg-project#2046).
//
// Errors: a category choice's categories cannot be resolved
// ([EligibleEquipment]).
func BundlePicksRefusal(option *EquipmentOption, picks []shared.EquipmentID) (string, error) {
	want := 0
	for _, category := range option.CategoryChoices {
		want += category.Choose
	}
	if len(picks) != want {
		return WrongPickCount(option.Label, want, len(picks)), nil
	}
	offset := 0
	for _, category := range option.CategoryChoices {
		refusal, err := CategoryPickRefusal(category.Type, category.Categories, picks[offset:offset+category.Choose])
		if err != nil || refusal != "" {
			return refusal, err
		}
		offset += category.Choose
	}
	return "", nil
}

// ExpertiseNotProficient is the refusal for expertise in a skill the
// character is not proficient in, the skill by its name: "Expertise needs
// a skill you are proficient in: Intimidation is not one". A skill no
// catalogue knows is quoted as sent.
func ExpertiseNotProficient(skill shared.SelectionID) string {
	name, known := displayName(kindSkill, skill)
	if !known {
		name = fmt.Sprintf("%q", skill)
	}
	return "Expertise needs a skill you are proficient in: " + name + " is not one"
}

// CategoryPickRefusal judges picks from one category choice: the refusal of
// the first pick the categories do not offer ([notOffered]: "Club is not
// offered", or `There is no equipment called "x"`), and "" when every pick
// is offered. It is the one place a category pick is judged: its one
// caller is [BundlePicksRefusal], which every bundle pick, as set or as
// saved, goes through. Counts are the caller's, since a bundle counts
// across its category choices.
//
// Errors: the categories cannot be resolved ([EligibleEquipment]).
func CategoryPickRefusal(
	equipType shared.EquipmentType, categories []shared.EquipmentCategory, picks []shared.EquipmentID,
) (string, error) {
	eligible, err := EligibleEquipment(equipType, categories)
	if err != nil {
		return "", err
	}
	offered := make(map[shared.EquipmentID]bool, len(eligible))
	for _, item := range eligible {
		offered[item.EquipmentID()] = true
	}
	for _, pick := range picks {
		if !offered[pick] {
			return notOffered(kindEquipment, pick), nil
		}
	}
	return "", nil
}
