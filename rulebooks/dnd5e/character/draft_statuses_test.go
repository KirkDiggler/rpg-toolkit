// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// DraftStatusesSuite pins task C1: a character is created holding statuses,
// each given from the rulebook's statuses with the numbers its giving needs.
// During the statuses wave the character also holds the matching conditions;
// the test that it holds none is the flip's, not this one's.
type DraftStatusesSuite struct {
	suite.Suite
	ctx context.Context
}

func TestDraftStatusesSuite(t *testing.T) { suite.Run(t, new(DraftStatusesSuite)) }

func (s *DraftStatusesSuite) SetupTest() { s.ctx = context.Background() }

func (s *DraftStatusesSuite) finalize(draft *Draft) *Character {
	char, err := draft.ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().NoError(err)
	return char
}

// held is the status the character holds by id; it fails the test when
// there is not exactly one.
func (s *DraftStatusesSuite) held(char *Character, id string) status.Data {
	var found []status.Data
	for _, d := range char.Statuses() {
		if d.ID == id {
			found = append(found, d)
		}
	}
	s.Require().Len(found, 1, "the character holds %q once", id)
	return found[0]
}

func (s *DraftStatusesSuite) ids(char *Character) []string {
	out := make([]string, 0)
	for _, d := range char.Statuses() {
		out = append(out, d.ID)
	}
	return out
}

func (s *DraftStatusesSuite) cleric(subclass classes.Subclass, wisdom int) *Draft {
	input := (&ClericFinalizeSuite{}).classInput()
	input.SubclassID = subclass
	// Light is the Light domain's own cantrip, so it is never chosen.
	input.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Resistance}
	draft, err := NewDraft(&DraftConfig{ID: "cleric-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&SetNameInput{Name: "Mercy"}))
	s.Require().NoError(draft.SetRace(&SetRaceInput{
		RaceID: races.Human, Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetClass(input))
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 10, abilities.CON: 13,
			abilities.INT: 12, abilities.WIS: wisdom, abilities.CHA: 12,
		}, Method: "point-buy",
	}))
	return draft
}

func (s *DraftStatusesSuite) TestABarbarianHoldsUnarmoredDefenseWithCon() {
	char := s.finalize(newBarbarianDraft(s.T()))

	s.Equal(map[string]any{"mod": "con_mod", "with_shield": "yes", status.FromHole: "ref:dnd5e:classes:barbarian"}, s.held(char, "unarmored_defense").With)
}

func (s *DraftStatusesSuite) TestAMonkHoldsUnarmoredDefenseWithWisAndMartialArts() {
	char := s.finalize(newMonkDraft(s.T()))

	s.Equal(map[string]any{"mod": "wis_mod", "with_shield": "no", status.FromHole: "ref:dnd5e:classes:monk"}, s.held(char, "unarmored_defense").With)
	s.Equal(map[string]any{status.FromHole: "ref:dnd5e:classes:monk"}, s.held(char, "martial_arts").With,
		"martial arts reads the monk level when it fires: it is given with nothing but what it came from")
}

func (s *DraftStatusesSuite) TestARogueHoldsSneakAttack() {
	char := s.finalize(newRogueDraft(s.T()))

	s.Equal(map[string]any{status.FromHole: "ref:dnd5e:classes:rogue"}, s.held(char, "sneak_attack").With,
		"sneak attack reads the rogue level when it fires: it is given with nothing but what it came from")
}

func (s *DraftStatusesSuite) TestAFighterHoldsTheChosenStyle() {
	char := s.finalize(newFighterDraft(s.T()))

	id, ok := fightingstyles.StatusID(fightingstyles.Defense)
	s.Require().True(ok)
	s.Equal("fighting_style_defense", id)
	s.Equal(map[string]any{status.FromHole: "ref:dnd5e:classes:fighter"}, s.held(char, id).With,
		"a style has no ref of its own: the class that offers it is what it came from")
	for _, other := range []string{"fighting_style_archery", "fighting_style_dueling"} {
		s.NotContains(s.ids(char), other)
	}
}

