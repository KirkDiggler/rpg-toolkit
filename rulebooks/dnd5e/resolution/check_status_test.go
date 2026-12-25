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
// saved, with a chooser that takes every offer.
func (s *CheckCourierTestSuite) perception(face, other int, saved ...status.Data) *CheckOutput {
	out, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{face}, other: other}, takeEveryOffer{}, saved...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	return out
}

func (s *CheckCourierTestSuite) TestGuidanceIsOfferedAfterTheDieAndSpentWhenTaken() {
	plain := s.perception(8, 2, status.Data{ID: "marked"})

	out := s.perception(8, 2, status.Data{ID: "guided"})
	s.Equal(plain.Result.Total+2, out.Result.Total, "a chooser that takes: the d4, a 2, joins")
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

// guidedPause is the hero's Perception check on an 8 holding Guidance,
// asked of chooser, which leaves the offer unanswered.
func (s *CheckCourierTestSuite) guidedPause(chooser StatusChooser) *CheckOutput {
	out, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{8}, other: 2}, chooser,
		status.Data{ID: "guided"})
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the check pauses at the offer")
	return out
}

// answerCheck resumes paused with a, the hero holding Guidance again.
func (s *CheckCourierTestSuite) answerCheck(paused *CheckOutput, a Answer) (*CheckOutput, error) {
	out, err := ResumeCheck(s.h.ctx, &CheckResumeInput{
		Pause: *paused.Posed, Answer: a, Roller: &d20Script{other: 2}, Game: s.h.game,
		Character: s.h.member(heroID, status.Data{ID: "guided"}).Character,
	})
	if err == nil {
		s.Empty(unrecordable(out), "encounter would refuse to record the check's roll")
	}
	return out, err
}

func (s *CheckCourierTestSuite) TestAnOfferNoChooserAnswersPausesTheCheck() {
	plain := s.perception(8, 2, status.Data{ID: "marked"})
	for name, chooser := range map[string]StatusChooser{"silent": silentChooser{}, "none": nil} {
		s.Run(name, func() {
			out := s.guidedPause(chooser)
			s.Equal(PauseStatusOffer, out.Posed.Kind)
			s.Equal(heroID, out.Posed.Ask.Audience)
			s.Equal(plain.Result.Total, out.Posed.Ask.Total, "asked after the roll, with the total it made")
			s.Nil(out.Result, "nothing is settled while the offer is open")
		})
	}
}

func (s *CheckCourierTestSuite) TestGuidanceAskedAfterTheRollJoinsOnTakeAndIsKeptOnDecline() {
	plain := s.perception(8, 2, status.Data{ID: "marked"})

	taken, err := s.answerCheck(s.guidedPause(nil), Take(""))
	s.Require().NoError(err)
	s.Require().Nil(taken.Posed)
	s.Require().NotNil(taken.Result)
	s.Equal(8, taken.Result.Roll, "the frozen die is not thrown again")
	s.Equal(plain.Result.Total+2, taken.Result.Total, "taken, the d4, a 2, joins")
	s.Contains(refsOf(taken.Calculation), status.RefOf("guided").String())
	s.Require().NotNil(taken.DirtyCharacter, "the spent die is written back")
	s.Empty(taken.DirtyCharacter.Statuses, "the status ends, emptied")

	declined, err := s.answerCheck(s.guidedPause(nil), Decline())
	s.Require().NoError(err)
	s.Require().NotNil(declined.Result)
	s.Equal(plain.Result.Total, declined.Result.Total, "declined, nothing joins")
	s.NotContains(refsOf(declined.Calculation), status.RefOf("guided").String())
}

