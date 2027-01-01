// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package healing_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CeilingSuite holds a cast's heal carrying its ceiling (rpg-project#1949,
// the Life cleric's Preserve Life: "no higher than half its hit point
// maximum"). The ceiling is status's ([status.Ceiling], tested there), so a
// status's heal step carries the same one.
type CeilingSuite struct{ suite.Suite }

func TestCeilingSuite(t *testing.T) { suite.Run(t, new(CeilingSuite)) }

// half is Preserve Life's ceiling.
var half = status.Ceiling{Numerator: 1, Denominator: 2}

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

	wrong := healing.Declaration{Dice: "1d4", Ceiling: &status.Ceiling{Numerator: 2, Denominator: 2}}
	s.ErrorContains(wrong.Validate(), "ceiling")
}
