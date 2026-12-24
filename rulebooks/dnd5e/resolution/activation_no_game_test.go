// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// TestAGivingAbilityWithNoGameIsRefused: Dodge's use lands dodging, which
// only a game can give; with no game the activation is refused with
// ErrNoGame rather than finishing having given nothing, and no sheet comes
// back to be saved.
func (s *ActivationTestSuite) TestAGivingAbilityWithNoGameIsRefused() {
	out, err := s.run(
		&ActivationInput{MemberID: heroID, Ability: refs.CombatAbilities.Dodge(), Roller: dice.NewRoller()},
		s.world(),
		[]Participant{{Character: s.barbarian(2)}},
	)
	s.Require().ErrorIs(err, ErrNoGame)
	s.ErrorContains(err, "dodging")
	s.Nil(out)
}
