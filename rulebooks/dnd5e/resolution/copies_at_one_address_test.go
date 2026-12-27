// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CopiesAtOneAddressTestSuite holds two of the animated armor's
// sanctuaries at one address (one name, one link), given with different
// DCs. The courier fires a status's answer back at the first held copy
// that matches its name and link ([courier.fireBack]), so the second
// copy's ask is heard by the first. Sanctuary is the one rulebook status
// that both stacks ([generic.Stack]) and asks, and this suite pins that
// whichever copy hears, it answers alike: the first match is unobservable
// at this head. A rulebook status whose answer read its own copy would
// break that, and the address would need what it was given with
// ([status.GivenKey]) to tell the copies apart.
type CopiesAtOneAddressTestSuite struct {
	suite.Suite

	ctx     context.Context
	courier *courier
}

// TestCopiesAtOneAddressSuite runs [CopiesAtOneAddressTestSuite].
func TestCopiesAtOneAddressSuite(t *testing.T) {
	suite.Run(t, new(CopiesAtOneAddressTestSuite))
}

// SetupTest gives the armor two sanctuaries at one address (no link), from
// two givers so neither recasts the other, with DCs 10 and 18.
func (s *CopiesAtOneAddressTestSuite) SetupTest() {
	s.ctx = context.Background()
	m, err := monster.Load(s.ctx, monsters.NewAnimatedArmor(armorID).ToData())
	s.Require().NoError(err)
	cast := &Participants{monsters: map[string]*monster.Monster{armorID: m}, order: []string{armorID}}
	s.Require().NoError(loadCourier(cast, rulebookGame()))
	s.courier = cast.courier
	for giver, dc := range map[string]int{"cleric-a": 10, "cleric-b": 18} {
		_, err := s.courier.giveOne(s.ctx, sourced{Holder: armorID, Status: "a cast"},
			status.Apply{Status: "sanctuary", To: armorID, With: map[string]any{status.NumberCasterSaveDC: dc, status.GiverHole: giver}},
			courierEvent{Holder: armorID})
		s.Require().NoError(err)
	}
}

// sanctuaries is the index, in the armor's held statuses, of each
// sanctuary copy.
func (s *CopiesAtOneAddressTestSuite) sanctuaries() []int {
	var at []int
	for i, st := range s.courier.heldBy(armorID) {
		if st.Name == "sanctuary" {
			at = append(at, i)
		}
	}
	return at
}

// TestEitherCopyAnswersAFailedSaveAlike: a failed sanctuary save fired at
// the first copy and at the second brings back the same answer. Catches:
// a sanctuary whose answer reads its own copy, which a first-match fire
// back would give to the wrong one.
func (s *CopiesAtOneAddressTestSuite) TestEitherCopyAnswersAFailedSaveAlike() {
	at := s.sanctuaries()
	s.Require().Len(at, 2, "precondition: two copies")
	s.Require().Equal(s.courier.heldBy(armorID)[at[0]].Link, s.courier.heldBy(armorID)[at[1]].Link, "precondition: one address")

	failed := generic.Event{Subject: status.SaveResult, Facts: generic.Facts{status.FacetFor: "sanctuary", status.FacetSave: status.Failed}}
	var answers [][]string
	for _, i := range at {
		h, err := s.courier.fireAt(s.ctx, courierEvent{Holder: armorID, Event: failed}, i)
		s.Require().NoError(err)
		var said []string
		for _, a := range h.Answers {
			said = append(said, status.SayDo(a.Do))
		}
		s.Require().NotEmpty(said, "the copy answers the failed save")
		answers = append(answers, said)
	}
	s.Equal(answers[0], answers[1], "either copy answers alike")
}
