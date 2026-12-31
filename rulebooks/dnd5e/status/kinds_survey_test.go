// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SurveySuite is the bench's survey_test.go: more features from levels 1
// to 3 and some made-up items, each loaded and run.
type SurveySuite struct{ suite.Suite }

func TestSurveySuite(t *testing.T) { suite.Run(t, new(SurveySuite)) }

// plus is what the bonuses held adds on e, asked.
func (s *SurveySuite) plus(held status.Held, e effects.Event) (int, []string) {
	return bonusAmount(asked(held, e)), bonusDice(asked(held, e))
}

// A number on armor class is a new event name and nothing else.
func (s *SurveySuite) TestArmorClass() {
	fighter := holdingFrom(s.T(), benchSurvey, "defense", "shield-of-faith")
	amount, _ := s.plus(fighter, event(status.ArmorClass, facts{status.FacetArmored: status.Yes}))
	s.Equal(3, amount, "in armor")
	amount, _ = s.plus(fighter, event(status.ArmorClass, facts{status.FacetArmored: status.No}))
	s.Equal(2, amount, "out of armor")
}

// A fact about the target is one more fact, if somebody supplies it.
func (s *SurveySuite) TestFactsAboutTheTarget() {
	ranger := holdingFrom(s.T(), benchSurvey, "hunters-mark", "colossus-slayer")
	_, dice := s.plus(ranger, event(status.Damage, facts{status.FacetWeapon: status.Yes,
		status.TargetHolds("hunted"): status.Yes, status.FacetTargetHurt: status.Yes}))
	s.Equal([]string{"1d6", "1d8"}, dice, "marked and hurt")
	amount, dice := s.plus(ranger, event(status.Damage, facts{status.FacetWeapon: status.Yes,
		status.TargetHolds("hunted"): status.No, status.FacetTargetHurt: status.No}))
	s.Equal(0, amount, "neither")
	s.Equal([]string{}, dice, "neither")
}

// A wolf's pack-tactics is sneak-attack's fact seen from the other side.
func (s *SurveySuite) TestPackTactics() {
	wolf := holdingFrom(s.T(), benchSurvey, "pack-tactics")
	s.Equal(status.ModeAdvantage, rollMode(asked(wolf, event(status.Attack, facts{status.FacetAllyBesideTarget: status.Yes}))))
	s.Equal(status.ModeNormal, rollMode(asked(wolf, event(status.Attack, facts{status.FacetAllyBesideTarget: status.No}))))
}

// An item that charges when its holder is hit by lightning.
func (s *SurveySuite) TestStormcallersRing() {
	ring := holdingFrom(s.T(), benchSurvey, "stormcallers-ring")
	_, dice := s.plus(ring, event(status.Damage, nil))
	s.Equal([]string{}, dice, "before")

	lightning := facts{status.FacetType: status.Lightning}
	s.Equal([]status.Resistance{{}}, status.Of[status.Resistance](asked(ring, event(status.Damaged, lightning))), "struck by lightning: resists")
	_, ring = ring.Fire(event(status.Hurt, lightning))
	dos, ring := ring.Fire(event(status.Damage, nil))
	s.Equal([]string{"1d8"}, bonusDice(dos), "next damage")
	_, dice = s.plus(ring, event(status.Damage, nil))
	s.Equal([]string{}, dice, "the one after")
}

// Used once, then gone.
func (s *SurveySuite) TestGuidingBoltsMark() {
	marked := holdingFrom(s.T(), benchSurvey, "guiding-bolts-mark")
	dos, marked := marked.Fire(event(status.Attacked, nil))
	s.Equal(status.ModeAdvantage, rollMode(dos), "first attack")
	s.Empty(marked, "no longer held")
}

// Dodging ends at the holder's turn start.
func (s *SurveySuite) TestDodging() {
	dodger := holdingFrom(s.T(), benchSurvey, "dodging")
	s.Equal(status.ModeDisadvantage, rollMode(asked(dodger, event(status.Attacked, facts{status.FacetSeen: status.Yes}))))
	_, dodger = dodger.Fire(event(status.TurnStart, nil))
	s.Empty(dodger, "after turn start")
}

// +2 armor class until the holder attacks; it does not come back by itself.
func (s *SurveySuite) TestCowardsBuckler() {
	buckler := holdingFrom(s.T(), benchSurvey, "cowards-buckler")
	ac := func() int { amount, _ := s.plus(buckler, event(status.ArmorClass, nil)); return amount }
	s.Equal(2, ac(), "asked")
	s.Equal(2, ac(), "asked again")
	_, buckler = buckler.Fire(event(status.Attack, nil))
	s.Equal(0, ac(), "after attacking")
	s.Empty(buckler, "after attacking")
	_, buckler = buckler.Fire(event(status.TurnStart, nil))
	s.Equal(0, ac(), "next turn")
	s.Empty(buckler, "next turn")
}