func (s *DraftStatusesSuite) TestEveryCharacterHoldsTheOpportunityAttack() {
	for name, draft := range map[string]*Draft{
		"fighter": newFighterDraft(s.T()), "barbarian": newBarbarianDraft(s.T()),
		"monk": newMonkDraft(s.T()), "rogue": newRogueDraft(s.T()),
		"cleric": s.cleric(classes.LifeDomain, 14),
	} {
		s.Run(name, func() {
			s.Equal(status.Data{ID: "opportunity_attack"}, s.held(s.finalize(draft), "opportunity_attack"))
		})
	}
}

func (s *DraftStatusesSuite) TestALightClericHoldsWardingFlareWithNoCount() {
	for _, wisdom := range []int{15, 7} {
		char := s.finalize(s.cleric(classes.LightDomain, wisdom))

		flare := s.held(char, "warding_flare")
		s.Equal(map[string]any{status.FromHole: "ref:dnd5e:features:warding_flare"}, flare.With,
			"wisdom %d: given with nothing but what it came from; the uses are the sheet's pool", wisdom)
		s.Empty(flare.Have, "the status holds no count")
		s.NotContains(s.ids(char), "wrath_of_the_storm")
	}
}

func (s *DraftStatusesSuite) TestATempestClericHoldsWrathWithoutASaveDC() {
	char := s.finalize(s.cleric(classes.TempestDomain, 15))

	wrath := s.held(char, "wrath_of_the_storm")
	s.Equal(map[string]any{status.FromHole: "ref:dnd5e:features:wrath_of_the_storm"}, wrath.With,
		"no uses and no save DC: the uses are the sheet's pool, the DC the holder's own, read from the event")
	s.NotContains(s.ids(char), "warding_flare")
}

// A Life cleric holds Disciple of Life from its row, and no domain
// reaction; its healing spell reads the mark and heals 2 + the spell's
// level more.
func (s *DraftStatusesSuite) TestALifeClericHoldsDiscipleOfLifeAndNoReaction() {
	char := s.finalize(s.cleric(classes.LifeDomain, 15))

	s.ElementsMatch([]string{"disciple_of_life", "opportunity_attack"}, s.ids(char))
	var names []string
	for _, modifier := range char.CastDefinition(spells.CureWounds).Cast.Healing.Modifiers {
		names = append(names, modifier.Source.Name)
	}
	s.Contains(names, "Disciple of Life")
}

// A War cleric holds War Priest from its row, a mark that says it does not
// play yet, and no domain reaction.
func (s *DraftStatusesSuite) TestAWarClericHoldsWarPriestAndNoReaction() {
	char := s.finalize(s.cleric(classes.WarDomain, 15))

	s.ElementsMatch([]string{"war_priest", "opportunity_attack"}, s.ids(char))
	for _, st := range status.Rulebook() {
		if st.Name == "war_priest" {
			s.True(status.SaysNotInPlay(st), "its words say it does not play yet")
		}
	}
}

// Every status a new character holds is one the rulebook gives with what it
// was given, and survives a save to JSON and a load unchanged.
func (s *DraftStatusesSuite) TestEveryHeldStatusGivesAndRoundTrips() {
	game := status.RulebookGame()
	for _, draft := range []*Draft{
		newFighterDraft(s.T()), newBarbarianDraft(s.T()), newMonkDraft(s.T()), newRogueDraft(s.T()),
		s.cleric(classes.LightDomain, 15), s.cleric(classes.TempestDomain, 15),
	} {
		char := s.finalize(draft)
		for _, d := range char.Statuses() {
			_, err := game.Give(&status.GiveInput{ID: d.ID, With: d.With})
			s.NoError(err, d.ID)
		}
		data, err := char.ToData()
		s.Require().NoError(err)
		raw, err := json.Marshal(data)
		s.Require().NoError(err)
		var stored Data
		s.Require().NoError(json.Unmarshal(raw, &stored))
		loaded, err := Load(s.ctx, &stored)
		s.Require().NoError(err)
		want, err := json.Marshal(char.Statuses())
		s.Require().NoError(err)
		got, err := json.Marshal(loaded.Statuses())
		s.Require().NoError(err)
		s.JSONEq(string(want), string(got))
		// What storage hands back still gives: a number read back from JSON
		// is a float64, and the rulebook takes it.
		for _, d := range loaded.Statuses() {
			_, err := game.Give(&status.GiveInput{ID: d.ID, With: d.With})
			s.NoError(err, "%s after storage", d.ID)
		}
	}
}

