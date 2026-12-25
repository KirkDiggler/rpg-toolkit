// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// EffectiveACAttachmentSuite pins EffectiveAC's refusal of a sheet on no bus.
// Folding a chain on a nil bus PANICS, so the guard converts a crash in a read
// path into a typed error; an attached sheet still folds.
type EffectiveACAttachmentSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *EffectiveACAttachmentSuite) SetupTest() { s.ctx = context.Background() }

// monkData is a level-1 monk: DEX 16 (+3) and WIS 14 (+2), wearing nothing.
func (s *EffectiveACAttachmentSuite) monkData() *Data {
	return &Data{
		ID:               "char-monk",
		PlayerID:         "player-1",
		Name:             "Attachment Monk",
		Level:            1,
		ProficiencyBonus: 2,
		RaceID:           races.Human,
		ClassID:          classes.Monk,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 12,
			abilities.DEX: 16, // +3
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 14, // +2
			abilities.CHA: 8,
		},
		HitPoints:      9,
		MaxHitPoints:   9,
		EquipmentSlots: EquipmentSlots{},
	}
}

// A bus-free Load is the shape rpg-api and the session SDK both reach for when
// they only want to read static facts off a sheet. Asking THAT sheet for an
// effective AC used to panic on the nil bus; it is now refused by name.
func (s *EffectiveACAttachmentSuite) TestUnattachedSheetRefusesEffectiveAC() {
	loaded, err := Load(s.ctx, s.monkData())
	s.Require().NoError(err)

	breakdown, acErr := loaded.EffectiveAC(s.ctx)

	s.Require().Error(acErr, "an unattached sheet must refuse by name rather than panic on its nil bus")
	s.Assert().Nil(breakdown, "a refused read returns no breakdown to be mistaken for an answer")
}

// The refusal is the bus's: the same sheet, attached, folds on a bare context.
// Without this, an EffectiveAC that refused every call would pass above.
func (s *EffectiveACAttachmentSuite) TestASheetNeedingNoCastStillFoldsWithoutOne() {
	loaded, err := Load(s.ctx, s.monkData())
	s.Require().NoError(err)
	s.Require().NoError(Attach(s.ctx, loaded, events.NewEventBus()))

	breakdown, acErr := loaded.EffectiveAC(s.ctx)

	s.Require().NoError(acErr)
	s.Require().NotNil(breakdown)
	s.Assert().Equal(13, breakdown.Total, "10 base + 3 DEX, and nothing on the sheet that adds to it")
}

// EquipmentView carries a folded AC, so it inherits the refusal rather than
// reporting base armour in a display the player reads as authoritative.
func (s *EffectiveACAttachmentSuite) TestUnattachedSheetRefusesEquipmentView() {
	loaded, err := Load(s.ctx, s.monkData())
	s.Require().NoError(err)

	view, viewErr := loaded.EquipmentView(s.ctx)

	s.Require().Error(viewErr)
	s.Assert().Nil(view)
}

func TestEffectiveACAttachmentSuite(t *testing.T) {
	suite.Run(t, new(EffectiveACAttachmentSuite))
}
