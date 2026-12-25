// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	nextTurnEnding = `{"ends_on":"next turn"}`
	waitingWords   = `{"name":"Shaken","maintenance":[` + nextTurnEnding + `],"again":"refused"}`
)

func (s *GiveStatusTestSuite) TestGivingReportsTheHoldersNextTurnWait() {
	in := s.keptParty()
	out := s.giveToPartyMember(in, s.compiledAs("shaken", waitingWords), heroID)
	s.Equal([]NextTurnAwaited{{Member: heroID, ApplicationID: "shaken:" + heroID, CountName: "ends-0"}}, out.NextTurnsAwaited)
	s.Empty(out.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestGivingReportsOneNextTurnWaitForTheKeeperOfTwoReceivers() {
	in := s.keptParty()
	kept := `{"name":"Kept Shaken","kept_by":"giver","changes":[{"disadvantage":"saves"}],` +
		`"maintenance":[` + nextTurnEnding + `],"again":"refused"}`
	out := s.giveToParty(in, s.compiledAs("shaken", kept), "kept-shaken", heroID, companionID)
	s.Require().Len(out.Receivers, 2)
	s.Equal([]NextTurnAwaited{{Member: bardID, ApplicationID: "kept-shaken", CountName: "ends-0"}}, out.Resolved.NextTurnsAwaited,
		"only the keeper's coordinator carries the next-turn part")
	s.Empty(out.Resolved.StatusRoundCountChanges)
}

func (s *GiveStatusTestSuite) TestBoundaryReportsNextTurnWaitOnlyWhenTheHoldersFightEnds() {
	in := s.keptParty()
	s.giveToPartyMember(in, s.compiledAs("shaken", waitingWords), heroID)
	for _, tc := range []struct {
		name, subject string
		want          []NextTurnAwaited
	}{
		{"holder", heroID, []NextTurnAwaited{{Member: heroID, ApplicationID: "shaken:" + heroID, CountName: "ends-0"}}},
		{"another member", bardID, nil},
	} {
		s.Run(tc.name, func() {
			interaction := *in
			out := s.boundary(&interaction, &BoundaryInput{Crossed: []encounter.Boundary{
				{Kind: encounter.CombatEnded, Subject: encounter.MemberID(tc.subject), Round: 1},
			}})
			s.Equal(tc.want, out.NextTurnsAwaited)
			s.Empty(out.StatusRoundCountChanges)
			s.Empty(s.said(out).Ended, "the status is still waiting")
		})
	}
}

func (s *GiveStatusTestSuite) TestBoundaryKeepsNextTurnWaitsInPublicationOrderEvenIfOneEnds() {
	fixtures, hero, bard := s.heldByHeroAndBard("next turn", nil)
	out := s.boundary(s.bothInteraction(fixtures, hero, bard), &BoundaryInput{Crossed: []encounter.Boundary{
		{Kind: encounter.CombatEnded, Subject: heroID, Round: 1},
		{Kind: encounter.CombatEnded, Subject: bardID, Round: 1},
		{Kind: encounter.TurnStarted, Subject: heroID, Round: 2},
	}})
	s.Equal([]NextTurnAwaited{
		{Member: heroID, ApplicationID: "cursed:" + heroID, CountName: "ends-0"},
		{Member: bardID, ApplicationID: "cursed:" + bardID, CountName: "ends-0"},
	}, out.NextTurnsAwaited)
	s.told(s.said(out).Ended, heroID, "Cursed", "next_turn")
}

func (s *GiveStatusTestSuite) TestReloadingAWaitingStatusReportsNoNextTurnWait() {
	in := s.keptParty()
	s.giveToPartyMember(in, s.compiledAs("shaken", waitingWords), heroID)
	s.Require().Contains(s.namesOn(s.partySheet(in, heroID)), "Shaken")
	out := s.boundary(in, &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "already-gone"}}})
	s.Empty(out.NextTurnsAwaited)
	s.Empty(out.StatusRoundCountChanges)
	s.Empty(out.DirtyCharacters, "nothing touched the waiting status")
	s.Empty(s.said(out).Ended)
}

func (s *GiveStatusTestSuite) TestRoundCountAndNextTurnWaitStayOnSeparateLists() {
	for _, both := range []bool{false, true} {
		name := "round count only"
		maintenance := `{"ends_on":"rest"},` + afterCoffee
		cupWords := coffeeWords
		if both {
			name = "both in one output"
			maintenance = nextTurnEnding + `,` + afterCoffee
			cupWords = strings.Replace(coffeeWords, `{"ends_on":"rest"}`, nextTurnEnding, 1)
		}
		s.Run(name, func() {
			in := s.keptParty()
			drunk := s.compiledAs("drunk", `{"name":"Drunk","changes":[{"disadvantage":"saves"}],`+
				`"maintenance":[`+maintenance+`],"again":"refused"}`)
			first := s.giveToPartyMember(in, drunk, heroID)
			s.Empty(first.StatusRoundCountChanges)
			if both {
				s.Equal([]NextTurnAwaited{{Member: heroID, ApplicationID: roundDrunk, CountName: "ends-0"}}, first.NextTurnsAwaited)
			} else {
				s.Empty(first.NextTurnsAwaited, "Drunk has no next-turn ending")
			}

			out := s.cup(in, s.compiledAs("coffee", cupWords), heroID, firstCup).Resolved
			s.Equal([]StatusRoundCountChange{beganAfterCoffee(heroID)}, out.StatusRoundCountChanges)
			if both {
				s.Equal([]NextTurnAwaited{{Member: heroID, ApplicationID: firstCup, CountName: "ends-0"}}, out.NextTurnsAwaited,
					"Coffee is newly waiting, Drunk starts a round count but its old wait is not repeated")
			} else {
				s.Empty(out.NextTurnsAwaited, "neither status has a next-turn ending")
			}
		})
	}
}
