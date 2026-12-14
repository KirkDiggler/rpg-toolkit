// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func singleStatusRequest(in *Input, compiled *status.CompileOutput, id, receiver string, list bool) *GiveStatusInput {
	if list {
		return partyGiveInput(in, compiled, id, receiver)
	}
	req := partyGiveInput(in, compiled, id)
	req.Member = receiver
	return req
}

// Control: the unchanged kept set of one keeps its record under either again
// value, whether the caller spells it Member or Members.
func (s *GiveStatusTestSuite) TestControlKeptSingleSameReceiverOnlyReplaysActs() {
	for _, form := range []struct {
		name string
		list bool
	}{{"Member", false}, {"Members", true}} {
		s.Run(form.name, func() {
			for _, mode := range []status.Again{status.AgainIgnored, status.AgainStartsOver} {
				s.Run(string(mode), func() {
					in := s.keptParty()
					s.partySheet(in, heroID).HitPoints = 6
					compiled := s.partyHeals(mode)
					const id = "one-retained-receiver"
					first, err := GiveStatus(s.ctx, singleStatusRequest(in, compiled, id, heroID, form.list))
					s.Require().NoError(err)
					s.Require().Len(first.Effects, 2)
					saveParty(in, first.Resolved.DirtyCharacters)
					before := s.partySheet(in, heroID)
					s.Require().Equal(8, before.HitPoints)
					again, err := GiveStatus(s.ctx, singleStatusRequest(in, compiled, id, heroID, form.list))
					s.Require().NoError(err)
					s.True(again.AlreadyHeld)
					s.Empty(again.Effects)
					s.Empty(again.Resolved.Ended)
					s.Empty(again.Resolved.ConcentrationBreaks)
					if mode == status.AgainIgnored {
						s.False(again.StartedOver)
						s.Empty(again.WhenGiven)
						s.Empty(again.Resolved.DirtyCharacters)
						return
					}
					s.True(again.StartedOver)
					s.Require().Len(again.WhenGiven, 4)
					s.Equal(status.WhenGivenHeal, again.WhenGiven[0].Kind)
					after := s.fixtures().sheet(again.Resolved, heroID)
					s.Equal(10, after.HitPoints)
					s.Equal(before.Conditions, after.Conditions)
				})
			}
		})
	}
}

func (s *GiveStatusTestSuite) singleRepeatForms(run func(list bool, mode status.Again)) {
	for _, form := range []struct {
		name string
		list bool
	}{{"Member", false}, {"Members", true}} {
		s.Run(form.name, func() {
			for _, mode := range []status.Again{status.AgainIgnored, status.AgainStartsOver} {
				s.Run(string(mode), func() { run(form.list, mode) })
			}
		})
	}
}

func partyHealingActions(before, after int) []WhenGivenDone {
	return []WhenGivenDone{
		{Kind: status.WhenGivenHeal, Amount: 2, Applied: after - before, HitPointsBefore: before, HitPointsAfter: after},
		{Kind: status.WhenGivenFadeOut, ForCaller: true},
		{Kind: status.WhenGivenWords, Text: "Take heart.", ForCaller: true},
		{Kind: status.WhenGivenFadeIn, ForCaller: true},
	}
}

func (s *GiveStatusTestSuite) singleStatusAnswer(out *GiveStatusOutput, want GiveStatusReceiverOutcome) {
	s.Require().NotNil(out.Resolved)
	s.Equal([]GiveStatusReceiverOutcome{want}, withoutReceiverAddresses(out.Receivers))
	s.Equal(want.AlreadyHeld, out.AlreadyHeld, "the legacy flag still means receipt")
	s.Equal(want.StartedOver, out.StartedOver)
	s.Equal(want.WhenGiven, out.WhenGiven)
}

func (s *GiveStatusTestSuite) singleRepeatWritesNothing(out *GiveStatusOutput) {
	s.Empty(out.Effects)
	s.Empty(out.Resolved.Ended)
	s.Empty(out.Resolved.ConcentrationBreaks)
	s.Empty(out.Resolved.DirtyCharacters)
	s.Empty(out.Resolved.DirtyMonsters)
}

