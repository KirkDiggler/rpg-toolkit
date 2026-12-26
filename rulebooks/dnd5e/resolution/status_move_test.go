// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// heldSiteStatus is the castle's held, as a site author writes it: the
// holder cannot move.
const heldSiteStatus = `{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// blindReactor is a Sight that gives the ally no sight at all and everyone
// else the whole map: the ally sees nobody, and says so.
type blindReactor struct{}

func (blindReactor) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		out[id] = unlimitedSight
		if id == allyID {
			out[id] = 0
		}
	}
	return out, nil
}

// MoveStatusTestSuite is one step on the statuses path (courier plan R12):
// the hero steps from (2,1) to (5,1), out of the reach of the ally at
// (1,1); the cleric stands far off at (9,3), in nobody's reach. Everyone
// holds the free reaction, the opportunity attack.
type MoveStatusTestSuite struct {
	suite.Suite
	ctx    context.Context
	scenes *ResolveTestSuite
	game   *status.Game
	sight  encounter.Sight
}

func TestMoveStatusSuite(t *testing.T) { suite.Run(t, new(MoveStatusTestSuite)) }

func (s *MoveStatusTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &ResolveTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.game = status.RulebookGame()
	s.sight = everyoneSeesTheWholeMap{}
}

// member is the test barbarian as id, holding saved.
func (s *MoveStatusTestSuite) member(id string, saved ...status.Data) Participant {
	data := s.scenes.barbarian()
	data.ID = id
	data.Statuses = saved
	return Participant{Character: data}
}

// capabilities are the suite's, with its sight.
func (s *MoveStatusTestSuite) capabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
		Sight: s.sight, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
		Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
	}
}

// stepWorld is the room the step is taken in.
func (s *MoveStatusTestSuite) stepWorld() encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room-1", 0, 12, 6)}},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
			{ID: allyID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: courierClericID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 9, Y: 3}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	return enc.ToData()
}

// fighting is id holding the free reaction and what else it is given, with
// reactions reactions left this turn.
func (s *MoveStatusTestSuite) fighting(id string, reactions int, saved ...status.Data) Participant {
	p := s.member(id, append(status.FreeReactions(), saved...)...)
	p.Character.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: reactions, MovementRemaining: 30,
	}
	return p
}

// cast is the hero holding hero, the ally with one reaction, and the cleric.
func (s *MoveStatusTestSuite) cast(hero ...status.Data) []Participant {
	return []Participant{s.fighting(heroID, 1, hero...), s.fighting(allyID, 1), s.fighting(courierClericID, 1)}
}

// step is the hero's step, its reactors answered by reactions.
func (s *MoveStatusTestSuite) step(reactions ReactionAttacks) Machine {
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, MoverKind: "character",
		From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
		Reactions: reactions, Roller: dice.NewRoller(),
	})
	s.Require().NoError(err)
	return machine
}

// run resolves machine over cast in the step's room.
func (s *MoveStatusTestSuite) run(machine Machine, cast ...Participant) (*Output, error) {
	s.Empty(unknownHeld(s.game, cast, nil), "a scene holds an id the game does not have")
	out, err := Resolve(s.ctx, &Input{
		World: s.stepWorld(), Participants: cast, Machine: machine, Game: s.game, Capabilities: s.capabilities(),
	})
	if err == nil {
		s.Empty(unrecordable(out), "encounter would refuse to record what the step handed back")
	}
	return out, err
}

// moved is out's movement outcome.
func (s *MoveStatusTestSuite) moved(out *Output) MovementOutcome {
	moved, ok := out.Outcome.(MovementOutcome)
	s.Require().True(ok, "a step reports a movement outcome, not %T", out.Outcome)
	return moved
}

// TestLeavingReachOffersTheOpportunityAttack: the ally's opportunity attack
// is offered as the hero leaves its reach; the chooser takes it, the
// reaction is paid, and the swing runs inside the step as an opportunity
// attack. The cleric, never in reach, is not asked.
func (s *MoveStatusTestSuite) TestLeavingReachOffersTheOpportunityAttack() {
	swings := &everyoneSwings{}
	out, err := s.run(s.step(swings), s.cast()...)
	s.Require().NoError(err)

	moved := s.moved(out)
	s.Equal([]string{allyID}, swings.asked, "only the creature whose reach is left is asked")
	s.Require().Len(moved.Reactions, 1)
	got := moved.Reactions[0]
	s.Equal(allyID, got.ReactorID)
	s.Equal(heroID, got.Against)
	s.Equal(status.RefOf("opportunity_attack").String(), got.StatusRef)
	s.Equal("Opportunity Attack", got.StatusName)
	s.Equal(allyID, got.Struck.AttackerID, "the strike ran")
	s.Equal(heroID, got.Struck.TargetID)
	s.Positive(got.Struck.Total)
	s.Equal(0, reactionsOf(out, allyID), "the reaction is the offer's cost, paid on the yes")
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To, "the step lands")
	s.False(moved.OAPrevented)
}

// TestNoReactionLeftMeansNoOffer: a reactor that cannot pay is asked
// nothing (law 10), and nothing fires.
func (s *MoveStatusTestSuite) TestNoReactionLeftMeansNoOffer() {
	swings := &everyoneSwings{}
	cast := s.cast()
	cast[1] = s.fighting(allyID, 0)
	out, err := s.run(s.step(swings), cast...)
	s.Require().NoError(err)

	s.Empty(swings.asked, "an offer that cannot be paid is put to nobody")
	s.Empty(s.moved(out).Reactions)
}

// TestDisengagingProvokesNothing: the hero answers leaving_reach with a
// Stop, so the ally hears nothing, is asked nothing and keeps its reaction.
func (s *MoveStatusTestSuite) TestDisengagingProvokesNothing() {
	swings := &everyoneSwings{}
	out, err := s.run(s.step(swings), s.cast(status.Data{ID: "disengaging"})...)
	s.Require().NoError(err)

	moved := s.moved(out)
	s.Empty(swings.asked)
	s.Empty(moved.Reactions)
	s.True(moved.OAPrevented, "disengaging suppressed the opportunity attack")
	s.Equal(-1, reactionsOf(out, allyID), "the ally's sheet was not touched")
}

// TestAChooserSayingNoKeepsTheReaction: the offer is put, the chooser
// declines, nothing swings and nothing is paid.
func (s *MoveStatusTestSuite) TestAChooserSayingNoKeepsTheReaction() {
	nobody := &nobodySwings{}
	out, err := s.run(s.step(nobody), s.cast()...)
	s.Require().NoError(err)

	s.Equal([]string{allyID}, nobody.asked, "the offer was put")
	s.Empty(s.moved(out).Reactions)
	s.Equal(-1, reactionsOf(out, allyID), "a no costs nothing")
}

// TestAnUnseenMoverIsNotOffered: the ally sees nobody, so its opportunity
// attack does not apply and is offered to nobody.
func (s *MoveStatusTestSuite) TestAnUnseenMoverIsNotOffered() {
	s.sight = blindReactor{}
	swings := &everyoneSwings{}
	out, err := s.run(s.step(swings), s.cast()...)
	s.Require().NoError(err)

	s.Empty(swings.asked)
	s.Empty(s.moved(out).Reactions)
}

// TestAnUnknownSightOffersNothing: with no sight known the ally's
// opportunity attack depends on seen; an unknown sight is not guessed, so
// it is offered nothing and the step goes on.
func (s *MoveStatusTestSuite) TestAnUnknownSightOffersNothing() {
	s.sight = failingSight{}
	swings := &everyoneSwings{}
	out, err := s.run(s.step(swings), s.cast()...)
	s.Require().NoError(err)

	s.Empty(swings.asked)
	s.Empty(s.moved(out).Reactions)
	s.Equal(spatial.Position{X: 5, Y: 1}, s.moved(out).To)
}

// TestAProneMoverStepsAndProvokes: prone says nothing about movement (its
// godoc: crawling and standing for half the movement are not built), so a
// prone hero's step is neither refused nor shortened, and it provokes.
func (s *MoveStatusTestSuite) TestAProneMoverStepsAndProvokes() {
	swings := &everyoneSwings{}
	out, err := s.run(s.step(swings), s.cast(status.Data{ID: "prone"})...)
	s.Require().NoError(err)

	moved := s.moved(out)
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To)
	s.Len(moved.Reactions, 1)
}

// TestNimbleEscapeIsAMarkOnly: nimble escape alone changes nothing about a
// step; it is the disengaging it lets a goblin take that provokes nothing.
func (s *MoveStatusTestSuite) TestNimbleEscapeIsAMarkOnly() {
	out, err := s.run(s.step(&everyoneSwings{}), s.cast(status.Data{ID: "nimble_escape"})...)
	s.Require().NoError(err)
	s.Len(s.moved(out).Reactions, 1, "the mark alone provokes as any step does")

	swings := &everyoneSwings{}
	out, err = s.run(s.step(swings), s.cast(status.Data{ID: "nimble_escape"}, status.Data{ID: "disengaging"})...)
	s.Require().NoError(err)
	s.Empty(swings.asked)
	s.Empty(s.moved(out).Reactions)
}

// heldGame is the suite's game with the castle's held, compiled as a site
// writes it.
func (s *MoveStatusTestSuite) heldGame() *status.Game {
	compiled, err := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(heldSiteStatus)})
	s.Require().NoError(err)
	game, err := shapesGame(compiled.Statuses, nil)
	s.Require().NoError(err)
	return game
}

// TestACannotMoveStatusRefusesTheStepByName: the site's held says the hero
// cannot move, so the hero's own step is refused, naming held, and nothing
// is offered.
func (s *MoveStatusTestSuite) TestACannotMoveStatusRefusesTheStepByName() {
	s.game = s.heldGame()
	swings := &everyoneSwings{}
	out, err := s.run(s.step(swings), s.cast(status.Data{ID: "held"})...)
	s.Require().ErrorIs(err, ErrCannotMove)
	s.ErrorContains(err, "held")
	s.Nil(out)
	s.Empty(swings.asked)
}

// TestAForcedStepIsNotRefusedAndProvokesNothing: held stops the hero's own
// movement, not a step something forces on it; and a forced step provokes
// nothing.
func (s *MoveStatusTestSuite) TestAForcedStepIsNotRefusedAndProvokesNothing() {
	s.game = s.heldGame()
	swings := &everyoneSwings{}
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
		Reactions: swings, Roller: dice.NewRoller(), ForcedBy: &core.Ref{Module: "dnd5e", Type: "spells", ID: "thunderwave"},
	})
	s.Require().NoError(err)
	out, err := s.run(machine, s.cast(status.Data{ID: "held"})...)
	s.Require().NoError(err)

	moved := s.moved(out)
	s.Empty(swings.asked)
	s.True(moved.OAPrevented)
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To)
}

// TestStandingUpEndsProne: the hero stands; prone hears stood_up and ends
// with its reason, and the sheet no longer holds it.
func (s *MoveStatusTestSuite) TestStandingUpEndsProne() {
	machine, err := NewStandUp(&StandUpInput{Member: heroID})
	s.Require().NoError(err)
	out, err := s.run(machine, s.cast(status.Data{ID: "prone"})...)
	s.Require().NoError(err)

	s.Equal(StandUpOutcome{Member: heroID}, out.Outcome)
	s.Require().Len(out.Ended, 1)
	s.Equal(encounter.MemberID(heroID), out.Ended[0].Address.MemberID)
	s.Equal(status.RefOf("prone").String(), out.Ended[0].Address.StatusRef)
	s.Equal(string(status.ReasonStoodUp), out.Ended[0].Reason)
	for _, ch := range out.DirtyCharacters {
		if ch.ID == heroID {
			_, still := status.Find(ch.Statuses, "prone")
			s.False(still, "prone is gone from the sheet")
		}
	}
}

// TestStandingUpRefusesAStranger: only a participant stands.
func (s *MoveStatusTestSuite) TestStandingUpRefusesAStranger() {
	machine, err := NewStandUp(&StandUpInput{Member: "nobody"})
	s.Require().NoError(err)
	_, err = s.run(machine, s.cast()...)
	s.Require().ErrorIs(err, ErrBadParticipant)

	_, err = NewStandUp(&StandUpInput{})
	s.Require().ErrorIs(err, ErrBadMovement)
}

// TestAnAskedOpportunityPausesTheStepAndResumes: a reactor whose answer is
// to be asked pauses the step as an opportunity in the world before it,
// paying nothing; taken, the reaction is paid, the swing runs and the step
// lands; declined, the step lands and nothing is paid.
// TestAnOpportunityAttacksReactionCarriesItsOrigin: the ally's
// opportunity attack, recorded as given by its class, is offered with that
// origin, and the reaction the step reports carries the same origin beside
// the status's ref: the same fact on the offer and on the swing. One with
// no origin recorded reports the zero Origin. Catches: the reaction left
// without the origin its offer had.
func (s *MoveStatusTestSuite) TestAnOpportunityAttacksReactionCarriesItsOrigin() {
	class := status.OriginOfRef(&core.Ref{Module: refs.Module, Type: refs.TypeClasses, ID: "fighter"})
	ally := s.fighting(allyID, 1)
	ally.Character.Statuses = []status.Data{{ID: "opportunity_attack", With: from(class)}}

	asked, err := s.run(s.step(askEveryone{}), s.fighting(heroID, 1), ally, s.fighting(courierClericID, 1))
	s.Require().NoError(err)
	s.Require().Len(s.moved(asked).Asked, 1)
	s.Equal(class, s.moved(asked).Asked[0].Ask.Offer.Origin, "the offer carries it")

	out, err := s.run(s.step(&everyoneSwings{}), s.fighting(heroID, 1), ally, s.fighting(courierClericID, 1))
	s.Require().NoError(err)
	s.Require().Len(s.moved(out).Reactions, 1)
	got := s.moved(out).Reactions[0]
	s.Equal(status.RefOf("opportunity_attack").String(), got.StatusRef)
	s.Equal(class, got.Origin, "and so does the swing")

	out, err = s.run(s.step(&everyoneSwings{}), s.cast()...)
	s.Require().NoError(err)
	s.Require().Len(s.moved(out).Reactions, 1)
	s.True(s.moved(out).Reactions[0].Origin.IsZero(), "a free reaction records no origin")
}

func (s *MoveStatusTestSuite) TestAnAskedOpportunityPausesTheStepAndResumes() {
	out, err := s.run(s.step(askEveryone{}), s.cast()...)
	s.Require().NoError(err)
	moved := s.moved(out)
	s.Require().Len(moved.Asked, 1)
	asked := moved.Asked[0]
	s.Equal(PauseOpportunity, asked.Kind)
	s.Equal(allyID, asked.Ask.Audience)
	s.Equal(*status.RefOf("opportunity_attack"), asked.Ask.Offer.Ref)
	s.Equal(spatial.Position{}, moved.To, "an ask stops the step")
	s.Equal(-1, reactionsOf(out, allyID), "asking costs nothing")

	taken, err := Resume(&ResumeInput{Pause: asked, Answer: Take(""), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	out, err = s.run(taken, s.cast()...)
	s.Require().NoError(err)
	moved = s.moved(out)
	s.Require().Len(moved.Reactions, 1)
	s.Equal(allyID, moved.Reactions[0].ReactorID)
	s.Equal(0, reactionsOf(out, allyID), "the yes is paid")
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To)

	declined, err := Resume(&ResumeInput{Pause: asked, Answer: Decline(), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	out, err = s.run(declined, s.cast()...)
	s.Require().NoError(err)
	moved = s.moved(out)
	s.Empty(moved.Reactions)
	s.Equal(-1, reactionsOf(out, allyID))
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To)
}

// TestAStepThatStaysInReachProvokesNothing: the hero steps from beside the
// ally to another cell beside it; its reach is not left.
func (s *MoveStatusTestSuite) TestAStepThatStaysInReachProvokesNothing() {
	swings := &everyoneSwings{}
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 1, Y: 2},
		Reactions: swings, Roller: dice.NewRoller(),
	})
	s.Require().NoError(err)
	out, err := s.run(machine, s.cast()...)
	s.Require().NoError(err)

	s.Empty(swings.asked)
	s.Empty(s.moved(out).Reactions)
}

// TestADownedReactorTakesNoOpportunityAttack: a reactor at 0 hit points
// hears nothing and is asked nothing.
func (s *MoveStatusTestSuite) TestADownedReactorTakesNoOpportunityAttack() {
	swings := &everyoneSwings{}
	cast := s.cast()
	cast[1].Character.HitPoints = 0
	out, err := s.run(s.step(swings), cast...)
	s.Require().NoError(err)

	s.Empty(swings.asked)
	s.Empty(s.moved(out).Reactions)
}
