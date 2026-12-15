// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const (
	poisonWords = `{"name":"Poisoned","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_when_given":"antidote"}],"again":"ignored"}`
	justADose   = `{"name":"Antidote","when_given":[{"heal":2}]}`
)

func antidoteWords(again status.Again) string {
	return `{"name":"Antidote","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],` +
		`"when_given":[{"heal":2}],"again":"` + string(again) + `"}`
}

func (s *GiveStatusTestSuite) giveAntidote(in *Input, compiled *status.CompileOutput, source core.Ref, member string) *GiveStatusOutput {
	out := s.giveRoundStatus(in, compiled, source, bardID, member, "one-antidote")
	saveParty(in, out.Resolved.DirtyCharacters)
	return out
}

func (s *GiveStatusTestSuite) TestEachAntidoteThatHoldsNothingCuresPoisoned() {
	in := s.keptParty()
	poison := s.compiledAs("poisoned", poisonWords)
	antidote := s.compiledAs("antidote", justADose)
	s.Require().True(antidote.HoldsNothing)
	for dose := 1; dose <= 2; dose++ {
		s.giveToPartyMember(in, poison, heroID)
		s.Require().Contains(s.namesOn(s.partySheet(in, heroID)), "Poisoned")
		out := s.giveAntidote(in, antidote, StatusSourceRef("antidote"), heroID)
		s.False(out.AlreadyHeld, "dose %d", dose)
		s.Empty(out.Effects, "dose %d applied no condition", dose)
		s.Len(out.WhenGiven, 1, "dose %d ran its heal", dose)
		s.Require().Len(out.Resolved.Ended, 1, "dose %d ended Poisoned", dose)
		s.told(out.Resolved.Ended, heroID, "Poisoned", "given_antidote")
		s.NotContains(s.namesOn(s.partySheet(in, heroID)), "Poisoned", "dose %d", dose)
	}
}

func (s *GiveStatusTestSuite) TestTheHeldAntidoteNameMatchesOnFirstGivingAndRestart() {
	for _, tc := range []struct {
		name    string
		again   status.Again
		source  core.Ref
		heardAs string
	}{
		{"site restart", status.AgainStartsOver, StatusSourceRef("antidote"), "antidote"},
		{"site ignored", status.AgainIgnored, StatusSourceRef("antidote"), "antidote"},
		{"non-site restart", status.AgainStartsOver, *refs.Conditions.Prone(), refs.Conditions.LinkedEffects().ID},
	} {
		s.Run(tc.name, func() {
			in := s.keptParty()
			poison := s.compiledAs("poisoned", `{"name":"Poisoned","changes":[{"disadvantage":"saves"}],`+
				`"maintenance":[{"ends_when_given":"`+tc.heardAs+`"}],"again":"ignored"}`)
			// Definition and application IDs differ from the name the part matches.
			antidote := s.compiledAs("dose-definition", antidoteWords(tc.again))
			s.giveToPartyMember(in, poison, heroID)
			first := s.giveAntidote(in, antidote, tc.source, heroID)
			s.told(first.Resolved.Ended, heroID, "Poisoned", "given_"+tc.heardAs)
			s.Require().Contains(s.namesOn(s.partySheet(in, heroID)), "Antidote")

			s.giveToPartyMember(in, poison, heroID)
			again := s.giveAntidote(in, antidote, tc.source, heroID)
			s.True(again.AlreadyHeld)
			s.Empty(again.Effects)
			if tc.again == status.AgainIgnored {
				s.False(again.StartedOver)
				s.Empty(again.Resolved.Ended)
				s.Contains(s.namesOn(s.partySheet(in, heroID)), "Poisoned")
				return
			}
			s.True(again.StartedOver)
			s.told(again.Resolved.Ended, heroID, "Poisoned", "given_"+tc.heardAs)
			s.NotContains(s.namesOn(s.partySheet(in, heroID)), "Poisoned")
		})
	}
}

func (s *GiveStatusTestSuite) TestGivingWithoutAnAttachmentCountsAfterTheHeal() {
	in := s.keptParty()
	vigor := s.compiledAs("vigor", `{"name":"Borrowed vigor","changes":[{"max_hit_points":2}],`+
		`"maintenance":[{"ends_when_given":"antidote"}],"again":"ignored"}`)
	s.giveToPartyMember(in, vigor, heroID)
	out := s.giveAntidote(in, s.compiledAs("antidote", justADose), StatusSourceRef("antidote"), heroID)
	s.Require().Len(out.WhenGiven, 1)
	s.Equal(16, out.WhenGiven[0].HitPointsAfter, "the heal still uses the extra maximum")
	s.told(out.Resolved.Ended, heroID, "Borrowed vigor", "given_antidote")
	s.Equal(14, s.partySheet(in, heroID).HitPoints, "then removing vigor clamps HP back to the normal maximum")
}

