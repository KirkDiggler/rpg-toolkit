// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// NotAskedBySource is the refusal of the first recorded answer its OWN
// source does not ask for: its choice id, the empty one included, is not
// among asked[its source]. It returns nil when every answer is asked by the
// source it is recorded under (rpg-project#2052).
//
// An id another source asks is no answer of this one's. [Unasked] reads
// every source's ids together, so a class choice saved under the
// background passed it and was then read by nothing: a requirement is
// found by its own source, so the record was never judged, and an
// equipment record's items were dropped. One rule closes every kind: the
// answer belongs to the source that recorded it.
//
// A recorded choice that is no answer (a name, an ability-score method, a
// race) is not read. The refusal is in [NotAskedWords].
func NotAskedBySource(recorded []ChoiceData, asked map[shared.ChoiceSource][]ChoiceID) *ValidationError {
	for _, choice := range recorded {
		if _, answer := answerValues(choice); !answer {
			continue
		}
		if slices.Contains(asked[choice.Source], choice.ChoiceID) {
			continue
		}
		return &ValidationError{
			Source:   choice.Source,
			Category: choice.Category,
			ChoiceID: choice.ChoiceID,
			Message:  NotAskedWords(choice),
		}
	}
	return nil
}

// NotAskedWords is what a player reads when choice's source does not ask
// for it: [Unasked]'s words ("Your background does not ask you to choose a
// skill: Athletics"). An equipment record is named by the items it holds,
// since an option is named only inside the choice that holds it, and that
// choice is not this source's.
func NotAskedWords(choice ChoiceData) string {
	values, _ := answerValues(choice)
	sub := newSubmission(choice, values)
	if choice.Category == shared.ChoiceEquipment && len(choice.EquipmentSelection) > 0 {
		sub.OptionID = ""
		sub.Values = append([]shared.SelectionID(nil), choice.EquipmentSelection...)
	}
	return sourceWords(choice.Source) + " does not ask you to choose " + categoryWords(choice.Category) + answerWords(sub)
}
