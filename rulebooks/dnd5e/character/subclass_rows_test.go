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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// SubclassRowsSuite is a subclass's rows read at a level the sheet takes
// while it holds the subclass (rpg-project#1949): its grant rows at that
// level are applied, not only the rows of a subclass chosen then.
type SubclassRowsSuite struct {
	suite.Suite
	ctx  context.Context
	real rowSource
}

func TestSubclassRowsSuite(t *testing.T) { suite.Run(t, new(SubclassRowsSuite)) }

func (s *SubclassRowsSuite) SetupTest()    { s.ctx, s.real = context.Background(), levelRows }
func (s *SubclassRowsSuite) TearDownTest() { levelRows = s.real }

// A Life cleric taking level 3 gains the domain's third-level pair, Lesser
// Restoration and Spiritual Weapon, from the domain's row at 3, once each
// beside what it knew. Level 3 is still refused for its own second-level
// spell (rpg-project#1951), so the test takes that question away, as the
// bard's level 3 does, to reach the row.
func (s *SubclassRowsSuite) TestAHeldDomainsSpellsArriveAtThree() {
	levelRows.requirements = func(class classes.Class, level int) *choices.Requirements {
		reqs := s.real.requirements(class, level)
		if class == classes.Cleric && level == 3 {
			reqs.Spellbook = nil
		}
		return reqs
	}
	char, err := newLifeClericDraft(s.T()).ToCharacter(s.ctx, "cleric", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(3)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Cleric, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{Category: shared.ChoiceSpells, Source: shared.SourceClass,
			ChoiceID: choices.SpellChoiceID(classes.Cleric, 2), SpellSelection: []spells.Spell{spells.GuidingBolt}}}})
	s.Require().NoError(err)
	answers, answerable := firstAnswers(char, char.NextLevelRequirements())
	s.Require().True(answerable)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Cleric, HitPointMethod: HitPointMethodAverage, Choices: answers})
	s.Require().NoError(err)

	count := map[string]int{}
	for _, ref := range char.knownSpells {
		count[string(ref.ID)]++
	}
	for _, sp := range []spells.Spell{spells.Bless, spells.CureWounds, spells.LesserRestoration, spells.SpiritualWeapon} {
		s.Equal(1, count[string(sp)], "%s is known once", sp)
	}
}
