// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CheckCourierTestSuite drives the check door on the statuses path: what
// the checker's statuses answer joins its ability check.
type CheckCourierTestSuite struct {
	suite.Suite

	// h is the courier suite's scenes and helpers over the save site.
	h *CourierTestSuite
}

func TestCheckCourierSuite(t *testing.T) {
	suite.Run(t, new(CheckCourierTestSuite))
}

func (s *CheckCourierTestSuite) SetupTest() {
	s.h = statusSuite(s.T())
}

// check is the hero's check through approach, holding saved.
func (s *CheckCourierTestSuite) check(approach encounter.CheckApproach, roller dice.Roller, chooser StatusChooser,
	saved ...status.Data,
) (*CheckOutput, error) {
	out, err := MakeCheck(s.h.ctx, &CheckInput{
		Character:  s.h.member(heroID, saved...).Character,
		Approaches: []encounter.CheckApproach{approach},
		Roller:     roller,
		Game:       s.h.game,
		Chooser:    chooser,
	})
	if err == nil {
		s.Empty(unrecordable(out), "encounter would refuse to record the check's roll")
	}
	return out, err
}

// perception is the hero's Perception check against DC 10 on face, holding
// saved.
func (s *CheckCourierTestSuite) perception(face, other int, saved ...status.Data) *CheckOutput {
	out, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{face}, other: other}, nil, saved...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	return out
}

func (s *CheckCourierTestSuite) TestGuidanceIsOfferedAfterTheDieAndSpentWhenTaken() {
	plain := s.perception(8, 2, status.Data{ID: "marked"})

	out := s.perception(8, 2, status.Data{ID: "guided"})
	s.Equal(plain.Result.Total+2, out.Result.Total, "the door's chooser takes the offer: the d4, a 2, joins")
	s.Contains(refsOf(out.Calculation), status.RefOf("guided").String())
	s.Require().NotNil(out.DirtyCharacter, "the spent die is written back")
	s.Empty(out.DirtyCharacter.Statuses, "the status ends, emptied")
}

func (s *CheckCourierTestSuite) TestBardicInspirationIsOfferedOnACheckAndSpentWhenTaken() {
	plain := s.perception(8, 5, status.Data{ID: "marked"})

	out := s.perception(8, 5, status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}})
	s.Equal(plain.Result.Total+5, out.Result.Total, "its d6, a 5, joins")
	s.Contains(refsOf(out.Calculation), status.RefOf("inspired").String())
	s.Require().NotNil(out.DirtyCharacter)
	s.Empty(out.DirtyCharacter.Statuses)
}

func (s *CheckCourierTestSuite) TestADeclinedOfferKeepsItsDieAndChangesNoSheet() {
	plain := s.perception(8, 2, status.Data{ID: "marked"})

	out, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{8}, other: 2}, decliningChooser{},
		status.Data{ID: "guided", Have: map[string]int{"die": 1}})
	s.Require().NoError(err)
	s.Equal(plain.Result.Total, out.Result.Total)
	s.Nil(out.DirtyCharacter, "nothing was spent")
}

func (s *CheckCourierTestSuite) TestAnOfferNoChooserAnswersRefusesTheCheck() {
	out, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{8}, other: 2}, silentChooser{},
		status.Data{ID: "guided"})
	s.Require().ErrorIs(err, ErrStepNotHere, "the check door cannot pause")
	s.Nil(out)
}

func (s *CheckCourierTestSuite) TestRagingGivesAdvantageOnStrengthChecksOnly() {
	str, err := s.check(route(skills.Athletics, 10), &d20Script{d20s: []int{3, 17}}, nil, raging(""))
	s.Require().NoError(err)
	s.Equal(17, str.Result.Roll, "the higher of two on Athletics")

	wis, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{3, 17}}, nil, raging(""))
	s.Require().NoError(err)
	s.Equal(3, wis.Result.Roll, "one die on Perception")
}

func (s *CheckCourierTestSuite) TestBlessDoesNotTouchACheck() {
	plain := s.perception(8, 3, status.Data{ID: "marked"})
	out := s.perception(8, 3, status.Data{ID: "blessed"})
	s.Equal(plain.Result.Total, out.Result.Total, "bless is attacks and saves")
}

func (s *CheckCourierTestSuite) TestACreatureHoldingBothRunsLegacy() {
	both := s.h.member(heroID, status.Data{ID: "guided", Have: map[string]int{"die": 1}}).Character
	both.Conditions = []json.RawMessage{s.h.scenes.dodging()}
	out, err := MakeCheck(s.h.ctx, &CheckInput{
		Character:  both,
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Roller:     &d20Script{d20s: []int{8}, other: 2},
		Game:       s.h.game,
		Chooser:    silentChooser{},
	})
	s.Require().NoError(err, "no status is heard, so nothing is offered to a chooser that would refuse it")
	s.Require().NotNil(out.Result)
	s.Equal(8, out.Result.Roll)
	s.NotContains(refsOf(out.Calculation), status.RefOf("guided").String(), "the guidance die is not offered")
	if out.DirtyCharacter != nil {
		s.Equal([]status.Data{{ID: "guided", Have: map[string]int{"die": 1}}}, out.DirtyCharacter.Statuses,
			"the held status is carried untouched")
	}
}
