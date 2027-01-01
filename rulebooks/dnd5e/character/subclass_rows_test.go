// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// SubclassRowsSuite is a subclass's rows read at a level the sheet takes
// while it holds the subclass (rpg-project#1949): its grant rows at that
// level are applied, not only the rows of a subclass chosen then.
type SubclassRowsSuite struct {
	suite.Suite
	ctx context.Context
}

func TestSubclassRowsSuite(t *testing.T) { suite.Run(t, new(SubclassRowsSuite)) }

func (s *SubclassRowsSuite) SetupTest() { s.ctx = context.Background() }

// A Life cleric taking level 3 gains the domain's third-level pair, Lesser
// Restoration and Spiritual Weapon, from the domain's row at 3, once each
// beside what it knew, answering level 3's own questions, its second-level
// spell among them.
func (s *SubclassRowsSuite) TestAHeldDomainsSpellsArriveAtThree() {
	char := s.clericAtThree(newLifeClericDraft(s.T()))
	s.knowsOnce(char, spells.Bless, spells.CureWounds, spells.LesserRestoration, spells.SpiritualWeapon)
}

// A domain's level-1 questions are asked at level 1 only: a Nature cleric
// is not asked its druid cantrip or its skill again at 2 or 3, nor a
// Knowledge cleric its skills or languages, and each takes 2 and 3 with
// its domain's third-level pair.
func (s *SubclassRowsSuite) TestADomainsFirstQuestionsAreNotAskedAgain() {
	for _, tc := range []struct {
		domain classes.Subclass
		extra  []choices.Submission
		third  []spells.Spell
	}{
		{classes.NatureDomain, []choices.Submission{
			{Category: shared.ChoiceSkills, ChoiceID: choices.ClericNatureSkill, Values: []shared.SelectionID{skills.Survival}},
			{Category: shared.ChoiceCantrips, ChoiceID: choices.ClericNatureCantrip, Values: []shared.SelectionID{spells.Druidcraft}},
		}, []spells.Spell{spells.Barkskin, spells.SpikeGrowth}},
		{classes.KnowledgeDomain, []choices.Submission{
			{Category: shared.ChoiceSkills, ChoiceID: "cleric-knowledge-skills", Values: []shared.SelectionID{skills.Arcana, skills.History}},
			{Category: shared.ChoiceLanguages, ChoiceID: "cleric-knowledge-languages", Values: []shared.SelectionID{languages.Elvish, languages.Gnomish}},
		}, []spells.Spell{spells.Augury, spells.Suggestion}},
	} {
		s.Run(string(tc.domain), func() {
			char := s.clericAtThree(clericOf(s.T(), tc.domain, tc.extra))
			s.knowsOnce(char, tc.third...)
		})
	}
}

// clericAtThree is draft's cleric taken to 3, each level's questions
// answered first, asserting neither level asks a subclass question.
func (s *SubclassRowsSuite) clericAtThree(draft *Draft) *Character {
	char, err := draft.ToCharacter(s.ctx, "cleric", events.NewEventBus())
	s.Require().NoError(err)
	for level := 2; level <= 3; level++ {
		char.experience = ExperienceThresholdForLevel(level)
		reqs := char.NextLevelRequirements()
		s.Require().NotNil(reqs)
		s.Empty(reqs.AdditionalCantrips, "cleric %d asks no subclass cantrip", level)
		s.Empty(reqs.AdditionalSkills, "cleric %d asks no subclass skill", level)
		s.Empty(reqs.Languages, "cleric %d asks no language", level)
		answers, answerable := firstAnswers(char, reqs)
		s.Require().True(answerable, "cleric %d", level)
		_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Cleric, HitPointMethod: HitPointMethodAverage, Choices: answers})
		s.Require().NoError(err, "cleric %d", level)
	}
	return char
}

// knowsOnce asserts char knows each of want exactly once.
func (s *SubclassRowsSuite) knowsOnce(char *Character, want ...spells.Spell) {
	count := map[string]int{}
	for _, ref := range char.knownSpells {
		count[string(ref.ID)]++
	}
	for _, sp := range want {
		s.Equal(1, count[string(sp)], "%s is known once", sp)
	}
}
