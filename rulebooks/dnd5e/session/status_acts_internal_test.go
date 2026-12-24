// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/suite"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusActsSuite pins [checkActs] per kind of act, on acts built by hand
// (no content asks for a move, or for a when-given act outside a line's
// giving or a thing's use, today). A taken offer is pinned end to end by the
// cleric's statuses tests (cleric_reactions_statuses_test.go).
type StatusActsSuite struct {
	suite.Suite
}

func TestStatusActsSuite(t *testing.T) {
	suite.Run(t, new(StatusActsSuite))
}

// whenGivenKinds is every act a status does when given.
var whenGivenKinds = []status.WhenGivenKind{
	status.WhenGivenFadeOut, status.WhenGivenWords, status.WhenGivenFadeIn,
	status.WhenGivenRounds, status.WhenGivenRelocate, status.WhenGivenHeal,
}

// TestAMoveAStatusDirectsIsRefusedNamingIt: no verb carries out a move a
// status directs, so the call fails closed, naming the holder and status,
// never "the creature simply does not move".
func (s *StatusActsSuite) TestAMoveAStatusDirectsIsRefusedNamingIt() {
	_, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{{
		Holder: "goblin", Status: "frightened",
		Move: &resolution.MoveDirective{Policy: combatActions.MoveAway, AnchorID: "alice", Speed: true},
	}})
	s.Require().ErrorIs(err, ErrUnlandedAct)
	s.Contains(err.Error(), "goblin's frightened")
}

// TestAWhenGivenActOfAGivingNoVerbCarriesOutIsRefused: each act a status
// does when given, from a giving the verb does not carry out (a cast's, a
// status giving another), fails closed naming the act.
func (s *StatusActsSuite) TestAWhenGivenActOfAGivingNoVerbCarriesOutIsRefused() {
	for _, kind := range whenGivenKinds {
		s.Run(string(kind), func() {
			_, err := checkActs(whenGivenCarried{}, []resolution.StatusAct{{
				Holder: "alice", Status: "bulls-strength", Done: resolution.WhenGivenDone{Kind: kind, ForCaller: kind != status.WhenGivenHeal},
			}})
			s.Require().ErrorIs(err, ErrUnlandedAct)
			s.Contains(err.Error(), string(kind))
		})
	}
}

// TestAWhenGivenActOfTheGivingTheVerbCarriesOutIsLanded: the same acts of
// the giving the verb names (a thing's use carries out its status's acts
// after the beat) are landed by that route and pass; the same act of
// another holder, or of another status, in the same call does not.
func (s *StatusActsSuite) TestAWhenGivenActOfTheGivingTheVerbCarriesOutIsLanded() {
	carried := whenGivenCarried{Holders: []string{"alice", "carol"}, Status: "bulls-strength"}
	for _, kind := range whenGivenKinds {
		s.Run(string(kind), func() {
			act := resolution.StatusAct{Holder: "alice", Status: "bulls-strength", Done: resolution.WhenGivenDone{Kind: kind}}
			takes, err := checkActs(carried, []resolution.StatusAct{act})
			s.Require().NoError(err)
			s.Empty(takes)

			other := act
			other.Holder = "bob"
			_, err = checkActs(carried, []resolution.StatusAct{other})
			s.ErrorIs(err, ErrUnlandedAct, "another holder's")
			other = act
			other.Status = "stone-skin"
			_, err = checkActs(carried, []resolution.StatusAct{other})
			s.ErrorIs(err, ErrUnlandedAct, "another status's")
		})
	}
}

// TestNoActsIsNothingToLand: the ordinary call asks for no act.
func (s *StatusActsSuite) TestNoActsIsNothingToLand() {
	takes, err := checkActs(whenGivenCarried{}, nil)
	s.NoError(err)
	s.Empty(takes)
}

// TestTakenOffersAreReturnedInOrderForTheLandingToPlace: a taken offer is
// not told by [checkActs]; it is handed back, in order, past the acts the
// verb carries out, for [recordTakes] to tell where the landing places it.
func (s *StatusActsSuite) TestTakenOffersAreReturnedInOrderForTheLandingToPlace() {
	flare := &resolution.TakenOffer{By: "cleric", Ref: "dnd5e:statuses:warding_flare", Name: "Warding Flare"}
	wrath := &resolution.TakenOffer{By: "cleric", Ref: "dnd5e:statuses:wrath_of_the_storm", Name: "Wrath of the Storm"}
	carried := whenGivenCarried{Holders: []string{"alice"}, Status: "bulls-strength"}
	takes, err := checkActs(carried, []resolution.StatusAct{
		{Taken: flare},
		{Holder: "alice", Status: "bulls-strength", Done: resolution.WhenGivenDone{Kind: status.WhenGivenWords}},
		{Taken: wrath},
	})
	s.Require().NoError(err)
	s.Equal([]resolution.TakenOffer{*flare, *wrath}, takes)
}

// TestATakeWhoseSaveIsToldAfterTheRecordFollowsIt: a take whose own save
// is told after the record answered the record's beat (Wrath, the hit) and
// follows it; any other take (Flare) caused the record's beat and precedes it.
func (s *StatusActsSuite) TestATakeWhoseSaveIsToldAfterTheRecordFollowsIt() {
	flare := resolution.TakenOffer{By: "cleric", Ref: "dnd5e:statuses:warding_flare", Name: "Warding Flare"}
	wrath := resolution.TakenOffer{By: "cleric", Ref: "dnd5e:statuses:wrath_of_the_storm", Name: "Wrath of the Storm"}
	saved := []resolution.SaveToTell{{Source: encounter.SpellIdentity{Ref: wrath.Ref, Name: wrath.Name}}}

	first, after := placeTakes([]resolution.TakenOffer{flare, wrath}, saved)
	s.Equal([]resolution.TakenOffer{flare}, first)
	s.Equal([]resolution.TakenOffer{wrath}, after)

	first, after = placeTakes([]resolution.TakenOffer{flare, wrath}, nil)
	s.Equal([]resolution.TakenOffer{flare, wrath}, first, "no save told: every take precedes the record")
	s.Empty(after)
}