// A: naming just one old receiver does not silently retain the omitted one.
func (s *GiveStatusTestSuite) TestKeptSingleRepeatCanDropTheOtherReceiver() {
	s.singleRepeatForms(func(list bool, mode status.Again) {
		in := s.keptParty()
		s.partySheet(in, heroID).HitPoints = 6
		compiled := s.partyHeals(mode)
		const id = "standing-pair"
		first := s.giveToParty(in, compiled, id, heroID, companionID)
		s.Require().Len(first.Effects, 3)
		s.Require().Equal(8, s.partySheet(in, heroID).HitPoints)
		s.Require().Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))

		out, err := GiveStatus(s.ctx, singleStatusRequest(in, compiled, id, heroID, list))
		s.Require().NoError(err)
		want := GiveStatusReceiverOutcome{Member: heroID, AlreadyHeld: true}
		if mode == status.AgainIgnored {
			s.singleStatusAnswer(out, want)
			s.singleRepeatWritesNothing(out)
			return
		}
		want.StartedOver, want.WhenGiven = true, partyHealingActions(8, 10)
		s.singleStatusAnswer(out, want)
		s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", companionID)
		s.Empty(out.Effects)
		s.Equal(10, s.fixtures().sheet(out.Resolved, heroID).HitPoints)
		s.Empty(s.heldGivings(s.fixtures().sheet(out.Resolved, companionID)))
	})
}

// B: the sole newcomer can be refused by the standing giving or receive its
// restart. A fresh effect on the wolf cannot masquerade as an ignored repeat.
func (s *GiveStatusTestSuite) TestKeptSingleRepeatCanNameOnlyANewcomer() {
	s.singleRepeatForms(func(list bool, mode status.Again) {
		in := s.keptParty()
		in.Participants[3].Monster.HitPoints = 5
		compiled := s.partyHeals(mode)
		const id = "standing-pair"
		first := s.giveToParty(in, compiled, id, heroID, companionID)
		s.Require().Len(first.Effects, 3)
		s.Require().Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
		s.Require().Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))

		out, err := GiveStatus(s.ctx, singleStatusRequest(in, compiled, id, wolfID, list))
		s.Require().NoError(err)
		if mode == status.AgainIgnored {
			s.singleStatusAnswer(out, GiveStatusReceiverOutcome{Member: wolfID, NotGivenGivingStands: true})
			s.singleRepeatWritesNothing(out)
			return
		}
		s.singleStatusAnswer(out, GiveStatusReceiverOutcome{Member: wolfID, WhenGiven: partyHealingActions(5, 7)})
		s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", heroID, companionID)
		s.Require().Len(out.Effects, 1)
		s.Equal(wolfID, out.Effects[0].RecipientID)
		wolf := s.monsterSheet(out.Resolved, wolfID)
		s.Equal(7, wolf.HitPoints)
		s.Require().Len(wolf.Conditions, 1)
		var record conditions.LinkedConditionData
		s.Require().NoError(json.Unmarshal(wolf.Conditions[0], &record))
		s.Equal(id, record.ApplicationID)
		s.Equal(conditions.LinkedRecipient, record.Role)
	})
}

// C: the giver's coordinator is not receipt. The last case also distinguishes
// a self-recipient among other receivers from an ordinary unchanged self-give.
func (s *GiveStatusTestSuite) TestKeptSingleRepeatCanNameOnlyTheKeeper() {
	for _, selfHeld := range []bool{false, true} {
		name := "keeper has no benefit"
		if selfHeld {
			name = "keeper and hero both held it"
		}
		s.Run(name, func() {
			s.singleRepeatForms(func(list bool, mode status.Again) {
				in := s.keptParty()
				s.partySheet(in, bardID).HitPoints = 3
				compiled := s.partyHeals(mode)
				id := compiled.DefinitionID + ":" + heroID
				before := 3
				if selfHeld {
					first := s.giveToParty(in, compiled, id, bardID, heroID)
					s.Require().Len(first.Effects, 3)
					before = 5
				} else {
					first := s.giveToPartyMember(in, compiled, heroID)
					s.Require().NotNil(first)
					s.Require().Equal([]keptGiving{{id, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
				}
				s.Require().Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
				s.Require().Equal(before, s.partySheet(in, bardID).HitPoints)

				out, err := GiveStatus(s.ctx, singleStatusRequest(in, compiled, id, bardID, list))
				s.Require().NoError(err)
				want := GiveStatusReceiverOutcome{Member: bardID, AlreadyHeld: selfHeld}
				if mode == status.AgainIgnored {
					want.NotGivenGivingStands = !selfHeld
					s.singleStatusAnswer(out, want)
					s.singleRepeatWritesNothing(out)
					return
				}
				want.StartedOver, want.WhenGiven = selfHeld, partyHealingActions(before, before+2)
				s.singleStatusAnswer(out, want)
				s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", heroID)
				s.Empty(s.heldGivings(s.fixtures().sheet(out.Resolved, heroID)))
				keeper := s.fixtures().sheet(out.Resolved, bardID)
				s.Equal(before+2, keeper.HitPoints)
				s.ElementsMatch([]keptGiving{{id, conditions.LinkedCoordinator}, {id, conditions.LinkedRecipient}}, s.heldGivings(keeper))
				if selfHeld {
					s.Empty(out.Effects)
				} else {
					s.Require().Len(out.Effects, 1)
					s.Equal(bardID, out.Effects[0].RecipientID)
				}
			})
		})
	}
}
