// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// Unasked is the refusal of the first submission no requirement in asked
// asks for: its choice id, the empty one included, is not among their
// [Requirements.ChoiceIDs]. It returns nil when every submission answers a
// choice that applies (rpg-project#2008).
//
// The caller passes every requirement that applies at once (creation: the
// class's, the race's and subrace's, the background's; a level: that
// level's), because each [Validator.Validate] reads only its own
// requirements and cannot see that an answer matches none of them. An
// answer nothing asked for would otherwise be kept: a Wood Elf created
// speaking a language it was never offered.
//
// The refusal says what the submission's source did not ask for, and the
// answer, in a player's words: "Your race does not ask you to choose a
// language: Draconic".
func Unasked(submissions *Submissions, asked ...*Requirements) *ValidationError {
	if submissions == nil {
		return nil
	}
	ids := make(map[ChoiceID]bool)
	for _, reqs := range asked {
		for _, id := range reqs.ChoiceIDs() {
			ids[id] = true
		}
	}
	for _, sub := range submissions.Choices {
		if ids[sub.ChoiceID] {
			continue
		}
		return &ValidationError{
			Source:   sub.Source,
			Category: sub.Category,
			ChoiceID: sub.ChoiceID,
			Message:  doesNotAsk(sub.Source) + " to choose " + categoryWords(sub.Category) + answerWords(sub),
		}
	}
	return nil
}

// doesNotAsk is the opening of a refusal for a choice source does not ask
// for: "Your class does not ask you", or, with no source to name, "Nothing
// asks you".
func doesNotAsk(source shared.ChoiceSource) string {
	words := sourceWords(source)
	if words == noSourceWords {
		return "Nothing asks you"
	}
	return words + " does not ask you"
}

// noSourceWords is [sourceWords] for a source it cannot name.
const noSourceWords = "Nothing here"

// sourceWords is who asks for a choice, as a player reads it.
func sourceWords(source shared.ChoiceSource) string {
	switch source {
	case shared.SourceRace:
		return "Your race"
	case shared.SourceSubrace:
		return "Your subrace"
	case shared.SourceClass:
		return "Your class"
	case shared.SourceSubclass:
		return "Your subclass"
	case shared.SourceBackground:
		return "Your background"
	default:
		return noSourceWords
	}
}

// categoryWords is what a choice of category picks, as a player reads it.
func categoryWords(category shared.ChoiceCategory) string {
	switch category {
	case shared.ChoiceSkills:
		return "a skill"
	case shared.ChoiceLanguages:
		return "a language"
	case shared.ChoiceCantrips:
		return "a cantrip"
	case shared.ChoiceSpells:
		return "a spell"
	case shared.ChoiceToolProficiency:
		return "a tool"
	case shared.ChoiceEquipment:
		return "equipment"
	case shared.ChoiceSubclass:
		return "a subclass"
	case shared.ChoiceFightingStyle:
		return "a fighting style"
	case shared.ChoiceExpertise:
		return "expertise"
	default:
		return string(category)
	}
}

// answerWords is the answer a submission gave, after a colon: each value
// named as a player reads it ([displayName]), and one that is no such
// thing, or of a kind with no catalogue (an equipment bundle), quoted as
// sent. It is empty for a submission that gave no value.
func answerWords(sub Submission) string {
	if len(sub.Values) == 0 {
		return ""
	}
	kind, named := answerKind(sub)
	words := make([]string, 0, len(sub.Values))
	for _, value := range sub.Values {
		if named {
			if name, ok := displayName(kind, value); ok {
				words = append(words, name)
				continue
			}
		}
		words = append(words, fmt.Sprintf("%q", value))
	}
	return ": " + strings.Join(words, ", ")
}

// answerKind is the kind of option a submission's values name, and false
// when they have no catalogue to be named from: an equipment answer that
// names a bundle (OptionID set) is named only inside its choice, while one
// that names items (a category choice) names equipment.
func answerKind(sub Submission) (optionKind, bool) {
	switch sub.Category {
	case shared.ChoiceSkills, shared.ChoiceExpertise:
		return kindSkill, true
	case shared.ChoiceLanguages:
		return kindLanguage, true
	case shared.ChoiceCantrips:
		return kindCantrip, true
	case shared.ChoiceSpells:
		return kindSpell, true
	case shared.ChoiceToolProficiency:
		return kindTool, true
	case shared.ChoiceSubclass:
		return kindSubclass, true
	case shared.ChoiceFightingStyle:
		return kindFightingStyle, true
	case shared.ChoiceEquipment:
		return kindEquipment, sub.OptionID == ""
	default:
		return "", false
	}
}
