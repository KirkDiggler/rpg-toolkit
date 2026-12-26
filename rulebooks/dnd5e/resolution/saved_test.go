// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestARetaliationsSaveIsToldOnce is gap 32's retaliation sub-claim on the
// statuses path: the wolf hits the holder of Wrath of the Storm (given
// save_dc 13), whose chooser takes lightning; the wolf's Dexterity save
// against the storm is told once on the strike's output, the wolf saving
// against 13. The storm lands once the blow has hurt, after the wolf's own damage.
func TestARetaliationsSaveIsToldOnce(t *testing.T) {
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 2},
		With: map[string]any{"uses": 2, "save_dc": 13}}}
	hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
	out, err := wolfStrikesHero(t, hero, NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
		Chooser: takesTheChoice{option: "wrath of the storm: lightning"},
		Roller:  &actionRoller{singles: []int{15, 4}, damage: [][]int{{3}, {5, 5}}},
	}))
	require.NoError(t, err)
	require.Nil(t, out.Posed, "the chooser answered; nothing pauses")
	var storm []SaveToTell
	for _, told := range out.Saved {
		if told.Source.Ref == status.RefOf("wrath_of_the_storm").String() {
			storm = append(storm, told)
		}
	}
	require.Len(t, storm, 1, "the retaliation's save, told once: %+v", out.Saved)
	require.Equal(t, encounter.MemberID(wolfID), storm[0].Save.Saver)
	require.Equal(t, "dex", storm[0].Save.Ability)
	require.Equal(t, 13, storm[0].Save.DC)
}
