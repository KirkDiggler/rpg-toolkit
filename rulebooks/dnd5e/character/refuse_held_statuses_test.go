// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CharacterRefuseHeldStatusesSuite: a barbarian holding the raging STATUS and
// no condition is refused her Rage, on her row and her description, as one
// holding the raging condition is.
type CharacterRefuseHeldStatusesSuite struct {
	suite.Suite
	ctx context.Context
}

func TestCharacterRefuseHeldStatusesSuite(t *testing.T) {
	suite.Run(t, new(CharacterRefuseHeldStatusesSuite))
}

func (s *CharacterRefuseHeldStatusesSuite) SetupTest() { s.ctx = context.Background() }

func (s *CharacterRefuseHeldStatusesSuite) barbarian(raging bool) *Character {
	data := fullSheet(&s.Suite)
	data.Conditions = nil
	data.ActionEconomy.BonusActionsRemaining = 2 // so only the status can refuse
	if raging {
		given, err := status.RulebookGame().Give(&status.GiveInput{ID: "raging", With: map[string]any{"damage_bonus": 2}})
		s.Require().NoError(err)
		held, err := status.ToData(given.Status)
		s.Require().NoError(err)
		data.Statuses = append(data.Statuses, held)
	}
	char, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	s.Require().Empty(char.GetConditions())
	return char
}

func (s *CharacterRefuseHeldStatusesSuite) TestRagingByStatusRefusesHerRage() {
	char := s.barbarian(true)

	row := rageRowOf(char, true)
	s.False(row.CanUse)
	s.Contains(row.Reason, "already raging")

	definition, ok, err := char.AbilityDefinition(*refs.Features.Rage())
	s.Require().Error(err)
	s.False(ok)
	s.Nil(definition)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
	s.Contains(err.Error(), "already raging")
}

func (s *CharacterRefuseHeldStatusesSuite) TestNotRagingIsOfferedHerRage() {
	char := s.barbarian(false)
	s.True(rageRowOf(char, true).CanUse, rageRowOf(char, true).Reason)
}
