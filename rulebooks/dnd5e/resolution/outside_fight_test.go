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
