// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

// TestAnEffectThatGivesNothingIsRefusedBeforeAnythingIsCharged: an effect
// on its user with neither healing nor a status has nothing to deliver (a
// description can no longer put a condition), so it is refused as the door
// is built, in the description's own words, before anything is charged. Catches: a bodiless
// effect slipping through as a silent no-op that still spends its cost.
func (s *EffectGiveRoundsTestSuite) TestAnEffectThatGivesNothingIsRefusedBeforeAnythingIsCharged() {
	data := s.fixtures.barbarian(2)
	definition := rageDescription()
	definition.Effect.Status = nil
	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: data.ID, StatusApplicationID: "rage-1"})

	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), "a heal or a status, and it has neither")
	s.Nil(machine)
}
