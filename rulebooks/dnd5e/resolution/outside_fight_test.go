// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// TestADodgesNextTurnCountIsMarkedOutsideAFight: dodging ends at its
// holder's next turn start, and its fallback one-round count is the
// root's to start only outside a fight. Given under the activation's
// link, the count reaches the host with OutsideFight set, so a host
// starts nothing for a member in a fight's turn order.
func (s *ActivateStatusTestSuite) TestADodgesNextTurnCountIsMarkedOutsideAFight() {
	roller := facedRoller{d20: 20, other: 1}
	machine, err := NewActivation(&ActivationInput{
		MemberID: heroID, Ability: refs.CombatAbilities.Dodge(), Roller: roller, ApplicationID: "dodge-1",
	})
	s.Require().NoError(err)
	out, err := s.resolve(machine, roller, nil, s.scene(s.fixtures.barbarian(2))...)
	s.Require().NoError(err)

	s.Equal([]StatusRoundCountChange{{
		Member: heroID, ApplicationID: "dodge-1", CountName: "next turn", Rounds: 1, OutsideFight: true,
	}}, out.StatusRoundCountChanges)
}

// TestAnUnlinkedDodgeIsRefusedBeforeItsPrice: dodging counts its next
// turn, so a Dodge whose caller names no link is refused by name before
// the action is paid; resolution mints no link and drops no count.
// Disengage counts nothing and needs none.
func (s *ActivateStatusTestSuite) TestAnUnlinkedDodgeIsRefusedBeforeItsPrice() {
	roller := facedRoller{d20: 20, other: 1}
	hero := s.fixtures.barbarian(2)
	machine, err := NewActivation(&ActivationInput{MemberID: heroID, Ability: refs.CombatAbilities.Dodge(), Roller: roller})
	s.Require().NoError(err)
	out, err := s.resolve(machine, roller, nil, s.scene(hero)...)
	s.Require().ErrorIs(err, ErrBadActivation)
	s.Contains(err.Error(), `gives dodging, which counts "next turn", and names no link`)
	s.Nil(out, "nothing is paid or written")

	machine, err = NewActivation(&ActivationInput{MemberID: heroID, Ability: refs.CombatAbilities.Disengage(), Roller: roller})
	s.Require().NoError(err)
	_, err = s.resolve(machine, roller, nil, s.scene(s.fixtures.barbarian(2))...)
	s.Require().NoError(err, "a status that counts nothing needs no link")
}
