// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GameInputsTestSuite holds the inputs that read sheets to the interim rule
// ([callOnStatuses]): with the game the statuses held load, so one the game
// does not know is refused by name; with no game the call runs legacy and
// the statuses are carried untouched, not even loaded.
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

// unknown is the hero holding a rulebook status that no longer fits what
// it was saved with ([misfitBlessed]), as a participant: only a load can
// refuse it. (An id no game has loads inert, and proves nothing.)
func (s *GameInputsTestSuite) unknown() Participant {
	data := s.scenes.barbarian()
	data.Statuses = []status.Data{misfitBlessed}
	return Participant{Character: data}
}

// TestParticipation holds Participation to loading what is held, not only
// to accepting a game: a status that no longer fits is refused by name,
// which only a load can find, and with no game it is not loaded at all.
func (s *GameInputsTestSuite) TestParticipation() {
	out, err := Participation(s.ctx, &ParticipationInput{Participants: []Participant{s.blessed()}, Game: s.game})
	s.Require().NoError(err)
	s.Len(out.Members, 1)

	_, err = Participation(s.ctx, &ParticipationInput{Participants: []Participant{s.unknown()}, Game: s.game})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.ErrorContains(err, "blessed")

	_, err = Participation(s.ctx, &ParticipationInput{Game: rulebookGame(), Participants: []Participant{s.unknown()}})
	s.Require().NoError(err, "no game runs legacy and ignores statuses")
}

func (s *GameInputsTestSuite) TestHealingAndKnownTargetsAndStabilization() {
	for _, game := range []*status.Game{s.game, nil} {
		cast := []Participant{s.unknown()}
		calls := map[string]error{}
		_, calls["healing"] = HealingTargets(s.ctx, &HealingTargetsInput{
			CasterID: heroID, Candidates: []string{heroID}, Participants: cast, Game: game})
		_, calls["ranged healing"] = RangedHealingTargets(s.ctx, &RangedHealingTargetsInput{
			HealingTargetsInput: HealingTargetsInput{CasterID: heroID, Candidates: []string{heroID}, Participants: cast, Game: game},
		})
		_, calls["known targets"] = KnownCreatureTargets(s.ctx, &KnownCreatureTargetsInput{
			CasterID: heroID, Candidates: []string{heroID}, Participants: cast, StaleTargetPolicy: StaleTargetRefuse, Game: game})
		_, err := StabilizationTargets(s.ctx, &StabilizationTargetsInput{
			CasterID: heroID, Candidates: []string{heroID}, Participants: cast, Game: game})
		s.NotErrorIs(err, ErrBadParticipant, "stabilization reads no statuses, with or without the game")
		for name, err := range calls {
			if game != nil {
				s.ErrorIs(err, ErrBadParticipant, "%s with the game loads the statuses", name)
			} else {
				s.NotErrorIs(err, ErrBadParticipant, "%s with no game does not load them", name)
			}
		}
	}
}

func (s *GameInputsTestSuite) TestPay() {
	_, err := Pay(s.ctx, &PayInput{Character: s.blessed().Character, Game: s.game})
	s.Require().NoError(err, "a free payment with the game loads the statuses")
	_, err = Pay(s.ctx, &PayInput{Character: s.unknown().Character, Game: s.game})
	s.Require().ErrorIs(err, ErrBadParticipant)
	_, err = Pay(s.ctx, &PayInput{Game: rulebookGame(), Character: s.unknown().Character})
	s.Require().NoError(err, "no game runs legacy and ignores statuses")
}

func (s *GameInputsTestSuite) TestCheckResume() {
	pose := &CheckPoseTestSuite{}
	pose.SetT(s.T())
	pose.SetupTest()
	posed, err := pose.check(pose.checker(pose.guided()))
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed)

	checker := pose.checker(pose.guided())
	checker.Statuses = []status.Data{{ID: "nobody_wrote_this"}}
	_, err = ResumeCheck(s.ctx, &CheckResumeInput{Game: rulebookGame(), Pause: *posed.Posed, Answer: Decline(), Character: checker})
	s.Require().NoError(err, "no game runs legacy and ignores statuses")

	checker.Statuses = []status.Data{{ID: "blessed"}}
	_, err = ResumeCheck(s.ctx, &CheckResumeInput{Pause: *posed.Posed, Answer: Decline(), Character: checker, Game: s.game})
	s.Require().NoError(err)
}
