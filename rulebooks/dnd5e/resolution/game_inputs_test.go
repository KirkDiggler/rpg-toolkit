// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GameInputsTestSuite holds the inputs that read sheets to the one rule: a
// participant holding statuses needs the game ([ErrNoGame]), and with the
// game the statuses load.
type GameInputsTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *ResolveTestSuite
	game   *status.Game
}

func TestGameInputsSuite(t *testing.T) {
	suite.Run(t, new(GameInputsTestSuite))
}

func (s *GameInputsTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &ResolveTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.game = game
}

// blessed is the hero holding blessed, as a participant.
func (s *GameInputsTestSuite) blessed() Participant {
	data := s.scenes.barbarian()
	data.Statuses = []status.Data{{ID: "blessed"}}
	return Participant{Character: data}
}

// TestParticipation holds Participation to loading what is held, not only
// to accepting a game: a status the game does not know is refused by name,
// which only a load can find.
func (s *GameInputsTestSuite) TestParticipation() {
	_, err := Participation(s.ctx, &ParticipationInput{Participants: []Participant{s.blessed()}})
	s.Require().ErrorIs(err, ErrNoGame)
	out, err := Participation(s.ctx, &ParticipationInput{Participants: []Participant{s.blessed()}, Game: s.game})
	s.Require().NoError(err)
	s.Len(out.Members, 1)

	unknown := s.blessed()
	unknown.Character.Statuses = []status.Data{{ID: "nobody_wrote_this"}}
	_, err = Participation(s.ctx, &ParticipationInput{Participants: []Participant{unknown}, Game: s.game})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.ErrorContains(err, "nobody_wrote_this")
}

func (s *GameInputsTestSuite) TestHealingAndKnownTargetsAndStabilization() {
	cast := []Participant{s.blessed()}
	_, err := HealingTargets(s.ctx, &HealingTargetsInput{CasterID: heroID, Candidates: []string{heroID}, Participants: cast})
	s.Require().ErrorIs(err, ErrNoGame)
	_, err = RangedHealingTargets(s.ctx, &RangedHealingTargetsInput{
		HealingTargetsInput: HealingTargetsInput{CasterID: heroID, Candidates: []string{heroID}, Participants: cast},
	})
	s.Require().ErrorIs(err, ErrNoGame)
	_, err = KnownCreatureTargets(s.ctx, &KnownCreatureTargetsInput{CasterID: heroID, Candidates: []string{heroID}, Participants: cast, StaleTargetPolicy: StaleTargetRefuse})
	s.Require().ErrorIs(err, ErrNoGame)
	_, err = StabilizationTargets(s.ctx, &StabilizationTargetsInput{CasterID: heroID, Candidates: []string{heroID}, Participants: cast})
	s.Require().ErrorIs(err, ErrNoGame)
}

func (s *GameInputsTestSuite) TestPay() {
	hero := s.blessed().Character
	_, err := Pay(s.ctx, &PayInput{Character: hero})
	s.Require().ErrorIs(err, ErrNoGame)
	_, err = Pay(s.ctx, &PayInput{Character: hero, Game: s.game})
	s.Require().NoError(err, "a free payment with the game loads the statuses")
}

func (s *GameInputsTestSuite) TestCheckResume() {
	pose := &CheckPoseTestSuite{}
	pose.SetT(s.T())
	pose.SetupTest()
	posed, err := pose.check(pose.checker(pose.guided()))
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed)

	checker := pose.checker(pose.guided())
	checker.Statuses = []status.Data{{ID: "blessed"}}
	_, err = ResumeCheck(s.ctx, &CheckResumeInput{Pause: *posed.Posed, Answer: Decline(), Character: checker})
	s.Require().ErrorIs(err, ErrNoGame)
	_, err = ResumeCheck(s.ctx, &CheckResumeInput{Pause: *posed.Posed, Answer: Decline(), Character: checker, Game: s.game})
	s.Require().NoError(err)
}
