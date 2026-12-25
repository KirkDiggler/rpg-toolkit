// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAnOfferWhoseSaveDCCannotBeFilledIsNotOffered: Wrath of the Storm's
// yes asks the attacker's save at the holder's save DC (save_dc). The
// fighter holding it has no spell save DC.
//   - Given none: the storm is not offered: the strike does not pause,
//     the offer is told passed over (PassedCannotFill) and nothing is paid.
//   - Given save_dc 13: it is offered, and the strike pauses at the hit.
func TestAnOfferWhoseSaveDCCannotBeFilledIsNotOffered(t *testing.T) {
	strike := func(with map[string]any) *Output {
		hero := actionHero()
		hero.Statuses = []status.Data{{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 2}, With: with}}
		hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
		out, err := wolfStrikesHero(t, hero, NewStrike(&StrikeInput{
			AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
			Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
		}))
		require.NoError(t, err)
		return out
	}

	unfilled := strike(map[string]any{"uses": 2})
	require.Nil(t, unfilled.Posed, "a yes that cannot be carried out is never asked")
	require.NotEmpty(t, unfilled.Passed, "and the passing is told")
	for _, p := range unfilled.Passed {
		require.Equal(t, "wrath_of_the_storm", p.Status)
		require.Equal(t, PassedCannotFill, p.Why)
	}
	for _, sheet := range unfilled.DirtyCharacters {
		if sheet.ID == heroID && sheet.ActionEconomy != nil {
			require.Equal(t, 1, sheet.ActionEconomy.ReactionsRemaining, "nothing is paid")
		}
	}

	given := strike(map[string]any{"uses": 2, "save_dc": 13})
	require.NotNil(t, given.Posed, "given its DC, the storm is offered")
	require.Equal(t, heroID, given.Posed.Ask.Audience)
}

// TestARealClericsWrathIsOfferedAtItsSheetsSaveDC: a cleric holding Wrath
// of the Storm as a level gives it (no save_dc in what it was given with)
// is offered it, and the attacker's save is at the cleric's own spell save
// DC, read from the sheet at the moment: 8 + proficiency 2 + Wisdom 3 = 13.
// Catches: the DC expected from the giving, which would pass a real
// cleric's Wrath over.
func TestARealClericsWrathIsOfferedAtItsSheetsSaveDC(t *testing.T) {
	cleric := func() *character.Data {
		hero := actionHero()
		hero.ClassID = "cleric"
		hero.AbilityScores[abilities.WIS] = 16
		hero.Statuses = []status.Data{{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 2}, With: map[string]any{"uses": 2}}}
		hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
		return hero
	}
	paused, err := wolfStrikesHero(t, cleric(), NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
		Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
	}))
	require.NoError(t, err)
	require.Empty(t, paused.Passed, "nothing is passed over")
	require.NotNil(t, paused.Posed, "the cleric is asked")
	require.Equal(t, heroID, paused.Posed.Ask.Audience)

	hero := cleric()
	for _, sheet := range paused.DirtyCharacters {
		if sheet.ID == heroID {
			hero = sheet
		}
	}
	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(stormThunder),
		Roller: &sequenceRoller{singles: []int{10}, pair: []int{4, 5}}})
	require.NoError(t, err)
	resumed, err := wolfStrikesHero(t, hero, m)
	require.NoError(t, err)
	require.Len(t, resumed.Saved, 1, "the wolf's save against the storm")
	require.Equal(t, 13, resumed.Saved[0].Save.DC, "the cleric's own spell save DC")
}
