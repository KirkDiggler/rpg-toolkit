// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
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
// The refusal says what the submission's source did not ask for, in a
// player's words: "Your race does not ask you to choose a language".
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
			Message:  sourceWords(sub.Source) + " does not ask you to choose " + categoryWords(sub.Category),
		}
	}
	return nil
}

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
		return "Nothing here"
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