func (s *CheckCourierTestSuite) TestAStaleOrMismatchedCheckResumeIsRefused() {
	paused := s.guidedPause(nil)

	stale := &CheckOutput{Posed: &Pause{}}
	*stale.Posed = *paused.Posed
	var h frozenHeader
	s.Require().NoError(json.Unmarshal(stale.Posed.Frozen, &h))
	h.V = PauseVersion - 1
	raw, err := json.Marshal(h)
	s.Require().NoError(err)
	stale.Posed.Frozen = raw
	_, err = s.answerCheck(stale, Take(""))
	s.ErrorIs(err, ErrStalePause)

	wrongKind := &CheckOutput{Posed: &Pause{}}
	*wrongKind.Posed = *paused.Posed
	wrongKind.Posed.Kind = PauseCheckRoll
	_, err = s.answerCheck(wrongKind, Take(""))
	s.ErrorIs(err, ErrBadFrozen, "a pause whose kind is not its frozen header's")

	other := &CheckOutput{Posed: &Pause{}}
	*other.Posed = *paused.Posed
	_, err = ResumeCheck(s.h.ctx, &CheckResumeInput{
		Pause: *other.Posed, Answer: Take(""), Roller: &d20Script{other: 2}, Game: s.h.game,
		Character: s.h.member(allyID).Character,
	})
	s.ErrorIs(err, ErrBadParticipant, "another's sheet does not resume the hero's check")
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

// TestAResumedChecksChooserAnswersTheOffersAfterTheAnswer: the hero holds
// Guidance and Bardic Inspiration; the check, with no chooser, pauses at
// the first offer. Resumed with a chooser ([CheckResumeInput.Chooser]), the
// second offer, which arises after the answer, is taken by it; resumed with
// none, the check pauses again at the second.
func (s *CheckCourierTestSuite) TestAResumedChecksChooserAnswersTheOffersAfterTheAnswer() {
	held := func() []status.Data {
		return []status.Data{{ID: "guided"}, {ID: "inspired", With: map[string]any{"die": "1d6"}}}
	}
	paused, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{8}, other: 2}, nil, held()...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	first := paused.Posed.Ask.Offer

	resume := func(chooser StatusChooser) *CheckOutput {
		out, err := ResumeCheck(s.h.ctx, &CheckResumeInput{
			Pause: *paused.Posed, Answer: Decline(), Roller: &d20Script{other: 2}, Game: s.h.game,
			Character: s.h.member(heroID, held()...).Character, Chooser: chooser,
		})
		s.Require().NoError(err)
		return out
	}

	chosen := resume(takeEveryOffer{})
	s.Require().Nil(chosen.Posed, "the resume's chooser answered the second offer")
	s.Require().NotNil(chosen.Result)
	s.Require().NotNil(chosen.DirtyCharacter, "the second die is spent and written back")
	s.Len(chosen.DirtyCharacter.Statuses, 1, "the declined status is kept, the taken one ends")

	again := resume(nil)
	s.Require().NotNil(again.Posed, "with no chooser the second offer pauses again")
	s.NotEqual(first, again.Posed.Ask.Offer, "it asks about the other status")
}

// TestABystandersStatusChangesNoCheck: what another creature holds is not
// heard on the hero's check (courier plan, reconcile group 8, R8): the
// ally's rage gives no advantage on the hero's Athletics, and its Guidance
// and Bardic Inspiration offer nothing, so a check with no chooser does not
// pause.
func (s *CheckCourierTestSuite) TestABystandersStatusChangesNoCheck() {
	plain, err := s.check(route(skills.Athletics, 10), &d20Script{d20s: []int{8, 17}, other: 2}, nil,
		status.Data{ID: "marked"})
	s.Require().NoError(err)
	out, err := MakeCheck(s.h.ctx, &CheckInput{
		Character:  s.h.member(heroID, status.Data{ID: "marked"}).Character,
		Others:     []Participant{s.h.member(allyID, raging(""), status.Data{ID: "guided"}, status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}})},
		Approaches: []encounter.CheckApproach{route(skills.Athletics, 10)},
		Roller:     &d20Script{d20s: []int{8, 17}, other: 2},
		Game:       s.h.game,
	})
	s.Require().NoError(err)
	s.Nil(out.Posed, "the bystander's offers are not heard")
	s.Require().NotNil(out.Result)
	s.Equal(8, out.Result.Roll, "one die: the bystander's rage is not the checker's")
	s.Equal(plain.Result.Total, out.Result.Total, "nothing the bystander holds joins")
	s.Empty(unrecordable(out))
}

// TestAGuidancePauseShowsItsArithmeticAndTheTakeAddsTheDie: the check
// paused at Guidance shows the roll as it stands, the d20 (named for the
// approach) and the sheet's part (named for the approach too), and the
// face and the total; taken, the resumed check's calculation is that one
// with Guidance's d4 after it.
func (s *CheckCourierTestSuite) TestAGuidancePauseShowsItsArithmeticAndTheTakeAddsTheDie() {
	paused := s.guidedPause(nil)
	ask := paused.Posed.Ask
	s.Require().NotNil(ask.Calculation, "a posed roll shows its arithmetic")
	s.Equal(8, ask.Roll)
	s.Equal(ask.Total, ask.Calculation.Total)
	parts := ask.Calculation.Components
	s.Require().Len(parts, 2, "the d20 and the sheet's part, nothing offered yet")
	s.Require().NotNil(parts[0].Dice)
	s.Equal(20, parts[0].Dice.DieSize)
	s.Equal(8, parts[0].Dice.Subtotal)
	s.Require().NotNil(parts[1].Modifier, "the sheet's part")
	for _, part := range parts {
		s.Require().NotNil(part.Source.Ref, "every part carries its ref")
		s.NotEmpty(part.Source.Name)
	}

	taken, err := s.answerCheck(paused, Take(""))
	s.Require().NoError(err)
	got := taken.Calculation.Components
	s.Require().Len(got, 3)
	s.Equal(parts, got[:2], "the pause's arithmetic, unchanged")
	s.Equal(status.RefOf("guided").String(), got[2].Source.Ref.String(), "then Guidance's die")
	s.Require().NotNil(got[2].Dice)
	s.Equal(4, got[2].Dice.DieSize)
	s.Equal(ask.Total+2, taken.Calculation.Total)
}

