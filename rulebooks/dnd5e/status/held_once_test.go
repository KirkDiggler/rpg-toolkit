// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HeldOnceSuite pins that a sheet holding two of a status play never keeps
// twice is refused where held statuses are loaded (Game.LoadHeld), and that
// every status play does hold twice still loads.
type HeldOnceSuite struct{ suite.Suite }

func TestHeldOnceSuite(t *testing.T) { suite.Run(t, new(HeldOnceSuite)) }

// saved is the rulebook status id given with with, as a sheet saves it.
func (s *HeldOnceSuite) saved(id string, with map[string]any) status.Data {
	d, err := status.ToData(given(s.T(), status.RulebookGame(), id, with))
	s.Require().NoError(err)
	return d
}

// Raging is refused a second giving and divine favor is refreshed by one:
// neither is ever held twice, so a sheet that holds two fails closed, by
// name, on the load and on every read through it.
func (s *HeldOnceSuite) TestARefusedOrRefreshedStatusHeldTwiceIsRefused() {
	game := status.RulebookGame()
	for id, with := range map[string]map[string]any{
		"raging":       {status.NumberDamageBonus: 2},
		"divine_favor": nil,
	} {
		twice := []status.Data{s.saved(id, with), s.saved(id, with)}
		_, err := game.LoadHeld(twice)
		s.Require().Error(err, id)
		s.ErrorContains(err, `"`+id+`"`)
		s.ErrorContains(err, "held twice")
		_, err = game.ReadLimits(twice, nil)
		s.ErrorContains(err, "held twice", "%s: the read fails closed", id)
	}
}

// What play does hold twice loads: two immunities given differently
// (stack), two clerics' blessings (overlap), and one of each status.
func (s *HeldOnceSuite) TestWhatPlayHoldsTwiceLoads() {
	game := status.RulebookGame()
	for name, saved := range map[string][]status.Data{
		"stack":   {s.saved("immunity", map[string]any{"type": "poison"}), s.saved("immunity", map[string]any{"type": "psychic"})},
		"overlap": {s.saved("blessed", map[string]any{status.GiverHole: "a"}), s.saved("blessed", map[string]any{status.GiverHole: "b"})},
		"once":    {s.saved("raging", map[string]any{status.NumberDamageBonus: 2}), s.saved("divine_favor", nil)},
	} {
		_, err := game.LoadHeld(saved)
		s.NoError(err, name)
	}
}
