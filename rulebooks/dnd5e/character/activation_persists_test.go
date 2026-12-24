// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/stretchr/testify/suite"
)

// ActivationPersistsTestSuite is the test rpg-toolkit#1272 needed and did not
// have: it asks what an activation leaves ON THE SHEET, not what it does to a
// bus.
//
// Disengage shipped applying its condition directly to the interaction's bus.
// Every test it had passed — the condition really did suppress opportunity
// attacks, right up until the bus was torn down at the end of the call. Nothing
// asked whether the character was still disengaging afterwards, so nothing
// noticed that the answer was no.
type ActivationPersistsTestSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func TestActivationPersistsSuite(t *testing.T) {
	suite.Run(t, new(ActivationPersistsTestSuite))
}

func (s *ActivationPersistsTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func (s *ActivationPersistsTestSuite) sheet() *Data {
	return &Data{Levels: syntheticLevels(classes.Fighter, 3),
		ID: "persist-fighter", PlayerID: "p1", Name: "Persist",
		Level: 3, ProficiencyBonus: 2,
		RaceID: races.Human, ClassID: classes.Fighter,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints: 24, MaxHitPoints: 28,
	}
}

// activated loads a character ONTO THE BUS (which is what attaches its keeper),
// puts it on a turn, activates one ability, and hands back what the
// activation says it gives — the one signal the courier reads to hold the
// status — and the sheet as it would be written.
func (s *ActivationPersistsTestSuite) activated(ability *core.Ref) (*combatActions.EffectProfile, *Data) {
	char, err := LoadFromData(s.ctx, s.sheet(), s.bus)
	s.Require().NoError(err)

	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)

	// ONE ability per sheet. Both of these cost the action, so activating a
	// second on the same turn would come back "no actions remaining".
	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: ability})
	s.Require().NoError(err)
	s.Require().True(out.Success, "activation must succeed: %s", out.Error)

	return out.Gives, mustToData(s.T(), char)
}

// THE REGRESSION, as it reads now. rpg-toolkit#1272 was a Disengage whose
// condition never reached the sheet. The activation now gives its status as a
// value on its output, and holds no condition: the courier reads Gives and
// holds the status, so Gives is what must not come back empty.
func (s *ActivationPersistsTestSuite) TestDisengagingReachesTheSheet() {
	gives, sheet := s.activated(refs.CombatAbilities.Disengage())
	s.Require().NotNil(gives, "a landed Disengage says what it gives")
	s.Require().NotNil(gives.Status)
	s.Equal("disengaging", gives.Status.ID)
	s.Empty(sheet.Conditions, "no condition is held")
}

// The control: Dodge, three files apart, says what it gives the same way.
func (s *ActivationPersistsTestSuite) TestDodgingReachesTheSheet() {
	gives, sheet := s.activated(refs.CombatAbilities.Dodge())
	s.Require().NotNil(gives, "a landed Dodge says what it gives")
	s.Require().NotNil(gives.Status)
	s.Equal("dodging", gives.Status.ID)
	s.Empty(sheet.Conditions, "no condition is held")
}
