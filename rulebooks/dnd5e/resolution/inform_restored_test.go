// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// Restored from adddf575 inform_test.go onto the statuses' rows: sneak
// attack is the sneak_attack status's row, per target.

func (s *PreviewTestSuite) TestInformAttackSneakAttackPerTarget() {
	seen := previewSeen{informGoblin1: {}, informGoblin2: {}}
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, true, seen), s.armed(), informGoblin1, informGoblin2)

	none := s.rowOf(out.StatusRows, "sneak_attack")
	s.Equal(generic.Depends, none.State, "with no target named the row depends")

	beside := s.rowOf(out.StatusRowsByTarget[informGoblin1], "sneak_attack")
	s.Equal(generic.Applies, beside.State, "reason: %s", beside.Why)
	s.Equal("+1d6", beside.Does)

	alone := s.rowOf(out.StatusRowsByTarget[informGoblin2], "sneak_attack")
	s.NotEqual(generic.Applies, alone.State, "no advantage and no enemy of the goblin beside it: %s", alone.Why)

	for target, rows := range out.StatusRowsByTarget {
		s.Require().Len(rows, len(out.StatusRows), target)
		for i := range rows {
			s.Equal(out.StatusRows[i].Status, rows[i].Status, "%s row %d", target, i)
		}
	}
}

func (s *PreviewTestSuite) TestInformAttackHandaxeDoesNotSneakAttack() {
	enc := s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{informGoblin1: {}})
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)

	out, err := InformAttack(&InformAttackInput{
		Observed: observed, Actor: s.armed(), Attack: handaxe().Attack, Targets: []string{informGoblin1}, Game: s.game,
	})
	s.Require().NoError(err)

	row := s.rowOf(out.StatusRowsByTarget[informGoblin1], "sneak_attack")
	s.Equal(generic.DoesNotApply, row.State, "a thrown handaxe is neither finesse nor a ranged weapon: %s", row.Why)
	s.Empty(row.Does)
}
