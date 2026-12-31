// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// NotAskedBySourceSuite is the refusal of a recorded answer its OWN source
// does not ask for (rpg-project#2052, review 6571184550): an id another
// source asks is no answer of this one's.
type NotAskedBySourceSuite struct{ suite.Suite }

func TestNotAskedBySourceSuite(t *testing.T) { suite.Run(t, new(NotAskedBySourceSuite)) }

// asked is a class that asks fighter-skills and fighter-armor, and a
// background that asks nothing.
func notAskedFixture() map[shared.ChoiceSource][]ChoiceID {
	return map[shared.ChoiceSource][]ChoiceID{shared.SourceClass: {FighterSkills, FighterArmor}}
}

func (s *NotAskedBySourceSuite) TestAnAnswerItsSourceAsksPasses() {
	recorded := []ChoiceData{{Source: shared.SourceClass, Category: shared.ChoiceSkills, ChoiceID: FighterSkills,
		SkillSelection: []skills.Skill{skills.Athletics}}}

	s.Nil(NotAskedBySource(recorded, notAskedFixture()))
}

// The class asks fighter-skills; saved under the background it is the
// background's answer, and the background asks nothing.
func (s *NotAskedBySourceSuite) TestAnIdAnotherSourceAsksIsRefused() {
	recorded := []ChoiceData{{Source: shared.SourceBackground, Category: shared.ChoiceSkills, ChoiceID: FighterSkills,
		SkillSelection: []skills.Skill{skills.Athletics}}}

	refusal := NotAskedBySource(recorded, notAskedFixture())

	s.Require().NotNil(refusal)
	s.Equal("Your background does not ask you to choose a skill: Athletics", refusal.Message)
	s.Equal(shared.SourceBackground, refusal.Source)
	s.Equal(FighterSkills, refusal.ChoiceID)
}

// An equipment bundle is named by the items it holds, not its option id.
func (s *NotAskedBySourceSuite) TestABundleIsNamedByItsItems() {
	recorded := []ChoiceData{{Source: shared.SourceBackground, Category: shared.ChoiceEquipment, ChoiceID: FighterArmor,
		OptionID: string(FighterArmorChainMail), EquipmentSelection: []shared.SelectionID{"chain-mail"}}}

	refusal := NotAskedBySource(recorded, notAskedFixture())

	s.Require().NotNil(refusal)
	s.Equal("Your background does not ask you to choose equipment: Chain Mail", refusal.Message)
	s.Equal("Your background does not ask you to choose equipment: Chain Mail", NotAskedWords(recorded[0]))
}

// A name, an ability-score method or a race is no answer, and is never
// refused here.
func (s *NotAskedBySourceSuite) TestAChoiceThatIsNoAnswerIsNotRead() {
	name := "Pat"
	recorded := []ChoiceData{{Source: shared.SourcePlayer, Category: shared.ChoiceName, NameSelection: &name}}

	s.Nil(NotAskedBySource(recorded, notAskedFixture()))
}
