// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// SheetACTestSuite pins a monster's armor class from its stat block alone.
type SheetACTestSuite struct {
	suite.Suite
	ctx context.Context
}

func TestSheetACTestSuite(t *testing.T) { suite.Run(t, new(SheetACTestSuite)) }

func (s *SheetACTestSuite) SetupTest() { s.ctx = context.Background() }

func (s *SheetACTestSuite) data() *Data {
	return &Data{
		ID: "skel-ac", Name: "Skeleton", Ref: refs.Monsters.Skeleton(),
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 14, abilities.CON: 15,
			abilities.INT: 6, abilities.WIS: 8, abilities.CHA: 5,
		},
		HitPoints: 13, MaxHitPoints: 13, ArmorClass: 13, ProficiencyBonus: 2,
		Speed: SpeedData{Walk: 30},
	}
}

func (s *SheetACTestSuite) TestTheWrittenArmorClassIsOneBaseComponent() {
	m, err := Load(s.ctx, s.data())
	s.Require().NoError(err)

	sheet := m.SheetAC()

	s.Equal(13, sheet.Total)
	s.Equal([]combat.ACComponent{{Type: combat.ACSourceBase, Value: 13}}, sheet.Components)
	sheet.AddComponent(combat.ACComponent{Type: combat.ACSourceCondition, Value: 2})
	s.Equal(13, m.SheetAC().Total, "each call is a new breakdown")
}

func (s *SheetACTestSuite) TestWithNothingOnTheChainTheFoldIsTheSheet() {
	m, err := LoadFromData(s.ctx, s.data(), events.NewEventBus())
	s.Require().NoError(err)

	effective, err := m.EffectiveAC(s.ctx)
	s.Require().NoError(err)
	s.Equal(m.SheetAC(), effective)
}
