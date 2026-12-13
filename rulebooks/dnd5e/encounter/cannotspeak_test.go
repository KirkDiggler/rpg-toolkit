// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	speechLine  = "ask-the-way"
	speechLever = encounter.PropID("speech-lever")
)

// asleep is the sheet answer of a member held by the status named Asleep.
var asleep = []string{"Asleep"}

type CannotSpeakSuite struct {
	suite.Suite
	enc           *encounter.Encounter
	sheets        sheetFacts
	participation *scriptedParticipation
}

func TestCannotSpeakSuite(t *testing.T) { suite.Run(t, new(CannotSpeakSuite)) }

func (s *CannotSpeakSuite) SetupTest() {
	s.sheets = sheetFacts{alice: {}, goblin: {}, bob: {}}
	s.participation = &scriptedParticipation{members: make(map[encounter.MemberID]encounter.MemberParticipation)}
	setup := participationSetup(s.participation,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: cellAt(2, 2)},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: cellAt(3, 2), Options: []encounter.Option{{
			ID: speechLine, Say: "Which way is the bridge?",
			Check:   []encounter.CheckApproach{{Ability: "persuasion", DC: 10}},
			Success: []encounter.Answer{{Weight: 1, Say: "Take the north road.", Fact: "north-road"}},
			Failure: []encounter.Answer{{Weight: 1, Say: "Stay clear of the ford.", Fact: "ford-danger"}},
			Grants: []encounter.RowGrant{
				{Row: 0, Consequence: speechNote("trusted")},
				{Row: 0, Failure: true, Consequence: speechNote("wary")},
			},
		}}},
		encounter.MemberInput{ID: bob, Kind: encounter.KindPlayer, Position: cellAt(2, 3)},
	)
	setup.Sheets = s.sheets
	setup.Field.Props = []encounter.PropInput{{
		ID: speechLever, Ref: "test:props:lever", At: cellAt(1, 2), BlocksMovement: no(), BlocksLineOfSight: no(),
		Options: []encounter.Option{{ID: "pull", Do: "Pull the lever.", Seen: "pulls the lever"}},
	}}
	enc, err := encounter.NewEncounter(setup)
	s.Require().NoError(err)
	s.enc = enc
}

func speechNote(value string) encounter.Consequence {
	return encounter.Consequence{Recognize: &encounter.Recognition{
		Topic: "visitor", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker, As: value,
	}}
}

func (s *CannotSpeakSuite) offer() encounter.OfferedOption {
	offered, err := s.enc.OptionsForHaving(alice, goblin, nil)
	s.Require().NoError(err)
	s.Require().Len(offered, 1)
	s.Require().Equal(speechLine, offered[0].ID)
	return offered[0]
}

func (s *CannotSpeakSuite) speak(revision uint64, beaten bool) (*encounter.SpeakOutput, error) {
	total := 7
	if beaten {
		total = 15
	}
	return s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Actor: alice, Target: goblin, OptionID: speechLine, Revision: revision, Range: speakReach,
		Skill: "persuasion", DC: 10, Total: total, Beaten: beaten, Roller: rollsLowest{},
	})
}

func (s *CannotSpeakSuite) landLine() {
	out, err := s.speak(s.offer().Revision, true)
	s.Require().NoError(err)
	s.Require().NotZero(out.Seq, "the standing speaker's line was recorded")
	s.Require().NotNil(out.Answered, "the standing target answered")
}

// unchangedSpeech checks the entire record (all audiences), every holder's
// intel, and the offer's revision once the hold is lifted. A verdict that
// slipped through could teach a new fact and replace the target's note.
func (s *CannotSpeakSuite) unchangedSpeech(heldMember encounter.MemberID) func() {
	revision := s.offer().Revision
	record, err := s.enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	var intelChecks []func()
	for _, id := range []encounter.MemberID{alice, goblin, bob} {
		before, err := s.enc.View(&encounter.ViewInput{Member: id})
		s.Require().NoError(err)
		intelChecks = append(intelChecks, func() {
			after, err := s.enc.View(&encounter.ViewInput{Member: id})
			s.Require().NoError(err)
			s.Equal(before, after, "%s learned nothing", id)
		})
	}
	return func() {
		after, err := s.enc.ReadRecord(&encounter.ReadRecordInput{})
		s.Require().NoError(err)
		s.Equal(record, after, "no beat was written for anybody")
		for _, check := range intelChecks {
			check()
		}
		s.sheets[heldMember] = encounter.SheetFacts{}
		s.Equal(revision, s.offer().Revision, "the line's revision did not change")
	}
}

func (s *CannotSpeakSuite) TestSpeakerCannotSayTheLine() {
	s.landLine()
	revision := s.offer().Revision
	unchanged := s.unchangedSpeech(alice)
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep}

	_, err := s.speak(revision, false)
	s.Require().ErrorIs(err, encounter.ErrCannotSpeak)
	var refusal *encounter.CannotSpeakError
	s.Require().ErrorAs(err, &refusal)
	s.Equal(encounter.MemberID(alice), refusal.Member)
	s.Equal(asleep, refusal.HeldBy)
	s.Equal("You are Asleep; you cannot speak.", refusal.Error())
	unchanged()
}

