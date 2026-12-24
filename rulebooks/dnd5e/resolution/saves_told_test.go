// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestATurnEndSaveIsToldOnTheBoundary: a save a status asks at its
// holder's turn end is told on the boundary's Saved, as a strike tells its
// statuses' saves on the output's.
func (s *BoundaryStatusesTestSuite) TestATurnEndSaveIsToldOnTheBoundary() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}, Roller: &sequenceRoller{singles: []int{19}}},
		s.scenes.member(heroID, status.Data{ID: "turnsaver"}))
	s.Require().NoError(err)
	boundary, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok)
	s.Require().Len(boundary.Saved, 1)
	told := boundary.Saved[0]
	s.Equal(status.RefOf("turnsaver").String(), told.Source.Ref)
	s.Equal(encounter.MemberID(heroID), told.Save.Saver)
	s.Equal("con", told.Save.Ability)
	s.Equal(10, told.Save.DC)
	s.NotNil(told.Save.Calculation)
	s.Empty(out.Saved, "a boundary tells its saves on its own outcome")
}
