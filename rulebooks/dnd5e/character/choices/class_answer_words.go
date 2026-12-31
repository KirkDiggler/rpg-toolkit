// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"fmt"
	"strings"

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
// Picks are in the order of the option's category choices. Its one
// caller is [BundleRecordRefusal], which judges a record's picks here once
// its items are right, as it is answered and as it was saved.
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

// BundleRecordRefusal judges the whole record of a bundle option taken: the
// option's item ids in the option's order, then its category picks. It is
// the one judge of an equipment record, as it is answered and as it was
// saved (rpg-project#2052).
//
// A record whose start is not exactly the option's items, or that holds
// anything after them when the option takes no picks, is refused naming
// the kit against the record: "Chain mail is Chain Mail, and this choice
// holds Chain Mail, Plate Armor" ("starts with" when picks follow the
// items). What follows the items is judged by [BundlePicksRefusal]. ""
// when the record is right.
//
// Errors: a category choice's categories cannot be resolved
// ([EligibleEquipment]).
func BundleRecordRefusal(option *EquipmentOption, record []shared.EquipmentID) (string, error) {
	items := len(option.Items)
	kitHeld := len(record) >= items
	for i := 0; kitHeld && i < items; i++ {
		kitHeld = record[i] == option.Items[i].ID
	}
	if !kitHeld || (len(option.CategoryChoices) == 0 && len(record) > items) {
		return kitNotHeld(option, record), nil
	}
	return BundlePicksRefusal(option, record[items:])
}

// kitNotHeld is the refusal of a record that does not hold option's kit,
// in [BundleRecordRefusal]'s words. An item the kit holds several of is
// counted ("Handaxe x2"); an id no catalogue knows is quoted as saved.
func kitNotHeld(option *EquipmentOption, record []shared.EquipmentID) string {
	label := option.Label
	if label == "" {
		label = "This option"
	}
	kit := make([]string, 0, len(option.Items))
	for _, item := range option.Items {
		name := equipmentWords(item.ID)
		if item.Quantity > 1 {
			name = fmt.Sprintf("%s x%d", name, item.Quantity)
		}
		kit = append(kit, name)
	}
	verb := "is"
	if len(option.CategoryChoices) > 0 {
		verb = "starts with"
	}
	held := "nothing"
	if len(record) > 0 {
		names := make([]string, 0, len(record))
		for _, id := range record {
			names = append(names, equipmentWords(id))
		}
		held = strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s %s %s, and this choice holds %s", label, verb, strings.Join(kit, ", "), held)
}

// equipmentWords is an equipment id as a player reads it: its catalogue
// name, or the id quoted when no catalogue knows it.
func equipmentWords(id shared.EquipmentID) string {
	if name, known := displayName(kindEquipment, id); known {
		return name
	}
	return fmt.Sprintf("%q", id)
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
// saved, reaches through [BundleRecordRefusal]. Counts are the caller's, since a bundle counts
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
