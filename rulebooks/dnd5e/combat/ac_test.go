// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/stretchr/testify/suite"
)

type ACTestSuite struct {
	suite.Suite
}

// TestACBreakdownAddComponent tests that AddComponent correctly adds components and updates total
func (s *ACTestSuite) TestACBreakdownAddComponent() {
	breakdown := &ACBreakdown{
		Total:      0,
		Components: []ACComponent{},
	}

	// Add base AC
	breakdown.AddComponent(ACComponent{
		Type:   ACSourceBase,
		Source: nil,
		Value:  10,
	})
	s.Assert().Equal(10, breakdown.Total, "Total should be 10 after adding base")
	s.Assert().Len(breakdown.Components, 1, "Should have 1 component")

	// Add armor
	chainMailRef := &core.Ref{
		Module: "dnd5e",
		Type:   "armor",
		ID:     "chain_mail",
	}
	breakdown.AddComponent(ACComponent{
		Type:   ACSourceArmor,
		Source: chainMailRef,
		Value:  6,
	})
	s.Assert().Equal(16, breakdown.Total, "Total should be 16 after adding armor")
	s.Assert().Len(breakdown.Components, 2, "Should have 2 components")

	// Add shield
	shieldRef := &core.Ref{
		Module: "dnd5e",
		Type:   "armor",
		ID:     "shield",
	}
	breakdown.AddComponent(ACComponent{
		Type:   ACSourceShield,
		Source: shieldRef,
		Value:  2,
	})
	s.Assert().Equal(18, breakdown.Total, "Total should be 18 after adding shield")
	s.Assert().Len(breakdown.Components, 3, "Should have 3 components")
}

// TestACBreakdownNegativeModifiers tests that negative values work for debuffs
func (s *ACTestSuite) TestACBreakdownNegativeModifiers() {
	breakdown := &ACBreakdown{
		Total:      0,
		Components: []ACComponent{},
	}

	// Start with a base AC
	breakdown.AddComponent(ACComponent{
		Type:   ACSourceBase,
		Source: nil,
		Value:  15,
	})
	s.Assert().Equal(15, breakdown.Total, "Total should be 15")

	// Apply a debuff (negative modifier)
	debuffRef := &core.Ref{
		Module: "dnd5e",
		Type:   "condition",
		ID:     "frightened",
	}
	breakdown.AddComponent(ACComponent{
		Type:   ACSourceCondition,
		Source: debuffRef,
		Value:  -2,
	})
	s.Assert().Equal(13, breakdown.Total, "Total should be 13 after debuff")
	s.Assert().Len(breakdown.Components, 2, "Should have 2 components")

	// Verify the debuff component
	debuffComponent := breakdown.Components[1]
	s.Assert().Equal(ACSourceCondition, debuffComponent.Type)
	s.Assert().Equal(-2, debuffComponent.Value)
}

// TestACSourceTypes tests that all AC source types are defined
func (s *ACTestSuite) TestACSourceTypes() {
	// Verify all source types exist
	s.Assert().Equal(ACSourceType("base"), ACSourceBase)
	s.Assert().Equal(ACSourceType("armor"), ACSourceArmor)
	s.Assert().Equal(ACSourceType("shield"), ACSourceShield)
	s.Assert().Equal(ACSourceType("ability"), ACSourceAbility)
	s.Assert().Equal(ACSourceType("feature"), ACSourceFeature)
	s.Assert().Equal(ACSourceType("spell"), ACSourceSpell)
	s.Assert().Equal(ACSourceType("item"), ACSourceItem)
	s.Assert().Equal(ACSourceType("condition"), ACSourceCondition)
}

func TestACTestSuite(t *testing.T) {
	suite.Run(t, new(ACTestSuite))
}
