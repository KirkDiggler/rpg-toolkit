// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RacesSuite holds the races' statuses: dwarven_toughness, the Hill
// Dwarf's (rpg-project#2089).
type RacesSuite struct{ suite.Suite }

func TestRacesSuite(t *testing.T) { suite.Run(t, new(RacesSuite)) }

// tough is what a creature holding only dwarven_toughness holds.
func (s *RacesSuite) tough() status.Held {
	g, err := status.NewGame(&status.GameInput{Rulebook: rulebookFamily(s.T(), rulebookRaces)})
	s.Require().NoError(err)
	_, held, gone := took(s.T(), status.Held{}, given(s.T(), g, refs.Statuses.DwarvenToughness().ID, nil))
	s.Require().Empty(gone)
	return held
}

// Dwarven Toughness raises the hit point maximum by the holder's level,
// in any class: the character's level, not one class's.
func (s *RacesSuite) TestDwarvenToughnessRaisesMaxHitPointsByLevel() {
	read, err := status.ReadSheet(s.tough(), status.SheetFacts{Numbers: map[string]int{"level": 3, "monk_level": 3}})
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "dwarven_toughness", Title: "Dwarven Toughness", Amount: 3}}, read.MaxHitPoints)
}

// A holder with no level is refused, not read as level 0.
func (s *RacesSuite) TestDwarvenToughnessRefusesAHolderWithNoLevel() {
	_, err := status.ReadSheet(s.tough(), status.SheetFacts{Numbers: map[string]int{}})
	s.ErrorContains(err, `no number called "level"`)
}