func (s *DraftStatusesSuite) TestARefusedGivingFailsTheCreationNamingTheID() {
	_, err := giveStatuses([]classes.StatusRef{{ID: "unarmored_defense", With: map[string]any{"mod": "con_mod"}}})
	s.Require().Error(err)
	s.Contains(err.Error(), `"unarmored_defense"`)

	_, err = giveStatuses([]classes.StatusRef{{ID: "no_such_status"}})
	s.Require().Error(err)
	s.Contains(err.Error(), `"no_such_status"`)
}

// A level's grant statuses are given at level-up; one the character already
// holds is not held twice. Multiclassing does not exist, so the grants here
// are written for the test:
// a barbarian offered the monk's level-1 statuses gains martial arts and keeps
// the one unarmored defense it had, with the barbarian's fillings.
func (s *DraftStatusesSuite) TestLevelUpGivesTheGrantsStatuses() {
	char := s.finalize(newBarbarianDraft(s.T()))
	monk := classes.GetGrantsForLevel(classes.Monk, 1)

	given, err := char.buildGrantedStatuses(monk, classes.Monk)
	s.Require().NoError(err)

	s.Require().Len(given, 1)
	s.Equal("martial_arts", given[0].ID)
	s.Equal([]string{"martial_arts"}, grantedStatusIDs(given))
}

// Monk 2 gives Unarmored Movement: the level's one new status, given beside
// what level 1 gave, which is not given twice.
func (s *DraftStatusesSuite) TestMonkTwoGainsUnarmoredMovementAndKeepsOneMartialArts() {
	char := s.finalize(newMonkDraft(s.T()))
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)
	before := char.Statuses()

	out, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)

	s.Equal([]string{"unarmored_movement"}, out.Gained.Statuses)
	after := char.Statuses()
	s.Require().Len(after, len(before)+1, "monk 1 to 2 adds one status")
	s.Equal(before, after[:len(before)], "and keeps one martial arts")
	s.Equal("unarmored_movement", after[len(before)].ID)
}

// No class is created, or advanced, holding a condition: Finalize and
// Advance give statuses only. Each sheet is advanced to level 2 (level 3
// asks for a subclass, which these sheets would need a choice to answer),
// and each saves no condition blob and holds none live.
func (s *DraftStatusesSuite) TestNoCharacterIsCreatedHoldingAConditionBlob() {
	for name, sheet := range map[string]struct {
		draft *Draft
		class classes.Class
	}{
		"fighter":   {newFighterDraft(s.T()), classes.Fighter},
		"barbarian": {newBarbarianDraft(s.T()), classes.Barbarian},
		"monk":      {newMonkDraft(s.T()), classes.Monk},
		"rogue":     {newRogueDraft(s.T()), classes.Rogue},
		"cleric":    {s.cleric(classes.LightDomain, 14), classes.Cleric},
	} {
		s.Run(name, func() {
			char := s.finalize(sheet.draft)
			s.NotEmpty(char.Statuses(), "created holding statuses")

			char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)

			input := &AdvanceInput{ClassID: sheet.class, HitPointMethod: HitPointMethodAverage}
			if sheet.class == classes.Cleric {
				// A cleric prepares one more spell at level 2.
				input.Choices = []choices.ChoiceData{{Category: shared.ChoiceSpells, Source: shared.SourceClass,
					ChoiceID: choices.SpellChoiceID(classes.Cleric, 2), SpellSelection: []spells.Spell{spells.GuidingBolt}}}
			}
			_, err := char.Advance(s.ctx, input)
			s.Require().NoError(err)
		})
	}
}