func (s *GiveStatusTestSuite) TestCoffeeThatHoldsNothingStartsTheNamedCount() {
	in := s.holdRoundDrunk(s.fixtures(), afterCoffee, 0, false)
	out := s.cup(in, s.compiledAs("coffee", `{"name":"Coffee","when_given":[{"heal":1}]}`), heroID, firstCup)
	s.Empty(out.Effects)
	s.Equal([]StatusRoundCountChange{beganAfterCoffee(heroID)}, out.Resolved.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestAnAntidoteOnSomeoneElseDoesNotCureTheHolder() {
	in := s.keptParty()
	s.giveToPartyMember(in, s.compiledAs("poisoned", poisonWords), heroID)
	out := s.giveAntidote(in, s.compiledAs("antidote", justADose), StatusSourceRef("antidote"), companionID)
	s.Empty(out.Resolved.Ended)
	s.Contains(s.namesOn(s.partySheet(in, heroID)), "Poisoned")
}

func keptCoffeeWords(again status.Again) string {
	return `{"name":"Coffee","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"ends_on":"rest"}],"again":"` + string(again) + `"}`
}

func (s *GiveStatusTestSuite) partyWaitingForCoffee() *Input {
	in := s.keptParty()
	drunk, err := status.Compile(&status.CompileInput{
		ID: "drunk", AllowUnreleased: true, Until: &status.Until{Rounds: 8},
		Status: json.RawMessage(`{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},` + halvedByCoffee + `],"again":"ignored"}`),
	})
	s.Require().NoError(err)
	for _, member := range []string{heroID, companionID, bardID} {
		out := s.giveToPartyMember(in, drunk, member)
		s.Empty(out.StatusRoundCountChanges)
	}
	return in
}

func partyScales(members ...string) []StatusRoundCountChange {
	counts := make([]StatusRoundCountChange, 0, len(members))
	for _, member := range members {
		count := halvedByCup(member)
		count.ApplicationID = "drunk:" + member
		counts = append(counts, count)
	}
	return counts
}

func (s *GiveStatusTestSuite) TestKeptCoffeeSameSetCountsOncePerReceiver() {
	in := s.partyWaitingForCoffee()
	coffee := s.compiledAs("coffee", keptCoffeeWords(status.AgainStartsOver))
	first := s.giveToParty(in, coffee, firstCup, heroID, companionID)
	s.Equal(partyScales(heroID, companionID), first.Resolved.StatusRoundCountChanges, "the keeper's record is not a cup")
	second := s.giveToParty(in, coffee, firstCup, companionID, heroID)
	s.Empty(second.Effects)
	s.Require().Len(second.Receivers, 2)
	s.True(second.Receivers[0].StartedOver && second.Receivers[1].StartedOver)
	s.Equal(partyScales(companionID, heroID), second.Resolved.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestKeptCoffeeChangedSetCountsOncePerRetainedAndAddedReceiver() {
	in := s.partyWaitingForCoffee()
	coffee := s.compiledAs("coffee", keptCoffeeWords(status.AgainStartsOver))
	s.giveToParty(in, coffee, firstCup, heroID, companionID)
	second := s.giveToParty(in, coffee, firstCup, heroID, bardID)
	s.Require().Len(second.Receivers, 2)
	s.True(second.Receivers[0].StartedOver)
	s.False(second.Receivers[1].AlreadyHeld)
	s.Equal(partyScales(heroID, bardID), second.Resolved.StatusRoundCountChanges, "retained and new benefits land once, even when the newcomer keeps the giving")
}

func (s *GiveStatusTestSuite) TestKeptCoffeeThatStandsDoesNotCountAsGiven() {
	in := s.partyWaitingForCoffee()
	coffee := s.compiledAs("coffee", keptCoffeeWords(status.AgainIgnored))
	s.giveToParty(in, coffee, firstCup, heroID, companionID)
	second := s.giveToParty(in, coffee, firstCup, heroID, bardID)
	s.Require().Len(second.Receivers, 2)
	s.True(second.Receivers[0].AlreadyHeld)
	s.True(second.Receivers[1].NotGivenGivingStands)
	s.Empty(second.Resolved.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestRefusedKeptRestartHandsBackNoGivings() {
	in := s.partyWaitingForCoffee()
	coffee := s.compiledAs("coffee", keptCoffeeWords(status.AgainStartsOver))
	s.giveToParty(in, coffee, firstCup, heroID, companionID)
	out, err := GiveStatus(s.ctx, partyGiveInput(in, coffee, firstCup, heroID, "absent"))
	s.ErrorIs(err, ErrBadParticipant)
	s.Nil(out)
}
