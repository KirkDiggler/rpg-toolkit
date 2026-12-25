// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// removing is a contest whose failure ends the status st the hero holds,
// with reason.
func removing(st, reason string, roll int) Machine {
	return NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(), SourceName: mockeryName,
		Roller: facedRoller{d20: roll, other: psychicFace},
		Removal: &ConditionRemoval{Owner: dnd5eEvents.ConditionAddress{
			MemberID: heroID, ConditionRef: status.RefOf(st).String(),
		}, Reason: reason},
	})
}

// TestAContestGivesItsStatusesFromItsEffect: a failed save gives the
// contest's Statuses as a strike's hit gives its own: the instigator is
// the giver, told beside the address, and what was given with is told.
func (s *ContestDamageTestSuite) TestAContestGivesItsStatusesFromItsEffect() {
	out, err := s.resolve(s.saver(14), mock(nil, prone(), straightRoll), nil, nil)
	s.Require().NoError(err)

	outcome := s.outcome(out)
	s.Require().False(outcome.Succeeded)
	s.Require().Len(outcome.Imposed, 1)
	given := outcome.Imposed[0]
	s.Equal(ImposedCondition, given.Kind)
	s.Equal(status.RefOf("prone").String(), given.Ref.String())
	s.Equal(heroID, given.RecipientID)
	s.Equal(heroID, given.Address.MemberID)
	s.Equal(bardID, given.GiverID, "the instigator gave it")
	s.NotEmpty(given.Given, "what it was given with is told")

	sheet := s.sheet(out, heroID)
	s.Require().Len(sheet.Statuses, 1)
	s.Equal("prone", sheet.Statuses[0].ID)
	s.Empty(sheet.Conditions, "a contest gives a status, never a condition blob")
}

// TestAMadeSaveGivesNothing: a made save gives none of the Statuses.
func (s *ContestDamageTestSuite) TestAMadeSaveGivesNothing() {
	out, err := s.resolve(s.saver(14), mock(nil, prone(), 20), nil, nil)
	s.Require().NoError(err)

	outcome := s.outcome(out)
	s.Require().True(outcome.Succeeded)
	s.Empty(outcome.Imposed)
	s.Equal(status.RefOf("prone").String(), outcome.AtStake.Ref.String(), "and still says what was resisted")
}

// TestASaverWhoseStatusRefusesARepeatKeepsIt: a saver already immune to
// sanctuary keeps what it holds (its Again is Ignore); the failed save
// gives nothing more, as a cast skips a holder that refuses.
func (s *ContestDamageTestSuite) TestASaverWhoseStatusRefusesARepeatKeepsIt() {
	saver := s.saver(14)
	saver.Statuses = []status.Data{{ID: "sanctuary_immune"}}
	immune := []combatActions.StatusGiving{{ID: "sanctuary_immune"}}

	out, err := s.resolve(saver, mock(nil, immune, straightRoll), nil, nil)
	s.Require().NoError(err)

	outcome := s.outcome(out)
	s.Require().False(outcome.Succeeded)
	s.Empty(outcome.Imposed, "nothing was given")
}

// TestAContestRefusesWhatStatusesDoNotCarry: an author's status, or one
// given for rounds, is refused before a die, in the cast door's words.
func (s *ContestDamageTestSuite) TestAContestRefusesWhatStatusesDoNotCarry() {
	for name, g := range map[string]combatActions.StatusGiving{
		"rounds": {ID: "prone", Rounds: 2},
	} {
		s.Run(name, func() {
			out, err := s.resolve(s.saver(14), mock(nil, []combatActions.StatusGiving{g}, straightRoll), nil, nil)
			s.Require().ErrorIs(err, ErrBadAction)
			s.Contains(err.Error(), "is not carried yet")
			s.Nil(out)
		})
	}
}

