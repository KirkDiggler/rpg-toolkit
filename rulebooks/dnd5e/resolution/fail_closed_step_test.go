// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FailClosedStepTestSuite carries steps no rulebook status compiles to
// through the animated armor's courier: a step the courier cannot carry
// out as written is refused, and nothing it would have touched changes.
type FailClosedStepTestSuite struct {
	suite.Suite

	ctx context.Context
	// courier is the armor's, loaded fresh for each test.
	courier *courier
}

// TestFailClosedStepSuite runs [FailClosedStepTestSuite].
func TestFailClosedStepSuite(t *testing.T) {
	suite.Run(t, new(FailClosedStepTestSuite))
}

// SetupTest loads the catalog armor and its statuses into a courier.
func (s *FailClosedStepTestSuite) SetupTest() {
	s.ctx = context.Background()
	m, err := monster.Load(s.ctx, monsters.NewAnimatedArmor(armorID).ToData())
	s.Require().NoError(err)
	cast := &Participants{monsters: map[string]*monster.Monster{armorID: m}, order: []string{armorID}}
	s.Require().NoError(loadCourier(cast, rulebookGame()))
	s.Require().NotNil(cast.courier)
	s.courier = cast.courier
}

// held is the name of each status the armor holds, in order.
func (s *FailClosedStepTestSuite) held() []string {
	var names []string
	for _, st := range s.courier.heldBy(armorID) {
		names = append(names, st.Name)
	}
	return names
}

// TestAnEndNamingNeitherStatusNorLinkIsRefusedAndEndsNothing: an End with
// neither a Status nor a Link would match every status its holder holds.
// It is refused [ErrBadStep], and the armor holds what it held. Catches: an
// end with no guard, which ends everything on the holder.
func (s *FailClosedStepTestSuite) TestAnEndNamingNeitherStatusNorLinkIsRefusedAndEndsNothing() {
	before := s.held()
	s.Require().NotEmpty(before, "precondition: the armor holds statuses")

	_, err := s.courier.end(s.ctx, sourced{Holder: armorID, Status: "immunity"},
		status.End{To: "holder"}, courierEvent{Holder: armorID})

	s.Require().ErrorIs(err, ErrBadStep)
	s.Equal(before, s.held(), "nothing ended")
	s.Empty(s.courier.gone, "no ending is recorded")
}

// TestAnAttackAskedAtADoorWithoutTheHookIsRefused: a MakeAttack step at a
// door that installed no attack hook is refused [ErrStepNotHere], not
// passed over. Catches: a door that carries an attack it cannot make as if
// it had been made.
func (s *FailClosedStepTestSuite) TestAnAttackAskedAtADoorWithoutTheHookIsRefused() {
	s.Require().Nil(s.courier.makeAttack, "precondition: no door hook is installed")

	_, err := s.courier.step(s.ctx, sourced{Holder: armorID, Status: "immunity", Do: status.MakeAttack{To: "holder"}},
		courierEvent{Holder: armorID})

	s.Require().ErrorIs(err, ErrStepNotHere)
}
