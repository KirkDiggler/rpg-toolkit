// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// PoolSuite is the bench's pool_test.go: a when that reads the status's own
// pool, as it was when the event arrived. The bench's typo case is in
// DecodeSuite.TestOwnPoolIsAFact.
type PoolSuite struct {
	suite.Suite
	game *status.Game
}

func TestPoolSuite(t *testing.T) { suite.Run(t, new(PoolSuite)) }

func (s *PoolSuite) SetupTest() {
	s.game = siteGame(s.T(), benchPooled)
}

// The battle-master is offered a trip only while it has a die. Paying is
// the courier's; the suite pays by hand.
func (s *PoolSuite) TestOfferedOnlyWithADie() {
	fighter := status.Held{given(s.T(), s.game, "battle-master", nil)}
	hit := event(status.Damage, facts{status.FacetWeapon: status.Yes})
	trip := status.Offer{To: "holder", For: "trip attack", Costs: effects.Cost{"battle-master": {"dice": 1}},
		Label: "Trip Attack", Says: "Use Trip Attack?"}

	dos, fighter := fighter.Fire(hit)
	s.Equal([]status.Offer{trip}, status.Of[status.Offer](dos), "with a die")
	_, fighter, _, err := fighter.Pay(trip.Costs)
	s.Require().NoError(err)
	dos, fighter = fighter.Fire(event(status.Choice, facts{status.FacetFor: "trip attack", status.FacetChoice: status.Yes}))
	s.Equal([]string{"1d8"}, bonusDice(dos))

	s.Equal([]status.Answer{{Status: "battle-master", State: effects.DoesNotApply, Why: "dice is 0, not some", Facet: "dice", Got: "0", Alternative: -1, Do: []status.Do{trip}}},
		fighter.Ask(hit), "with none: says why")
	dos, _ = fighter.Fire(hit)
	s.Empty(dos, "with none")
}

// The squire's buckler adds 2 until it attacks, and comes back next turn.
func (s *PoolSuite) TestCowardsBuckler() {
	squire := status.Held{given(s.T(), s.game, "cowards-buckler", nil)}
	ac := func() int { return bonusAmount(asked(squire, event(status.ArmorClass, nil))) }
	s.Equal(2, ac(), "the squire's armor class")
	_, squire = squire.Fire(event(status.Attack, nil))
	s.Equal(0, ac(), "after attacking")
	s.Equal([]string{"cowards-buckler"}, heldNames(squire), "still holds")
	_, squire = squire.Fire(event(status.TurnStart, nil))
	s.Equal(2, ac(), "next turn")
}

// The attack that spends the last luck is normal: a when sees the pool as
// the event arrived.
func (s *PoolSuite) TestDesperate() {
	gambler := status.Held{given(s.T(), s.game, "desperate", nil)}
	for i, want := range []effects.Value{status.ModeNormal, status.ModeNormal, status.ModeAdvantage} {
		var dos []status.Do
		dos, gambler = gambler.Fire(event(status.Attack, nil))
		s.Equal(want, rollMode(dos), "the gambler's attack %d", i+1)
	}
}
