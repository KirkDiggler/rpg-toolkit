// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// castShapedProbe is a door whose shape depends on the call's cast, as a
// door does until the legacy path is deleted: on the statuses path when
// anyone holds a status. It records the shape it was given and that it ran.
type castShapedProbe struct {
	shape doorShape
	ran   bool
}

func (p *castShapedProbe) doorShapeFor(cast *Participants) doorShape {
	p.shape = shapeLegacy
	for _, id := range cast.order {
		if len(cast.courier.heldBy(id)) > 0 {
			p.shape = shapeStatuses
		}
	}
	return p.shape
}

func (p *castShapedProbe) Start(_ context.Context, _ *Participants) (Step, error) {
	p.ran = true
	return Done{Outcome: captureOutcome{}}, nil
}

// DoorShapeTestSuite proves the one-flip guard for a door whose shape the
// cast decides: all legacy and all statuses run, a mixed cast is refused,
// and the static doors still refuse each other's system.
type DoorShapeTestSuite struct {
	suite.Suite

	held *CourierHeldTestSuite
}

func TestDoorShapeSuite(t *testing.T) {
	suite.Run(t, new(DoorShapeTestSuite))
}

func (s *DoorShapeTestSuite) SetupTest() {
	s.held = &CourierHeldTestSuite{}
	s.held.SetT(s.T())
	s.held.SetupTest()
}

// legacyHero is the hero carrying a condition blob and no status.
func (s *DoorShapeTestSuite) legacyHero() Participant {
	hero := s.held.hero()
	hero.Conditions = []json.RawMessage{s.held.scenes.dodging()}
	return Participant{Character: hero}
}

// statusAlly is the ally holding blessed.
func (s *DoorShapeTestSuite) statusAlly() Participant {
	ally := s.held.hero(status.Data{ID: "blessed"})
	ally.ID = allyID
	return Participant{Character: ally}
}

func (s *DoorShapeTestSuite) TestAnAllLegacyCastRunsOnTheLegacyPath() {
	probe := &castShapedProbe{}
	_, err := s.held.resolve(probe, s.held.game, s.legacyHero())
	s.Require().NoError(err)
	s.True(probe.ran)
	s.Equal(shapeLegacy, probe.shape)
}

func (s *DoorShapeTestSuite) TestAnAllStatusesCastRunsOnTheStatusesPath() {
	probe := &castShapedProbe{}
	_, err := s.held.resolve(probe, s.held.game, Participant{Character: s.held.hero(status.Data{ID: "blessed"})})
	s.Require().NoError(err)
	s.True(probe.ran)
	s.Equal(shapeStatuses, probe.shape)
}

func (s *DoorShapeTestSuite) TestAMixedCastIsRefusedByACastShapedDoor() {
	probe := &castShapedProbe{}
	_, err := s.held.resolve(probe, s.held.game, s.legacyHero(), s.statusAlly())
	s.Require().ErrorIs(err, ErrLegacyHeld, "anyone holding a status puts the door on the statuses path")
	s.ErrorContains(err, heroID)
	s.False(probe.ran)
}

func (s *DoorShapeTestSuite) TestAMixedCastIsRefusedByAStaticDoorEitherWay() {
	_, err := s.held.resolve(&heldProbe{legacy: true}, s.held.game, s.legacyHero(), s.statusAlly())
	s.Require().ErrorIs(err, ErrStatusesUnheard, "a legacy door refuses the status")
	s.ErrorContains(err, allyID)

	_, err = s.held.resolve(&heldProbe{}, s.held.game, s.legacyHero(), s.statusAlly())
	s.Require().ErrorIs(err, ErrLegacyHeld, "a statuses door refuses the blob")
	s.ErrorContains(err, heroID)
}
