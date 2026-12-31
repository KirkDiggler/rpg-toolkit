// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// TestEveryBackgroundToolPickGivesItsProficiency derives the tool-giving
// questions from every background's own equipment questions: one that lets
// the player pick a tool from a category (an instrument, a set of
// artisan's tools) gives that tool as a proficiency, and only such a
// question says it does (choices.EquipmentRequirement.GivesToolProficiency),
// which the offer, the judge and the sheet read (rpg-project#2083). A new
// background's tool pick is held to this without its own test.
func TestEveryBackgroundToolPickGivesItsProficiency(t *testing.T) {
	derived := map[backgrounds.Background][]choices.ChoiceID{}
	said := map[backgrounds.Background][]choices.ChoiceID{}
	for bg := range backgrounds.BackgroundData {
		reqs := choices.GetBackgroundRequirements(bg)
		if reqs == nil {
			continue
		}
		for _, eq := range reqs.Equipment {
			picksATool := slices.ContainsFunc(eq.Options, func(o choices.EquipmentOption) bool {
				return slices.ContainsFunc(o.CategoryChoices, func(c choices.EquipmentCategoryChoice) bool {
					return c.Type == shared.EquipmentTypeTool
				})
			})
			if picksATool {
				derived[bg] = append(derived[bg], eq.ID)
			}
			if givesToolProficiency(bg, eq.ID) {
				said[bg] = append(said[bg], eq.ID)
			}
		}
	}
	assert.NotEmpty(t, derived, "some background picks a tool")
	assert.Equal(t, derived, said, "a background question that picks a tool says it gives the proficiency, and no other does")
}
