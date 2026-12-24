// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RollStatusTestSuite rolls a table save and a table skill on the statuses
// path: the hero holds a site status giving advantage on saves (steady)
// or on checks (keen).
type RollStatusTestSuite struct {
	suite.Suite
	ctx  context.Context
	h    *CourierTestSuite
	game *status.Game
}

func TestRollStatusSuite(t *testing.T) { suite.Run(t, new(RollStatusTestSuite)) }

func (s *RollStatusTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.h = &CourierTestSuite{}
	s.h.SetT(s.T())
	s.h.SetupTest()
	site := map[string]json.RawMessage{}
	for id, words := range map[string]string{
		"steady": `{"name":"Steady","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
		"keen":   `{"name":"Keen","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
	} {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(words)})
		s.Require().NoError(err)
		for k, v := range out.Site {
			site[k] = v
		}
	}
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.game = game
}

// TestATableSaveHearsWhatTheSaverHolds: holding steady, the save keeps the
// better of 5 and 17 with the game; with no game the status is carried
// untouched and the 5 stands, as before.
func (s *RollStatusTestSuite) TestATableSaveHearsWhatTheSaverHolds() {
	hero := func() SaveRollInput {
		return SaveRollInput{Character: s.h.member(heroID, status.Data{ID: "steady"}).Character, Ability: abilities.WIS,
			Roller: &d20Script{d20s: []int{5, 17}, other: 1}}
	}
	in := hero()
	in.Game = s.game
	out, err := RollSave(s.ctx, &in)
	s.Require().NoError(err)
	s.Equal(17, out.Roll, "advantage on saves, heard")

	in = hero()
	out, err = RollSave(s.ctx, &in)
	s.Require().NoError(err)
	s.Equal(5, out.Roll, "no game: legacy, nothing heard")
}

// TestATableSkillHearsWhatTheRollerHolds: holding keen, the Perception
// roll keeps the better of 5 and 17 with the game.
func (s *RollStatusTestSuite) TestATableSkillHearsWhatTheRollerHolds() {
	out, err := RollSkill(s.ctx, &SkillRollInput{
		Character: s.h.member(heroID, status.Data{ID: "keen"}).Character, Skill: "perception",
		Roller: &d20Script{d20s: []int{5, 17}, other: 1}, Game: s.game,
	})
	s.Require().NoError(err)
	s.Equal(17, out.Roll, "advantage on checks, heard")
	s.NotNil(out.Calculation)
}
