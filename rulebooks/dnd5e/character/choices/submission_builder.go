// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// SubmissionsFrom turns recorded choices into the submissions the validator
// reads.
//
// [ChoiceData] is a sum type — one selection field is populated and which one
// depends on the category — while a [Submission] is one flat list of selection
// ids. Something has to make that translation, and until advancement needed it
// the only copy lived inside the draft. Two copies of this switch is two
// readings of what a category means, and the one advancement wrote would be the
// one nothing at creation exercised (design R4.4b: validate "through the same
// validator").
//
// A choice whose selection field is empty contributes nothing: an empty
// submission would read as an answer of length zero and fail a count check with
// a message about the wrong thing, where no submission at all reads as "not
// answered", which is what it is.
func SubmissionsFrom(data []ChoiceData) *Submissions {
	submissions := NewSubmissions()
	for _, choice := range data {
		if values, answer := answerValues(choice); answer && len(values) > 0 {
			submissions.Add(newSubmission(choice, values))
		}
	}
	return submissions
}

// AnswersFrom is every recorded answer as a submission, an answer that
// selects nothing included (with no values): what [Unasked] reads to tell
// whether anything asks for an answer before anyone asks whether it chose
// anything (rpg-project#2046). The validator reads [SubmissionsFrom].
func AnswersFrom(data []ChoiceData) *Submissions {
	answers := NewSubmissions()
	for _, choice := range data {
		if values, answer := answerValues(choice); answer {
			answers.Add(newSubmission(choice, values))
		}
	}
	return answers
}

// answerValues is what a recorded choice selected, as the flat ids a
// [Submission] carries, and whether its category is one a requirement asks
// (an answer) at all: a name, an ability-score method or a race is a
// choice no requirement asks, and is not an answer. The one reading of
// [ChoiceData]'s sum type, for [SubmissionsFrom], [AnswersFrom] and
// [NothingChosen].
func answerValues(choice ChoiceData) ([]shared.SelectionID, bool) {
	switch choice.Category {
	case shared.ChoiceSkills:
		return append([]shared.SelectionID(nil), choice.SkillSelection...), true
	case shared.ChoiceEquipment:
		// A bundle is answered by naming the option taken; a category
		// choice is answered by naming the items.
		if len(choice.EquipmentSelection) == 0 {
			return nil, true
		}
		if choice.OptionID != "" {
			return []shared.SelectionID{choice.OptionID}, true
		}
		return choice.EquipmentSelection, true
	case shared.ChoiceLanguages:
		return append([]shared.SelectionID(nil), choice.LanguageSelection...), true
	case shared.ChoiceCantrips, shared.ChoiceSpells:
		return append([]shared.SelectionID(nil), choice.SpellSelection...), true
	case shared.ChoiceToolProficiency:
		values := make([]shared.SelectionID, len(choice.ToolSelection))
		for i, tool := range choice.ToolSelection {
			values[i] = shared.SelectionID(tool)
		}
		return values, true
	case shared.ChoiceFightingStyle:
		if choice.FightingStyleSelection == nil {
			return nil, true
		}
		return []shared.SelectionID{*choice.FightingStyleSelection}, true
	case shared.ChoiceSubclass:
		if choice.SubclassSelection == nil {
			return nil, true
		}
		return []shared.SelectionID{*choice.SubclassSelection}, true
	case shared.ChoiceExpertise:
		return append([]shared.SelectionID(nil), choice.ExpertiseSelection...), true
	default:
		return nil, false
	}
}

// NothingChosen is the refusal of the first recorded answer that selects
// nothing, under whatever choice id it carries, and nil when every answer
// selects something (rpg-project#2038). [SubmissionsFrom] leaves such an
// answer out, so no requirement ever sees it, and without this it would be
// kept: written into the level record as an answer that chose nothing. The
// refusal says whose choice it is and of what: "Your race's choice of a
// language has nothing chosen".
func NothingChosen(data []ChoiceData) *ValidationError {
	for _, choice := range data {
		if values, answer := answerValues(choice); answer && len(values) == 0 {
			return &ValidationError{
				Source:   choice.Source,
				Category: choice.Category,
				ChoiceID: choice.ChoiceID,
				Message:  sourceWords(choice.Source) + "'s choice of " + categoryWords(choice.Category) + " has nothing chosen",
			}
		}
	}
	return nil
}

// newSubmission carries a choice's identity onto its submission unchanged, so
// the validator matches on the id the requirement published.
func newSubmission(choice ChoiceData, values []shared.SelectionID) Submission {
	return Submission{
		Category: choice.Category,
		Source:   choice.Source,
		ChoiceID: choice.ChoiceID,
		OptionID: choice.OptionID,
		Values:   values,
	}
}
