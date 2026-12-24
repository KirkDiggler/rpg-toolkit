// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HeldTogetherSuite is the bench's example_test.go: several conditions held
// by one creature, asked one event at a time.
type HeldTogetherSuite struct{ suite.Suite }

func TestHeldTogetherSuite(t *testing.T) { suite.Run(t, new(HeldTogetherSuite)) }

// Paralyzed and blinded, held together.
func (s *HeldTogetherSuite) TestParalyzedAndBlinded() {
	held := holdingFrom(s.T(), benchConditions, "paralyzed", "blinded")

	s.Equal(status.ModeAdvantage, rollMode(asked(held, event(status.Attacked, nil))), "attacked")
	s.Equal(status.ModeDisadvantage, rollMode(asked(held, event(status.Attack, nil))), "attacks")
	s.NotEmpty(status.Of[status.AutoFail](asked(held, event(status.Save, facts{status.FacetAbility: status.Dex}))), "dex save auto-fails")
	s.Empty(status.Of[status.AutoFail](asked(held, event(status.Save, facts{status.FacetAbility: status.Wis}))), "wis save does not")
}

// Rage, bless, giant strength and ray of frost, held together.
func (s *HeldTogetherSuite) TestBarbarian() {
	held := holdingFrom(s.T(), benchConditions, "rage", "bless", "giant strength", "ray of frost")

	strSave := asked(held, event(status.Save, facts{status.FacetAbility: status.Str}))
	dexSave := asked(held, event(status.Save, facts{status.FacetAbility: status.Dex}))

	s.Equal([]string{"1d4"}, bonusDice(asked(held, event(status.Attack, facts{status.FacetAbility: status.Str}))), "attack adds")
	s.Equal(status.ModeAdvantage, rollMode(strSave), "str save")
	s.Equal([]string{"1d4"}, bonusDice(strSave), "str save adds")
	s.Equal(status.ModeNormal, rollMode(dexSave), "dex save")
	s.Equal([]string{"1d4"}, bonusDice(dexSave), "dex save adds")
	s.Equal(2, bonusAmount(asked(held, event(status.AbilityScore, facts{status.FacetAbility: status.Str}))), "str +")
	s.Equal(-10, bonusAmount(asked(held, event(status.Speed, nil))), "speed")
	s.NotEmpty(status.Of[status.Resistance](asked(held, event(status.Damaged, facts{status.FacetType: status.Slashing}))), "resists slashing")
	s.Empty(status.Of[status.Resistance](asked(held, event(status.Damaged, facts{status.FacetType: status.Fire}))), "does not resist fire")
}
