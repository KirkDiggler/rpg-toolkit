// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// SpeedInPlaceSuite holds GetSpeed to a sheet nobody loaded.
type SpeedInPlaceSuite struct {
	suite.Suite
}

func TestSpeedInPlaceSuite(t *testing.T) { suite.Run(t, new(SpeedInPlaceSuite)) }

// A sheet built in place has no race, and a nil sheet no sheet at all:
// both know no speed and answer 0 rather than dereference nil.
func (s *SpeedInPlaceSuite) TestASheetWithNoRaceHasNoSpeed() {
	s.Zero((&Character{}).GetSpeed())
	var none *Character
	s.Zero(none.GetSpeed())
}
