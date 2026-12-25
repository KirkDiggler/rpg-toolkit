// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// A barbarian's own Rage (rpg-project#1131, slice 7d): described by her loaded
// sheet and resolved at the one door, the way a fighter's own Action Surge is
// (fighter_action_surge_test.go). Her feature no longer runs its own code, so
// this is the only way left to rage.

// herRageDescription asks her loaded sheet for Rage's description with her own
// numbers.
func (s *ActivationTestSuite) herRageDescription(data *character.Data) *combatActions.Definition {
	sheet, err := character.Load(s.ctx, data)
	s.Require().NoError(err)

	definition, ok, err := sheet.AbilityDefinition(*refs.Features.Rage())
	s.Require().NoError(err)
	s.Require().True(ok, "the barbarian holds Rage, and it carries a description")

	return definition
}

// TEST 5. The feature path refuses Rage, as it refuses Second Wind
// (TestTheFeaturePathRefusesSecondWind): the feature's own sentence, nothing
// spent, no condition.
func (s *ActivationTestSuite) TestTheFeaturePathRefusesRage() {
	data := s.barbarian(2)
	bus := events.NewEventBus()
	seen := s.appliedOn(bus)
	machine, err := NewActivation(&ActivationInput{
		MemberID: heroID, Ability: refs.Features.Rage(), Roller: fixedRoller{face: 6},
	})
	s.Require().NoError(err)

	out, err := s.resolveOnBus(bus, machine, s.world(), []Participant{{Character: data}}, nil)

	s.Require().Error(err)
	s.Contains(err.Error(),
		"this ability is used from its description: build the action with Definition and pay its cost at the gate")
	s.Nil(out, "nothing comes back to save: nothing was spent")
	s.Equal(2, data.Resources[resources.RageCharges].Current, "the charges are untouched")
	s.Equal(1, data.ActionEconomy.BonusActionsRemaining, "the bonus action is untouched")
	s.Empty(data.Conditions)
	s.Empty(*seen, "no condition was published")
}
