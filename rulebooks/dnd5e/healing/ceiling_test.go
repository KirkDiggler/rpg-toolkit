// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package healing_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
)

// CeilingSuite holds the ceiling a heal may carry (rpg-project#1949, the
// Life cleric's Preserve Life: "no higher than half its hit point
// maximum"): how many hit points a recipient may regain under it, and the
// declarations it refuses.
type CeilingSuite struct{ suite.Suite }

func TestCeilingSuite(t *testing.T) { suite.Run(t, new(CeilingSuite)) }

// half is Preserve Life's ceiling.
var half = healing.Ceiling{Numerator: 1, Denominator: 2}

// Catches a ceiling that heals past half, or heals a creature already
// above it: a recipient may regain up to half its maximum, rounded down,
// less what it has, and nothing once it has that much.
func (s *CeilingSuite) TestRoomIsUpToTheFractionOfTheMaximum() {
	for _, tc := range []struct {
		current, maximum, room int
	}{
		{current: 0, maximum: 20, room: 10},
		{current: 4, maximum: 20, room: 6},
		{current: 10, maximum: 20, room: 0},
		{current: 15, maximum: 20, room: 0},
		{current: 0, maximum: 21, room: 10},
		{current: 3, maximum: 7, room: 0},
		{current: 2, maximum: 7, room: 1},
	} {
		s.Equal(tc.room, half.Room(tc.current, tc.maximum), "%d of %d", tc.current, tc.maximum)
	}
	s.Equal(12, healing.Ceiling{Numerator: 3, Denominator: 4}.Room(3, 20), "three quarters of 20 is 15")
}

// Catches a ceiling that cannot be met: a numerator of at least one, below
// a denominator (a ceiling at the whole maximum is every heal's and is
// left out), and both positive.
func (s *CeilingSuite) TestAValidCeilingIsAFractionBelowTheWhole() {
	s.Require().NoError(half.Validate())
	for _, bad := range []healing.Ceiling{{Numerator: 0, Denominator: 2}, {Numerator: 2, Denominator: 2},
		{Numerator: 3, Denominator: 2}, {Numerator: 1, Denominator: 0}, {Numerator: -1, Denominator: 2}} {
		s.Error(bad.Validate(), "%+v", bad)
	}
}

// Catches a declaration that carries a bad ceiling, or loses one through
// a clone or the wire: Validate checks it, Clone detaches it, and it
// survives JSON; a declaration without one writes none.
func (s *CeilingSuite) TestADeclarationCarriesItsCeiling() {
	ceiling := half
	declared := healing.Declaration{Dice: "1d4", Ceiling: &ceiling}
	s.Require().NoError(declared.Validate())
	clone := declared.Clone()
	clone.Ceiling.Numerator = 2
	s.Equal(1, declared.Ceiling.Numerator, "the clone does not share it")

	encoded, err := json.Marshal(declared)
	s.Require().NoError(err)
	var back healing.Declaration
	s.Require().NoError(json.Unmarshal(encoded, &back))
	s.Equal(declared, back)
	plain, err := json.Marshal(healing.Declaration{Dice: "1d4"})
	s.Require().NoError(err)
	s.JSONEq(`{"Dice":"1d4","Modifiers":null}`, string(plain))

	wrong := healing.Declaration{Dice: "1d4", Ceiling: &healing.Ceiling{Numerator: 2, Denominator: 2}}
	s.ErrorContains(wrong.Validate(), "ceiling")
}
