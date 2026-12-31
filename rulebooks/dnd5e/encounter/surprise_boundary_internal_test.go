// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// SurpriseCrossingSuite pins [Boundary.Surprised] through a boundary pause:
// a formation whose start's hearing asks somebody owes the rest of its starts,
// and a start that is owed must still say who the fight surprised.
type SurpriseCrossingSuite struct {
	suite.Suite
}

func TestSurpriseCrossingSuite(t *testing.T) { suite.Run(t, new(SurpriseCrossingSuite)) }

// Catches the flag dropped on the way to the blob or back.
func (s *SurpriseCrossingSuite) TestAnOwedStartKeepsWhoWasSurprised() {
	owed := &boundaryPause{rest: [][]Boundary{{
		{Kind: CombatStarted, Subject: "alice", Round: 1, Surprised: true},
		{Kind: CombatStarted, Subject: "goblin", Round: 1},
	}}}

	back := boundaryPauseFrom(boundaryPauseDataFrom(owed))

	s.Equal(owed.rest, back.rest)
}

// Catches a stored crossing this build could not have written: only a
// fight's start says who it surprised.
func (s *SurpriseCrossingSuite) TestOnlyAFightsStartMaySaySurprised() {
	members := map[core.EntityID]struct{}{"alice": {}}
	pause := func(c CrossingData) *PauseData {
		return &PauseData{Member: "alice", Boundary: &BoundaryPauseData{Rest: [][]CrossingData{{c}}}}
	}

	s.NoError(validateBoundaryPause(pause(CrossingData{Kind: CombatStarted, Subject: "alice", Surprised: true}), members))
	for _, kind := range []BoundaryKind{TurnStarted, TurnEnded, CombatEnded} {
		s.ErrorIs(validateBoundaryPause(pause(CrossingData{Kind: kind, Subject: "alice", Surprised: true}), members),
			ErrInvalidData, string(kind))
	}
}
