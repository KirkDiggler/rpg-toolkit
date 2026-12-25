// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// TestAnEffectThatOnlyPutsAConditionIsRefusedBeforeAnythingIsCharged: on
// the statuses path an effect that puts a condition on its user and gives
// no status beside it has nothing to give, so it is refused by its own
// ref before the door charges — the bonus action and the charge stay, and
// the user's record gains no status. Catches: a condition-only effect
// slipping through as a silent no-op that still spends its cost.
func (s *EffectGiveRoundsTestSuite) TestAnEffectThatOnlyPutsAConditionIsRefusedBeforeAnythingIsCharged() {
	data := s.fixtures.barbarian(2)
	definition := rageDescription(*refs.Conditions.Raging(), ragingBindings())
	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: data.ID, StatusApplicationID: "rage-1"})
	s.Require().NoError(err)

	out, err := Resolve(s.ctx, &Input{
		World: s.fixtures.world(), Participants: []Participant{{Character: data}}, Machine: machine,
		Game:         s.scenes.game,
		Cost:         &Cost{PayerID: data.ID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: s.fixtures.statusCapabilities(),
	})

	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), refs.Features.Rage().String()+" on the statuses path puts a condition on its user and gives no status")
	s.Nil(out)
	s.Equal(1, data.ActionEconomy.BonusActionsRemaining, "the bonus action is untouched")
	s.Equal(2, data.Resources[resources.RageCharges].Current, "the charges are untouched")
	s.Empty(data.Statuses)
	s.Empty(data.Conditions)
}