// TestAFailedSaveEndsTheStatusItsRemovalNames: the status ends on its
// member with the removal's reason, told as any ending is (Output.Ended)
// and as a removal in the contest's record.
func (s *ContestDamageTestSuite) TestAFailedSaveEndsTheStatusItsRemovalNames() {
	saver := s.saver(14)
	saver.Statuses = []status.Data{{ID: "dodging"}}

	out, err := s.resolve(saver, removing("dodging", "damaged", straightRoll), nil, nil)
	s.Require().NoError(err)

	outcome := s.outcome(out)
	s.Require().False(outcome.Succeeded)
	s.Require().Len(outcome.Imposed, 1)
	s.Equal(ImposedConditionRemoved, outcome.Imposed[0].Kind)
	s.Equal("damaged", outcome.Imposed[0].Reason)
	s.Equal(status.RefOf("dodging").String(), outcome.Imposed[0].Address.ConditionRef)

	s.Require().Len(out.Ended, 1, "the ending is told once")
	s.Equal(encounter.ResultConditionRemoved, out.Ended[0].Kind)
	s.Equal(status.RefOf("dodging").String(), out.Ended[0].Address.ConditionRef)
	s.Equal("damaged", out.Ended[0].Reason)
	s.Equal(outcome.Imposed[0].Name, out.Ended[0].Name, "named alike")

	s.Empty(s.sheet(out, heroID).Statuses, "and it is no longer held")
}

// TestAMadeSaveKeepsTheStatus: a made save ends nothing.
func (s *ContestDamageTestSuite) TestAMadeSaveKeepsTheStatus() {
	saver := s.saver(14)
	saver.Statuses = []status.Data{{ID: "dodging"}}

	out, err := s.resolve(saver, removing("dodging", "damaged", 20), nil, nil)
	s.Require().NoError(err)

	s.Require().True(s.outcome(out).Succeeded)
	s.Empty(out.Ended)
}

// TestARemovalOfAStatusNotHeldEndsNothing: nothing is told for a status
// the member does not hold.
func (s *ContestDamageTestSuite) TestARemovalOfAStatusNotHeldEndsNothing() {
	out, err := s.resolve(s.saver(14), removing("dodging", "damaged", straightRoll), nil, nil)
	s.Require().NoError(err)

	s.Require().False(s.outcome(out).Succeeded)
	s.Empty(s.outcome(out).Imposed)
	s.Empty(out.Ended)
}

// TestARemovalNamingAConditionIsRefused: a removal over statuses names a
// status; a condition ref is refused before a die.
func (s *ContestDamageTestSuite) TestARemovalNamingAConditionIsRefused() {
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(),
		Roller: facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &ConditionRemoval{Owner: dnd5eEvents.ConditionAddress{
			MemberID: heroID, ConditionRef: refs.Conditions.Dodging().String(),
		}, Reason: "damaged"},
	})
	out, err := s.resolve(s.saver(14), machine, nil, nil)
	s.Require().ErrorIs(err, ErrStatusesUnheard)
	s.Nil(out)
}

// TestAReplacedCopyIsToldReplaced: a saver already prone is given prone
// again (its Again is Replace): the old copy is told coming off with the
// reason replaced, ahead of the new one going on, and is no ending of the
// call's, as the saver holds prone throughout.
func (s *ContestDamageTestSuite) TestAReplacedCopyIsToldReplaced() {
	saver := s.saver(14)
	saver.Statuses = []status.Data{{ID: "prone"}}

	out, err := s.resolve(saver, mock(nil, prone(), straightRoll), nil, nil)
	s.Require().NoError(err)

	imposed := s.outcome(out).Imposed
	s.Require().Len(imposed, 2)
	s.Equal(ImposedConditionRemoved, imposed[0].Kind, "the old copy comes off first")
	s.Equal(ConditionReplacedReason, imposed[0].Reason)
	s.Equal(status.RefOf("prone").String(), imposed[0].Address.ConditionRef)
	s.Equal("Prone", imposed[0].Name)
	s.Equal(ImposedCondition, imposed[1].Kind, "then the new one goes on")
	s.Empty(out.Ended, "the saver held prone throughout")
	s.Len(s.sheet(out, heroID).Statuses, 1, "and holds one copy")
}
