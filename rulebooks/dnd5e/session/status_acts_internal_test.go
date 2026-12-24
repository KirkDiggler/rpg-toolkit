// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/suite"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusActsSuite pins [landActs] per kind of act, on acts built by hand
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
	err := landActs(nil, whenGivenCarried{}, []resolution.StatusAct{{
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
			err := landActs(nil, whenGivenCarried{}, []resolution.StatusAct{{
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
			s.Require().NoError(landActs(nil, carried, []resolution.StatusAct{act}))

			other := act
			other.Holder = "bob"
			s.ErrorIs(landActs(nil, carried, []resolution.StatusAct{other}), ErrUnlandedAct, "another holder's")
			other = act
			other.Status = "stone-skin"
			s.ErrorIs(landActs(nil, carried, []resolution.StatusAct{other}), ErrUnlandedAct, "another status's")
		})
	}
}

// TestNoActsIsNothingToLand: the ordinary call asks for no act.
func (s *StatusActsSuite) TestNoActsIsNothingToLand() {
	s.NoError(landActs(nil, whenGivenCarried{}, nil))
}
