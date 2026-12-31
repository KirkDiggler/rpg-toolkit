// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// SiblingNoteSuite holds two questions at one step that can refuse each
// other's picks (rpg-project#2077, as drawn for Kirk): each notes the
// pick already recorded for the other, whichever was answered first. The
// option stays listed, noted not removed, and a pick of it in both is
// still refused.
type SiblingNoteSuite struct {
	suite.Suite
}

func TestSiblingNoteSuite(t *testing.T) { suite.Run(t, new(SiblingNoteSuite)) }

// nature is a Human Acolyte Nature cleric whose cleric cantrips are
// clerics and druid cantrip is druid; nil leaves that question unanswered.
func (s *SiblingNoteSuite) nature(cleric, druid []spells.Spell) *Draft {
	p := &IfProficientSuite{}
	p.SetT(s.T())
	d := p.cleric(races.Human, "", classes.NatureDomain)
	in := classFromOffer(d, classes.Cleric, classes.NatureDomain)
	in.Choices.Cantrips = cleric
	var kept []choices.Submission
	for _, sub := range in.Choices.SubclassChoices {
		if sub.ChoiceID != choices.ClericNatureCantrip {
			kept = append(kept, sub)
		}
	}
	if druid != nil {
		kept = append(kept, choices.Submission{Category: shared.ChoiceCantrips, ChoiceID: choices.ClericNatureCantrip,
			Values: []shared.SelectionID{druid[0]}})
	}
	in.Choices.SubclassChoices = kept
	s.Require().NoError(d.SetClass(in))
	return d
}

// labels is the cleric cantrip question's label and the Nature druid
// cantrip question's, as the class offers them, and whether each still
// lists Guidance.
func (s *SiblingNoteSuite) labels(d *Draft) (cleric, druid string) {
	reqs := d.ClassRequirements()
	s.Require().NotNil(reqs.Cantrips)
	s.Contains(reqs.Cantrips.Options, spells.Guidance, "noted, not removed")
	cleric = reqs.Cantrips.Label
	for _, c := range reqs.AdditionalCantrips {
		if c.ID == choices.ClericNatureCantrip {
			druid = c.Label
			s.Contains(c.Options, spells.Guidance, "noted, not removed")
		}
	}
	return cleric, druid
}

// The cleric cantrips answered first with Guidance: the druid question
// says so; the cleric question, with no druid pick yet, says nothing.
func (s *SiblingNoteSuite) TestTheDruidQuestionNotesTheClericPick() {
	cleric, druid := s.labels(s.nature([]spells.Spell{spells.Guidance, spells.Light, spells.SacredFlame}, nil))
	s.Equal("Choose 1 druid cantrip (Nature Domain; Guidance is your cleric cantrip pick)", druid)
	s.Equal("Choose 3 cantrips", cleric)
}

// The druid cantrip answered first with Guidance: the cleric question
// says so.
func (s *SiblingNoteSuite) TestTheClericQuestionNotesTheDruidPick() {
	cleric, druid := s.labels(s.nature(nil, []spells.Spell{spells.Guidance}))
	s.Equal("Choose 3 cantrips (Guidance is your Nature Domain cantrip pick)", cleric)
	s.Equal("Choose 1 druid cantrip (Nature Domain)", druid)
}

// Guidance taken in both: each notes the other, and the pick is still
// refused, in the judge's words.
func (s *SiblingNoteSuite) TestGuidanceInBothIsNotedOnBothAndStillRefused() {
	d := s.nature([]spells.Spell{spells.Guidance, spells.Light, spells.SacredFlame}, []spells.Spell{spells.Guidance})
	cleric, druid := s.labels(d)
	s.Equal("Choose 3 cantrips (Guidance is your Nature Domain cantrip pick)", cleric)
	s.Equal("Choose 1 druid cantrip (Nature Domain; Guidance is your cleric cantrip pick)", druid)
	err := d.ValidateChoices()
	s.Require().Error(err)
	s.Contains(err.Error(), "Guidance is chosen more than once")
}

// The note is general: any two questions of one kind at one step that
// record one thing are each told the other's pick, skills as cantrips.
// No content asks two overlapping skill questions at one step today; the
// questions here are the test's.
func (s *SiblingNoteSuite) TestTwoSkillQuestionsAtOneStepNoteEachOther() {
	reqs := &choices.Requirements{
		Skills: &choices.SkillRequirement{ID: "class-skills", Count: 1,
			Options: []skills.Skill{skills.Arcana, skills.Nature}, Label: "Choose a skill"},
		AdditionalSkills: []*choices.SkillRequirement{{ID: "sub-skills", Count: 1,
			Options: []skills.Skill{skills.Nature, skills.Survival}, Label: "Choose a domain skill"}},
	}
	recorded := map[choices.ChoiceID]string{"class-skills": "cleric skill", "sub-skills": "Nature Domain skill"}
	offerHeld(reqs, heldNow{
		skill:    func(skills.Skill) bool { return false },
		tool:     func(string) bool { return false },
		language: func(languages.Language) bool { return false },
		sibling: func(_ shared.ChoiceCategory, question choices.ChoiceID, id string) string {
			if id != string(skills.Nature) {
				return ""
			}
			for other, name := range recorded {
				if other != question {
					return name
				}
			}
			return ""
		},
	})
	s.Equal("Choose a skill (Nature is your Nature Domain skill pick)", reqs.Skills.Label)
	s.Equal("Choose a domain skill (Nature is your cleric skill pick)", reqs.AdditionalSkills[0].Label)
	s.Contains(reqs.Skills.Options, skills.Nature, "noted, not removed")
}
