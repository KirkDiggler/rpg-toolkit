// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// castShapedProbe is a door that does nothing but record that it ran.
type castShapedProbe struct {
	ran bool
}

func (p *castShapedProbe) Start(_ context.Context, _ *Participants) (Step, error) {
	p.ran = true
	return Done{Outcome: captureOutcome{}}, nil
}

// StrikeShapeTestSuite is the strike reading what is held: a held status
// changes the swing.
type StrikeShapeTestSuite struct {
	strikeScenes
}

func TestStrikeShapeSuite(t *testing.T) {
	suite.Run(t, new(StrikeShapeTestSuite))
}

// improved is improved critical from 19, a status that would make a 19 crit.
func improved() []status.Data {
	return []status.Data{{ID: "improved_critical", With: map[string]any{"crit_from": 19}}}
}

func (s *StrikeShapeTestSuite) TestAStatusesOnlyCastWithAGameRunsStatuses() {
	s.roll(19, 2, 2)
	o, _ := s.strikeAt(s.strike(), s.three(improved(), nil, nil)...)
	s.True(o.Critical, "on the statuses path improved critical is read")
}
