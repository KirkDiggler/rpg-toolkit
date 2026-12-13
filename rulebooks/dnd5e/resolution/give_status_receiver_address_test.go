// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// withoutReceiverAddresses preserves all legacy receipt assertions. The new
// address tests check the field independently against the saved sheets.
func withoutReceiverAddresses(answers []GiveStatusReceiverOutcome) []GiveStatusReceiverOutcome {
	copyAnswers := slices.Clone(answers)
	for i := range copyAnswers {
		copyAnswers[i].Address = dndevents.ConditionAddress{}
	}
	return copyAnswers
}

// receiptRecords loads the stored records from the resolved sheet. A clean
// receiver has no writeback, so the input sheet is still its resolved state.
func (s *GiveStatusTestSuite) receiptRecords(in *Input, out *Output, member string) []*conditions.LinkedCondition {
	var stored []json.RawMessage
	found := false
	for _, participant := range in.Participants {
		if participant.ID() != member {
			continue
		}
		found = true
		if participant.Character != nil {
			stored = participant.Character.Conditions
		} else {
			stored = participant.Monster.Conditions
		}
		break
	}
	s.Require().True(found, "the receiver has a sheet")
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == member {
			stored = sheet.Conditions
		}
	}
	for _, sheet := range out.DirtyMonsters {
		if sheet.ID == member {
			stored = sheet.Conditions
		}
	}
	var records []*conditions.LinkedCondition
	for _, raw := range stored {
		condition, err := conditions.LoadJSON(raw)
		s.Require().NoError(err)
		if linked, ok := condition.(*conditions.LinkedCondition); ok {
			records = append(records, linked)
		}
	}
	return records
}

func (s *GiveStatusTestSuite) requireReceiverAddress(
	in *Input, out *GiveStatusOutput, member, application string, role conditions.LinkedRole, fresh bool,
) dndevents.ConditionAddress {
	s.Require().NotNil(out.Resolved)
	var addresses []dndevents.ConditionAddress
	for _, record := range s.receiptRecords(in, out.Resolved, member) {
		info := record.LinkedApplicationInfo()
		if info.ID == application && info.Role == role {
			addresses = append(addresses, record.ConditionAddress())
		}
	}
	s.Require().Len(addresses, 1, "exactly one matching record is held by %s", member)
	want := addresses[0]
	index := slices.IndexFunc(out.Receivers, func(answer GiveStatusReceiverOutcome) bool { return answer.Member == member })
	s.Require().NotEqual(-1, index, "the receiver has an answer")
	s.Equal(want, out.Receivers[index].Address)
	outcome, ok := out.Resolved.Outcome.(GiveStatusOutcome)
	s.Require().True(ok)
	s.Require().Len(outcome.Receivers, len(out.Receivers))
	s.Equal(want, outcome.Receivers[index].Address)
	if fresh {
		index := slices.IndexFunc(out.Effects, func(effect ImposedEffect) bool {
			return effect.Kind == ImposedCondition && effect.RecipientID == member && effect.Address == want
		})
		s.Require().NotEqual(-1, index, "a fresh giving reports this record in Effects")
	}
	return want
}

func (s *GiveStatusTestSuite) TestReceiverAddressFreshSingleInBothForms() {
	for _, tc := range []struct {
		name string
		list bool
	}{{"Member", false}, {"Members", true}} {
		s.Run(tc.name, func() {
			in := s.keptParty()
			compiled := s.keptStatus(keptWords)
			const id = "single-address"
			out, err := GiveStatus(s.ctx, singleStatusRequest(in, compiled, id, heroID, tc.list))
			s.Require().NoError(err)
			s.requireReceiverAddress(in, out, heroID, id, conditions.LinkedRecipient, true)
		})
	}
}

func (s *GiveStatusTestSuite) TestReceiverAddressFreshGroupAndKeeperAsReceiver() {
	in := s.keptParty()
	const id = "group-address"
	out := s.giveToParty(in, s.keptStatus(keptWords), id, heroID, bardID, wolfID)
	for _, member := range []string{heroID, bardID, wolfID} {
		s.requireReceiverAddress(in, out, member, id, conditions.LinkedRecipient, true)
	}
	s.Len(s.receiptRecords(in, out.Resolved, bardID), 2, "the keeper also holds a coordinator that is not its receipt")
}

func (s *GiveStatusTestSuite) TestReceiverAddressOrdinarySelfGiveNamesTheCoordinator() {
	in := s.keptParty()
	compiled := s.compileStatus("restored", restoredWords)
	const id = "ordinary-address"
	out, err := GiveStatus(s.ctx, singleStatusRequest(in, compiled, id, bardID, false))
	s.Require().NoError(err)
	s.Require().Len(s.receiptRecords(in, out.Resolved, bardID), 2, "ordinary has a coordinator and benefit on the same sheet")
	s.requireReceiverAddress(in, out, bardID, id, conditions.LinkedCoordinator, true)
}

