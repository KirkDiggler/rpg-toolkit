// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func (s *GiveStatusTestSuite) TestPartyRefusesChangedSetRestartWithoutTouchingTheStandingGiving() {
	for _, tc := range []struct {
		name, receiver, reason string
		want                   error
	}{
		{"unhealable newcomer", wolfID, "target cannot receive healing", ErrBadAction},
		{"receiver with no sheet", "absent", `"absent" is not in the run`, ErrBadParticipant},
	} {
		s.Run(tc.name, func() {
			in := s.keptParty()
			compiled := s.keptStatus(concentratesOn("Standing prayer", "wisdom"))
			compiled.Again = status.AgainStartsOver
			compiled.WhenGiven = []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}}
			const id = "cannot-restart"
			s.giveToParty(in, compiled, id, heroID, companionID)
			in.Participants[3].Monster.HitPoints = 0
			before, err := json.Marshal(in.Participants)
			s.Require().NoError(err)
			s.requirePartyRefused(partyGiveInput(in, compiled, id, heroID, tc.receiver), tc.want, tc.reason)
			after, err := json.Marshal(in.Participants)
			s.Require().NoError(err)
			s.Equal(before, after)
			s.Equal([]keptGiving{{id, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
			s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))
		})
	}
}

func (s *GiveStatusTestSuite) TestPartyRestartsForAWhollyDifferentSet() {
	in := s.keptParty()
	compiled := s.partyHeals(status.AgainStartsOver)
	const id = "disjoint-party"
	s.giveToParty(in, compiled, id, heroID, companionID)
	out := s.giveToParty(in, compiled, id, bardID, wolfID)
	s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", heroID, companionID)
	s.Equal([]GiveStatusReceiverOutcome{
		{Member: bardID, WhenGiven: partyHealingActions(9, 9)},
		{Member: wolfID, WhenGiven: partyHealingActions(11, 11)},
	}, withoutReceiverAddresses(out.Receivers))
	s.Require().Len(out.Effects, 2)
	s.Equal(bardID, out.Effects[0].RecipientID)
	s.Equal(wolfID, out.Effects[1].RecipientID)
	s.Empty(s.heldGivings(s.partySheet(in, heroID)))
	s.Empty(s.heldGivings(s.partySheet(in, companionID)))
	s.ElementsMatch([]keptGiving{{id, conditions.LinkedCoordinator}, {id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, bardID)))
	s.Require().Len(s.monsterSheet(out.Resolved, wolfID).Conditions, 1)
}

func (s *GiveStatusTestSuite) TestPartyRestartReportsOnlyTheOtherConcentrationsRecast() {
	in := s.keptParty()
	const id = "restarting-giving"
	s.giveToParty(in, s.partyHeals(status.AgainStartsOver), id, heroID, companionID)
	older := s.compiledAs("older-prayer", concentratesOn("Older prayer", "wisdom"))
	s.giveToPartyMember(in, older, heroID)
	newGiving := s.keptStatus(concentratesOn("Kept blessing", "wisdom"))
	newGiving.Again = status.AgainStartsOver
	out := s.giveToParty(in, newGiving, id, bardID, heroID)
	s.Require().Len(out.Resolved.ConcentrationBreaks, 1)
	broke := out.Resolved.ConcentrationBreaks[0]
	s.Equal("Older prayer", broke.Spell.Name)
	s.Equal(conditions.ConcentrationEndedRecast, broke.Reason)
	s.keptRemovals(broke.Removed, "Older prayer", conditions.ConcentrationEndedRecast, heroID)
	s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", companionID)
	s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
}

func (s *GiveStatusTestSuite) TestPartyRestartWritesTheDroppedMonster() {
	in := s.keptParty()
	compiled := s.partyHeals(status.AgainStartsOver)
	const id = "monster-dropped"
	first := s.giveToParty(in, compiled, id, heroID, wolfID)
	wolf := s.monsterSheet(first.Resolved, wolfID)
	s.Require().Len(wolf.Conditions, 1)
	in.Participants[3].Monster = wolf
	out := s.giveToParty(in, compiled, id, heroID, companionID)
	s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", wolfID)
	s.Empty(s.monsterSheet(out.Resolved, wolfID).Conditions)
}

func (s *GiveStatusTestSuite) TestPartyRepeatWithZeroAgainIgnoresTheNewcomer() {
	in := s.keptParty()
	compiled := s.partyHeals(status.AgainStartsOver)
	const id = "zero-again"
	s.giveToParty(in, compiled, id, heroID, companionID)
	req := partyGiveInput(in, compiled, id, bardID, heroID)
	req.Again = ""
	out, err := GiveStatus(s.ctx, req)
	s.Require().NoError(err)
	s.Equal([]GiveStatusReceiverOutcome{
		{Member: bardID, NotGivenGivingStands: true}, {Member: heroID, AlreadyHeld: true},
	}, withoutReceiverAddresses(out.Receivers))
	s.singleRepeatWritesNothing(out)
}

func (s *GiveStatusTestSuite) TestOrdinarySelfGiveStillRefusesItsIDOnADifferentReceiver() {
	in := s.keptParty()
	compiled := s.compileStatus("restored", restoredWords)
	s.giveToPartyMember(in, compiled, bardID)
	for _, list := range []bool{false, true} {
		request := singleStatusRequest(in, compiled, compiled.DefinitionID+":"+bardID, heroID, list)
		s.requirePartyRefused(request, ErrBadAction, `application id "restored:bard" already exists`)
	}
}
