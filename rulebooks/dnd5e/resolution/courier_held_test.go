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
	// The rulebook's blessed hears every attack and save and lasts to a
	// rest; its helped is spent by the next attack.
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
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
	s.Empty(unknownHeld(game, cast, nil), "a scene holds an id the game does not have")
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
	helped := status.Data{ID: "helped", With: map[string]any{status.GiverHole: allyID}}
	out, err := s.resolve(&heldProbe{hear: status.Attack}, s.game,
		Participant{Character: s.hero(status.Data{ID: "blessed"}, helped)})
	s.Require().NoError(err)
	s.Require().Len(out.DirtyCharacters, 1)
	s.Equal([]status.Data{{ID: "blessed"}}, out.DirtyCharacters[0].Statuses, "the attack spent helped; blessed is kept")
}

func (s *CourierHeldTestSuite) TestAFailedCallWritesNothing() {
	helped := status.Data{ID: "helped", With: map[string]any{status.GiverHole: allyID}}
	out, err := s.resolve(&heldProbe{hear: status.Attack, fail: true}, s.game, Participant{Character: s.hero(helped)})
	s.Require().ErrorIs(err, errProbe)
	s.Nil(out, "a failed call hands back no sheets, so the change is dropped")
}

// TestAStatusTheGameDoesNotHaveLoadsInert: an id nobody has loads inert
// (gone) and the call goes on, the status carried as saved; a rulebook
// status that no longer fits what it was saved with still fails the load,
// naming the holder and the status.
func (s *CourierHeldTestSuite) TestAStatusTheGameDoesNotHaveLoadsInert() {
	out, err := s.resolve(&heldProbe{}, s.game, Participant{Character: s.hero(status.Data{ID: "nope"})})
	s.Require().NoError(err)
	s.Empty(out.DirtyCharacters, "the inert status is carried as saved")

	_, err = s.resolve(&heldProbe{}, s.game, Participant{Character: s.hero(misfitBlessed)})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.ErrorContains(err, `"blessed"`)
	s.ErrorContains(err, heroID)
}

func (s *CourierHeldTestSuite) TestNoGameIsRefusedWhenStatusesAreHeld() {
	_, err := s.resolve(&heldProbe{}, nil, Participant{Character: s.hero(status.Data{ID: "blessed"})})
	s.Require().ErrorIs(err, ErrNoGame)

	out, err := s.resolve(&heldProbe{legacy: true}, nil, Participant{Character: s.hero()})
	s.Require().NoError(err, "holding nothing needs no game")
	s.Empty(out.DirtyCharacters)
}

// TestTheGuardRefusesOnlyAStatusesDoorWithNoCourier is the interim guard: a
// door that reads only statuses is refused on a legacy call, naming the
// condition that put it there; a legacy door over held statuses runs, and
// the statuses are carried untouched. The rest returns at R13.
func (s *CourierHeldTestSuite) TestTheGuardRefusesOnlyAStatusesDoorWithNoCourier() {
	legacy := s.hero()
	legacy.Conditions = []json.RawMessage{s.scenes.dodging()}
	_, err := s.resolve(&heldProbe{}, s.game, Participant{Character: legacy})
	s.Require().ErrorIs(err, ErrLegacyHeld)
	s.ErrorContains(err, heroID)
	s.ErrorContains(err, refs.Conditions.Dodging().String())

	out, err := s.resolve(&heldProbe{legacy: true}, s.game, Participant{Character: s.hero(status.Data{ID: "blessed"})})
	s.Require().NoError(err, "a legacy door over held statuses is no refusal until R13")
	s.Empty(out.DirtyCharacters, "and nothing it carried was written")
}
