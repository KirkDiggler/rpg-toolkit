// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAStatusThatFailsToLoadRefusesTheProjection is rpg-api#1078's probe,
// restored from adddf575 projection_test.go with the giverless Inspired
// condition as a status the game cannot load (a status the rulebook does not
// know): the projection refuses and names it rather than folding around it.
func (s *ProjectionTestSuite) TestAStatusThatFailsToLoadRefusesTheProjection() {
	record := s.barbarian(s.unarmoredDefense(), status.Data{ID: "never_authored"})

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().Error(err, "a status that will not load is not folded around")
	s.Require().Nil(out)
	s.Require().Contains(err.Error(), "never_authored", "and the refusal names it")
}

// TestAGiverlessDieIsNotFoldedAround is the probe's own fixture: an inspired
// die held with no giver. FINDING if it folds: legacy refused the projection.
func (s *ProjectionTestSuite) TestAGiverlessDieIsNotFoldedAround() {
	record := s.barbarian(s.unarmoredDefense(), status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}})

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().Error(err, "a die with no giver is not folded around")
	s.Require().Nil(out)
	s.Require().Contains(err.Error(), "inspired")
}