func (s *CannotSpeakSuite) TestSpeakerRefusalNamesBothHoldsInOrder() {
	s.landLine()
	revision := s.offer().Revision
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: []string{"Asleep", "Gagged"}}

	_, err := s.speak(revision, false)
	var refusal *encounter.CannotSpeakError
	s.Require().ErrorAs(err, &refusal)
	s.Equal("You are Asleep and Gagged; you cannot speak.", refusal.Error())
}

func (s *CannotSpeakSuite) TestChooseOptionRefusesSpeakerUnableToSpeak() {
	in := &encounter.ChooseOptionInput{Actor: alice, Target: goblin, OptionID: speechLine, Revision: s.offer().Revision, Range: speakReach}
	_, err := s.enc.ChooseOption(in)
	s.Require().NoError(err)
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep}

	_, err = s.enc.ChooseOption(in)
	s.Require().ErrorIs(err, encounter.ErrCannotSpeak)
}

func (s *CannotSpeakSuite) TestReserveRefusesSpeakerUnableToSpeak() {
	in := &encounter.ReserveInput{Actor: alice, Target: goblin, OptionID: speechLine, Revision: s.offer().Revision, Range: speakReach}
	_, err := s.enc.Reserve(in)
	s.Require().NoError(err)
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep}

	_, err = s.enc.Reserve(in)
	s.Require().ErrorIs(err, encounter.ErrCannotSpeak)
}

func (s *CannotSpeakSuite) TestTargetCannotAnswerTheLine() {
	s.landLine()
	revision := s.offer().Revision
	unchanged := s.unchangedSpeech(goblin)
	s.sheets[goblin] = encounter.SheetFacts{CannotSpeak: asleep}

	_, err := s.speak(revision, false)
	s.Require().ErrorIs(err, encounter.ErrCannotAnswer)
	var refusal *encounter.CannotAnswerError
	s.Require().ErrorAs(err, &refusal)
	s.Equal(encounter.MemberID(goblin), refusal.Target)
	s.Equal(asleep, refusal.HeldBy)
	s.Contains(refusal.Error(), string(goblin))
	s.Contains(refusal.Error(), "Asleep")
	unchanged()
}

func (s *CannotSpeakSuite) TestSpeakerRefusalPrecedesDownTarget() {
	s.landLine()
	revision := s.offer().Revision
	s.participation.members[goblin] = encounter.MemberParticipation{Down: true, Turn: encounter.TurnParticipationWait}
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep}

	_, err := s.speak(revision, false)
	s.Require().ErrorIs(err, encounter.ErrCannotSpeak)
}

func (s *CannotSpeakSuite) TestDownTargetStillRefusedAsDownWhenUnableToSpeak() {
	s.landLine()
	revision := s.offer().Revision
	s.participation.members[goblin] = encounter.MemberParticipation{Down: true, Turn: encounter.TurnParticipationWait}
	s.sheets[goblin] = encounter.SheetFacts{CannotSpeak: asleep}

	_, err := s.speak(revision, false)
	s.Require().ErrorIs(err, encounter.ErrMemberDown)
}

func (s *CannotSpeakSuite) TestSpeakerUnableToSpeakHasNoOffer() {
	s.offer()
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep}

	offered, err := s.enc.OptionsForHaving(alice, goblin, nil)
	s.Require().NoError(err)
	s.Equal([]encounter.OfferedOption{}, offered)
}

func (s *CannotSpeakSuite) TestTargetUnableToSpeakMakesNoOffer() {
	s.offer()
	s.sheets[goblin] = encounter.SheetFacts{CannotSpeak: asleep}

	offered, err := s.enc.OptionsForHaving(alice, goblin, nil)
	s.Require().NoError(err)
	s.Equal([]encounter.OfferedOption{}, offered)
}

func (s *CannotSpeakSuite) TestPropOptionIsStillOfferedAndUsable() {
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep}
	offered, err := s.enc.PropOptionsFor(alice, speechLever)
	s.Require().NoError(err)
	s.Require().NotEmpty(offered)

	out, err := s.enc.Interact(&encounter.InteractInput{
		Actor: alice, Prop: speechLever, OptionID: offered[0].ID, Revision: offered[0].Revision,
		Range: speakReach, Roller: rollsLowest{},
	})
	s.Require().NoError(err)
	s.NotZero(out.Seq)
}

func (s *CannotSpeakSuite) TestBlankSpeechHoldNameIsInvalid() {
	s.landLine()
	revision := s.offer().Revision
	s.sheets[alice] = encounter.SheetFacts{CannotSpeak: []string{" \t"}}

	_, err := s.speak(revision, false)
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
}

func (s *CannotSpeakSuite) TestMemberUnableToMoveStillSpeaks() {
	s.sheets[alice] = encounter.SheetFacts{CannotMove: held}
	s.landLine()
}
