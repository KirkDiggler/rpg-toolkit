// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// EffectGiveRoundsTestSuite is a used thing that gives a status for a
// number of rounds, on the statuses path (rpg-project#1859, the flip trial's
// "a status's own count never ends it": the tonic). The thing's rounds are
// the giving's until rounds, so the count the courier asks the host for is
// the one the root names for them ([status.CountRounds]), and a status that
// ends when its giving's rounds are up ends at that count's lapse.
type EffectGiveRoundsTestSuite struct {
	suite.Suite

	ctx      context.Context
	scenes   *CourierTestSuite
	fixtures *ActivationTestSuite
}

func TestEffectGiveRoundsSuite(t *testing.T) {
	suite.Run(t, new(EffectGiveRoundsTestSuite))
}

// tonicLink is the application the tonic's giving is made under.
const tonicLink = "status:run-1:bulls-strength:" + activationFighterID

func (s *EffectGiveRoundsTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	// The site's Bull's strength as the root compiles a status given for
	// three rounds: it ends when its giving's rounds are up.
	compiled, err := status.CompileStatus(&status.CompileInput{
		ID: bullsID, Status: json.RawMessage(bullsBlock), Until: &status.Until{Rounds: 3},
	})
	s.Require().NoError(err)
	site, err := json.Marshal(compiled.Statuses)
	s.Require().NoError(err)
	s.scenes.game = s.scenes.gameOf(string(site))
	s.fixtures = &ActivationTestSuite{}
	s.fixtures.SetT(s.T())
	s.fixtures.SetupTest()
}

// use is the fighter using the tonic (ten rounds) once, under tonicLink.
func (s *EffectGiveRoundsTestSuite) use(data *character.Data) *Output {
	in, definition := s.fixtures.statusInput(data, tonicItem, tonicLink)
	machine, err := NewAction(in)
	s.Require().NoError(err)
	out, err := s.scenes.recordable(Resolve(s.ctx, &Input{
		World: s.fixtures.fighterOnlyWorld(), Participants: []Participant{{Character: data}}, Machine: machine,
		Game:         s.scenes.game,
		Cost:         &Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: s.fixtures.statusCapabilities(),
	}))
	s.Require().NoError(err)
	return out
}

// lapse is the boundary at which the host's count called name, under the
// tonic's link, runs out for the fighter holding saved.
func (s *EffectGiveRoundsTestSuite) lapse(name string, saved []status.Data) *Output {
	machine, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{{
		Member: activationFighterID, ApplicationID: tonicLink, CountName: name,
	}}})
	s.Require().NoError(err)
	data := s.fixtures.fighterAt(1, 4, 12)
	data.Conditions, data.Statuses = nil, saved
	out, err := s.scenes.recordable(Resolve(s.ctx, &Input{
		World: s.fixtures.fighterOnlyWorld(), Participants: []Participant{{Character: data}}, Machine: machine,
		Game: s.scenes.game, Capabilities: s.fixtures.statusCapabilities(),
	}))
	s.Require().NoError(err)
	return out
}

// TestAThingsRoundsAreTheGivingsCountAndItsLapseEndsTheStatus: the tonic
// gives Bull's strength for ten rounds. The courier asks the host for ten
// rounds under the giving's count, after the status's own three, so the
// thing's ten are the count the host keeps; and when that count lapses
// the status ends as its rounds being up.
func (s *EffectGiveRoundsTestSuite) TestAThingsRoundsAreTheGivingsCountAndItsLapseEndsTheStatus() {
	data := s.fixtures.holder(s.fixtures.tonic(tonicItem, 1))
	data.Conditions = nil

	out := s.use(data)

	s.Equal(map[string]string{bullsID: tonicLink}, links(statusesOf(out, activationFighterID)), "the tonic gives it")
	s.Equal([]StatusRoundCountChange{
		{Member: activationFighterID, ApplicationID: tonicLink, CountName: status.CountRounds, Rounds: 3},
		{Member: activationFighterID, ApplicationID: tonicLink, CountName: status.CountRounds, Rounds: bullsRounds},
	}, out.StatusRoundCountChanges, "the thing's rounds replace the status's own, under one count")

	ended := s.lapse(status.CountRounds, statusesOf(out, activationFighterID))

	s.Equal([][3]string{{activationFighterID, ref(bullsID), string(status.ReasonExpired)}}, boundaryEnded(ended),
		"the giving's rounds are up, and the status ends")
	s.Empty(statusesOf(ended, activationFighterID))
}

// TestAThingsRoundsEndAStatusWithNoRoundsOfItsOwn: Bull's strength
// compiled with no until of its own (the trial's tonic: "a status's own
// count never ends it") still ends when the thing's count of rounds
// lapses. The root gives every status that holds something the lapse of
// [status.CountRounds], so the thing's ten rounds, the only count asked
// for, end it as expired.
func (s *EffectGiveRoundsTestSuite) TestAThingsRoundsEndAStatusWithNoRoundsOfItsOwn() {
	compiled, err := status.CompileStatus(&status.CompileInput{ID: bullsID, Status: json.RawMessage(bullsBlock)})
	s.Require().NoError(err)
	site, err := json.Marshal(compiled.Statuses)
	s.Require().NoError(err)
	s.scenes.game = s.scenes.gameOf(string(site))
	data := s.fixtures.holder(s.fixtures.tonic(tonicItem, 1))
	data.Conditions = nil

	out := s.use(data)

	s.Equal([]StatusRoundCountChange{
		{Member: activationFighterID, ApplicationID: tonicLink, CountName: status.CountRounds, Rounds: bullsRounds},
	}, out.StatusRoundCountChanges, "the thing's rounds are the only count")

	ended := s.lapse(status.CountRounds, statusesOf(out, activationFighterID))

	s.Equal([][3]string{{activationFighterID, ref(bullsID), string(status.ReasonExpired)}}, boundaryEnded(ended),
		"the thing's rounds are up, and the status ends")
	s.Empty(statusesOf(ended, activationFighterID))
}