func (s *GiveStatusTestSuite) TestReceiverAddressStandsOnIgnoredRepeatOrSameSetRestart() {
	for _, tc := range []struct {
		name    string
		members []string
		list    bool
	}{
		{"Member", []string{bardID}, false},
		{"Members of one", []string{heroID}, true},
		{"Members of two", []string{heroID, companionID}, true},
	} {
		s.Run(tc.name, func() {
			for _, again := range []status.Again{status.AgainIgnored, status.AgainStartsOver} {
				s.Run(string(again), func() {
					in := s.keptParty()
					compiled := s.partyHeals(again)
					const id = "standing-address"
					input := partyGiveInput(in, compiled, id, tc.members...)
					if !tc.list {
						input.Member, input.Members = tc.members[0], nil
					}
					first, err := GiveStatus(s.ctx, input)
					s.Require().NoError(err)
					s.Require().Len(first.Effects, len(tc.members)+1, "first give establishes the records")
					saveParty(in, first.Resolved.DirtyCharacters)
					out, err := GiveStatus(s.ctx, input)
					s.Require().NoError(err)
					s.Empty(out.Effects, "a repeat is not a delivery")
					for i, member := range tc.members {
						s.Require().True(out.Receivers[i].AlreadyHeld)
						s.Equal(again == status.AgainStartsOver, out.Receivers[i].StartedOver)
						s.requireReceiverAddress(in, out, member, id, conditions.LinkedRecipient, false)
					}
				})
			}
		})
	}
}

func (s *GiveStatusTestSuite) TestReceiverAddressChangedSetNamesRetainedAndNewButNotOmitted() {
	in := s.keptParty()
	compiled := s.partyHeals(status.AgainStartsOver)
	const id = "restart-address"
	s.giveToParty(in, compiled, id, heroID, companionID)
	out := s.giveToParty(in, compiled, id, heroID, bardID)
	s.Require().Len(out.Receivers, 2, "an omitted receiver has no answer")
	s.Equal(heroID, out.Receivers[0].Member)
	s.Equal(bardID, out.Receivers[1].Member)
	s.Require().True(out.Receivers[0].StartedOver)
	s.requireReceiverAddress(in, out, heroID, id, conditions.LinkedRecipient, false)
	s.requireReceiverAddress(in, out, bardID, id, conditions.LinkedRecipient, true)
	s.Require().Len(out.Effects, 1, "a renewed record is not returned as an effect")
	s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", companionID)
}

func (s *GiveStatusTestSuite) TestReceiverAddressAbsentForIgnoredNewcomer() {
	in := s.keptParty()
	compiled := s.partyHeals(status.AgainIgnored)
	const id = "ignored-address"
	s.giveToParty(in, compiled, id, heroID, companionID)
	out := s.giveToParty(in, compiled, id, wolfID)
	s.Require().Len(out.Receivers, 1)
	s.True(out.Receivers[0].NotGivenGivingStands)
	s.Equal(dndevents.ConditionAddress{}, out.Receivers[0].Address)
	s.Empty(s.receiptRecords(in, out.Resolved, wolfID))
}

func (s *GiveStatusTestSuite) TestReceiverAddressAbsentForStatusThatHoldsNothing() {
	in := s.keptParty()
	out, err := s.giveHoldingNothing(in, heroID, []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}})
	s.Require().NoError(err)
	s.Require().Len(out.Receivers, 1)
	s.Len(out.Receivers[0].WhenGiven, 1, "the status did run its act")
	s.Equal(dndevents.ConditionAddress{}, out.Receivers[0].Address)
	s.Empty(s.receiptRecords(in, out.Resolved, heroID))
}

func (s *GiveStatusTestSuite) TestReceiverAddressDistinguishesTwoKeepersOfTheSameStatus() {
	in := s.keptParty()
	compiled := s.keptStatus(keptWords)
	const firstID, secondID = "bard-address", "companion-address"
	first := s.giveToParty(in, compiled, firstID, heroID)
	firstAddress := s.requireReceiverAddress(in, first, heroID, firstID, conditions.LinkedRecipient, true)
	request := singleStatusRequest(in, compiled, secondID, heroID, false)
	request.SourceID = companionID
	second, err := GiveStatus(s.ctx, request)
	s.Require().NoError(err)
	secondAddress := s.requireReceiverAddress(in, second, heroID, secondID, conditions.LinkedRecipient, true)
	s.NotEqual(firstAddress, secondAddress)
	s.Require().Len(s.receiptRecords(in, second.Resolved, heroID), 2)
}
