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

// castShapedProbe is a door that runs on the call's path, as every door does
// until the legacy path is deleted at R13 ([callOnStatuses]). It records the
// path it was started on and that it ran.
type castShapedProbe struct {
	shape doorShape
	ran   bool
}

func (p *castShapedProbe) perCallShape() {}

func (p *castShapedProbe) Start(_ context.Context, cast *Participants) (Step, error) {
	p.ran = true
	p.shape = callShape(cast)
	return Done{Outcome: captureOutcome{}}, nil
}

// DoorShapeTestSuite proves the interim rule for a door that runs on the
// call's path: statuses if and only if a game is given and no participant
// holds a condition; otherwise legacy, with the statuses carried untouched.
// Nothing is refused for being mixed until R13.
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

func (s *DoorShapeTestSuite) TestAnAllStatusesCastWithNoGameRunsOnTheLegacyPath() {
	probe := &castShapedProbe{}
	_, err := s.held.resolve(probe, nil, Participant{Character: s.held.hero(status.Data{ID: "blessed"})})
	s.Require().NoError(err, "no game is no refusal until R13")
	s.True(probe.ran)
	s.Equal(shapeLegacy, probe.shape)
}

func (s *DoorShapeTestSuite) TestAMixedCastRunsOnTheLegacyPath() {
	probe := &castShapedProbe{}
	_, err := s.held.resolve(probe, s.held.game, s.legacyHero(), s.statusAlly())
	s.Require().NoError(err, "a mixed cast is no refusal until R13")
	s.True(probe.ran)
	s.Equal(shapeLegacy, probe.shape, "one condition held puts the call on the legacy path")
}

func (s *DoorShapeTestSuite) TestAStaticLegacyDoorRunsOverHeldStatuses() {
	_, err := s.held.resolve(&heldProbe{legacy: true}, s.held.game, s.legacyHero(), s.statusAlly())
	s.Require().NoError(err, "the ally's status is carried untouched")
}

func (s *DoorShapeTestSuite) TestAStaticStatusesDoorOnALegacyCallIsRefused() {
	_, err := s.held.resolve(&heldProbe{}, s.held.game, s.legacyHero(), s.statusAlly())
	s.Require().ErrorIs(err, ErrLegacyHeld, "a door that reads only statuses has no courier on a legacy call")
	s.ErrorContains(err, heroID)

	_, err = s.held.resolve(&heldProbe{}, nil, s.statusAlly())
	s.Require().ErrorIs(err, ErrNoGame, "and names no game when that is why")
}

// StrikeShapeTestSuite is the interim rule on a real door, the strike:
// which path a call takes decides whether a held status changes the swing.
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

// heroCarriedUntouched asserts out wrote the hero's statuses back as given,
// or not at all.
func (s *StrikeShapeTestSuite) heroCarriedUntouched(out *Output) {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == heroID {
			s.Equal(improved(), ch.Statuses, "the statuses are carried untouched")
		}
	}
}

func (s *StrikeShapeTestSuite) TestACreatureHoldingBothRunsLegacyWithAGame() {
	cast := s.three(improved(), nil, nil)
	cast[0].Character.Conditions = []json.RawMessage{s.scenes.dodging()}
	s.roll(19, 2)
	o, out := s.strikeAt(s.strike(), cast...)
	s.False(o.Critical, "on the legacy path the held status is not read")
	s.Empty(o.StatusDamage)
	s.heroCarriedUntouched(out)
}

func (s *StrikeShapeTestSuite) TestAStatusesOnlyCastWithAGameRunsStatuses() {
	s.roll(19, 2, 2)
	o, _ := s.strikeAt(s.strike(), s.three(improved(), nil, nil)...)
	s.True(o.Critical, "on the statuses path improved critical is read")
}

func (s *StrikeShapeTestSuite) TestAStatusesOnlyCastWithNoGameRunsLegacy() {
	s.game = nil
	s.roll(19, 2)
	o, out := s.strikeAt(s.strike(), s.three(improved(), nil, nil)...)
	s.False(o.Critical, "with no game the held status changes nothing")
	s.heroCarriedUntouched(out)
}
