// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAStatusTheGameDoesNotKnowLoadsInertAndProjects is rpg-api#1078's
// probe, restored from adddf575 projection_test.go with a status the game
// does not know (never authored). By design (the operator's ruling) an id
// the game does not know loads inert, everywhere, and is never refused: the
// sheet projects as it would without it, its AC and actions unchanged, and
// the holding is kept, shown inert by status.View. Legacy refused the
// projection and named it.
func (s *ProjectionTestSuite) TestAStatusTheGameDoesNotKnowLoadsInertAndProjects() {
	without, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: s.barbarian(s.unarmoredDefense())})
	s.Require().NoError(err)
	record := s.barbarian(s.unarmoredDefense(), status.Data{ID: "never_authored"})

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().NoError(err, "an unknown status loads inert, never refused")
	s.Require().NotNil(out)
	s.Equal(without.ArmorClass.Total, out.ArmorClass.Total, "the inert holding answers nothing")
	s.Equal(len(without.Actions), len(out.Actions))
	s.Contains(links(record.Statuses), "never_authored", "the holding is kept, not dropped")
}

// TestAGiverlessDieProjects is the probe's own fixture: an inspired die
// held with no giver. By design it is a valid holding (a die may be given
// by nobody the sheet names), so the projection folds it and the sheet
// projects; legacy refused it.
func (s *ProjectionTestSuite) TestAGiverlessDieProjects() {
	record := s.barbarian(s.unarmoredDefense(), status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}})

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().NoError(err, "a die with no giver is a valid holding")
	s.Require().NotNil(out)
	s.NotEmpty(out.Actions)
}