// takenOn is every offer a check tells as taken, as who took which status.
func takenOn(out *CheckOutput) [][2]string {
	var taken [][2]string
	for _, act := range out.Acts {
		if act.Taken != nil {
			taken = append(taken, [2]string{act.Taken.By, act.Taken.Ref})
		}
	}
	return taken
}

// TestAGuidanceTakenAtOnceIsToldOnTheCheck: a chooser inside the check
// takes Guidance; the check's acts tell it once, with its label, and a
// declined one tells nothing.
func (s *CheckCourierTestSuite) TestAGuidanceTakenAtOnceIsToldOnTheCheck() {
	out := s.perception(8, 2, status.Data{ID: "guided"})
	s.Equal([][2]string{{heroID, status.RefOf("guided").String()}}, takenOn(out))
	s.Equal("Guidance", out.Acts[0].Taken.Label)

	declined, err := s.check(route(skills.Perception, 10), &d20Script{d20s: []int{8}, other: 2}, decliningChooser{},
		status.Data{ID: "guided"})
	s.Require().NoError(err)
	s.Empty(takenOn(declined), "a declined offer is no act")
}

// TestAGuidanceTakenOnTheResumeIsToldOnceByTheResume: the paused check
// tells no taking; the resume that hears the yes tells it, once.
func (s *CheckCourierTestSuite) TestAGuidanceTakenOnTheResumeIsToldOnceByTheResume() {
	paused := s.guidedPause(nil)
	s.Empty(takenOn(paused), "nothing is taken while the offer is open")

	taken, err := s.answerCheck(paused, Take(""))
	s.Require().NoError(err)
	s.Equal([][2]string{{heroID, status.RefOf("guided").String()}}, takenOn(taken))
}

// TestAYesHeardOnAResumeRidesTheNextPause: the hero holds Guidance and
// Bardic Inspiration; the check pauses at the first, the resume takes it
// and pauses again at the second (a DC of 25 the first die does not
// reach, so the second is still asked). The taking is told on that second pause,
// by the call that heard it, and nowhere else.
func (s *CheckCourierTestSuite) TestAYesHeardOnAResumeRidesTheNextPause() {
	held := func() []status.Data {
		return []status.Data{{ID: "guided"}, {ID: "inspired", With: map[string]any{"die": "1d6"}}}
	}
	paused, err := s.check(route(skills.Perception, 25), &d20Script{d20s: []int{8}, other: 2}, nil, held()...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	first := paused.Posed.Ask.Offer.Ref.String()

	again, err := ResumeCheck(s.h.ctx, &CheckResumeInput{
		Pause: *paused.Posed, Answer: Take(""), Roller: &d20Script{other: 2}, Game: s.h.game,
		Character: s.h.member(heroID, held()...).Character,
	})
	s.Require().NoError(err)
	s.Require().NotNil(again.Posed, "the second offer pauses again")
	s.Equal([][2]string{{heroID, first}}, takenOn(again), "the first yes rides the second pause")
}

// TestAStatusGrantingAdvantageIsLabelledAsTheLegacyConditionWas: Raging's
// advantage on the hero's Athletics names Raging and the role word
// "condition", as the legacy check's condition source carried it
// (CheckModifierSource SourceType, the roll source's Label).
func (s *CheckCourierTestSuite) TestAStatusGrantingAdvantageIsLabelledAsTheLegacyConditionWas() {
	out, err := s.check(route(skills.Athletics, 10), &d20Script{d20s: []int{3, 17}}, nil, raging(""))
	s.Require().NoError(err)
	die := dieOf(s.T(), out.Calculation)
	s.Require().NotNil(die.Keep)
	s.Require().Len(die.Keep.Granted, 1)
	s.Equal("Raging", die.Keep.Granted[0].Name)
	s.Equal("condition", die.Keep.Granted[0].Label)
}
