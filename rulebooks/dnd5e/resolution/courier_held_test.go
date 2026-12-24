// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// heldSite is the game the held door is tested with: blessed hears every
// attack and never ends; helped has one use, spent by the next attack, and
// ends when it is spent.
const heldSite = `{
  "blessed": {"again": "replace", "effects": [{"on": ["attack"], "do": [{"kind": "bonus", "dice": "1d4"}]}]},
  "helped": {"again": "replace", "resources": {"uses": {"max": 1, "start": 1}}, "ends_when_empty": ["uses"],
    "effects": [{"on": ["attack"], "drain": {"uses": 1}, "do": [{"kind": "mode", "toward": "advantage"}]}]}
}`

// errProbe is the failure heldProbe returns when told to fail.
var errProbe = errors.New("probe failed")

// heldProbe is a statuses door that does one thing: when hear is set, the
// hero hears it, and the courier keeps what is left. When fail is set it
// then fails, after the change.
type heldProbe struct {
	hear   generic.Subject
	fail   bool
	legacy bool
}

func (p *heldProbe) doorShape() doorShape {
	if p.legacy {
		return shapeLegacy
	}
	return shapeStatuses
}

func (p *heldProbe) Start(_ context.Context, cast *Participants) (Step, error) {
	if p.hear != "" {
		_, next, _ := cast.courier.heldBy(heroID).Hear(generic.Event{Subject: p.hear})
		cast.courier.held[heroID] = next
	}
	if p.fail {
		return nil, errProbe
	}
	return Done{Outcome: captureOutcome{}}, nil
}

type CourierHeldTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *ResolveTestSuite
	game   *status.Game
}

func TestCourierHeldSuite(t *testing.T) {
	suite.Run(t, new(CourierHeldTestSuite))
}

func (s *CourierHeldTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &ResolveTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(heldSite), &site))
	game, err := status.NewGame(&status.GameInput{Site: site})
	s.Require().NoError(err)
	s.game = game
}

// hero is the test barbarian holding saved.
func (s *CourierHeldTestSuite) hero(saved ...status.Data) *character.Data {
	data := s.scenes.barbarian()
	data.Statuses = saved
	return data
}

func (s *CourierHeldTestSuite) resolve(machine Machine, game *status.Game, cast ...Participant) (*Output, error) {
	return Resolve(s.ctx, &Input{
		World:        s.scenes.world(),
		Participants: cast,
		Machine:      machine,
		Game:         game,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})
}

func (s *CourierHeldTestSuite) TestAHeldStatusSurvivesANoOpResolve() {
	out, err := s.resolve(&heldProbe{}, s.game, Participant{Character: s.hero(status.Data{ID: "blessed"})})
	s.Require().NoError(err)
	s.Empty(out.DirtyCharacters, "nothing changed, so nothing is written back")
}

func (s *CourierHeldTestSuite) TestAChangeIsWrittenBackOnSuccess() {
	helped := status.Data{ID: "helped", Have: map[string]int{"uses": 1}}
	out, err := s.resolve(&heldProbe{hear: status.Attack}, s.game,
		Participant{Character: s.hero(status.Data{ID: "blessed"}, helped)})
	s.Require().NoError(err)
	s.Require().Len(out.DirtyCharacters, 1)
	s.Equal([]status.Data{{ID: "blessed"}}, out.DirtyCharacters[0].Statuses, "helped ended emptied; blessed is kept")
}

func (s *CourierHeldTestSuite) TestAFailedCallWritesNothing() {
	helped := status.Data{ID: "helped", Have: map[string]int{"uses": 1}}
	out, err := s.resolve(&heldProbe{hear: status.Attack, fail: true}, s.game, Participant{Character: s.hero(helped)})
	s.Require().ErrorIs(err, errProbe)
	s.Nil(out, "a failed call hands back no sheets, so the change is dropped")
}

func (s *CourierHeldTestSuite) TestAStatusTheGameDoesNotHaveFailsTheLoad() {
	_, err := s.resolve(&heldProbe{}, s.game, Participant{Character: s.hero(status.Data{ID: "nope"})})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.ErrorContains(err, `"nope"`)
	s.ErrorContains(err, heroID)
}

func (s *CourierHeldTestSuite) TestNoGameIsRefusedWhenStatusesAreHeld() {
	_, err := s.resolve(&heldProbe{}, nil, Participant{Character: s.hero(status.Data{ID: "blessed"})})
	s.Require().ErrorIs(err, ErrNoGame)

	out, err := s.resolve(&heldProbe{legacy: true}, nil, Participant{Character: s.hero()})
	s.Require().NoError(err, "holding nothing needs no game")
	s.Empty(out.DirtyCharacters)
}

func (s *CourierHeldTestSuite) TestTheFlipGuardRefusesBothDirections() {
	legacy := s.hero()
	legacy.Conditions = []json.RawMessage{s.scenes.dodging()}
	_, err := s.resolve(&heldProbe{}, s.game, Participant{Character: legacy})
	s.Require().ErrorIs(err, ErrLegacyHeld)
	s.ErrorContains(err, heroID)
	s.ErrorContains(err, refs.Conditions.Dodging().String())

	_, err = s.resolve(&heldProbe{legacy: true}, s.game, Participant{Character: s.hero(status.Data{ID: "blessed"})})
	s.Require().ErrorIs(err, ErrStatusesUnheard)
	s.ErrorContains(err, heroID)
	s.ErrorContains(err, status.RefOf("blessed").String())
}
