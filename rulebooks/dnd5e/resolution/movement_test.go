// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// everyoneSwings answers with one attack for anybody who asks.
type everyoneSwings struct{ asked []string }

func (e *everyoneSwings) AttackFor(reactorID string) (combatActions.Definition, ReactionAnswer) {
	e.asked = append(e.asked, reactorID)
	return validMeleeDefinition(), ReactionSwing
}

// nobodySwings is the empty-handed caster: it answers, and the answer is no.
type nobodySwings struct{ asked []string }

func (n *nobodySwings) AttackFor(reactorID string) (combatActions.Definition, ReactionAnswer) {
	n.asked = append(n.asked, reactorID)
	return combatActions.Definition{}, ReactionNone
}

// reactorReactions is how many reactions a reactor in these scenes holds:
// TWO, so a bill that charged twice reads differently from one that charged
// once, and every billing assertion says how much was spent.
const reactorReactions = 2

// reactorSheet is a probe in a fight, holding the free reactions as statuses
// and with reactions on its meter for the door to bill.
func reactorSheet(_ testing.TB, id string) *character.Data {
	sheet := probeSheet(id)
	sheet.Statuses = append(sheet.Statuses, status.FreeReactions()...)
	sheet.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: reactorReactions,
	}
	return sheet
}

// reactionsLeft reads a character's reaction meter off the sheets an output
// handed back; a sheet that came back clean was never billed.
func reactionsLeft(out *Output, id string) int {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == id && sheet.ActionEconomy != nil {
			return sheet.ActionEconomy.ReactionsRemaining
		}
	}
	return reactorReactions
}

type MovementTestSuite struct {
	suite.Suite
	ctx context.Context
}

func TestMovementSuite(t *testing.T) { suite.Run(t, new(MovementTestSuite)) }

func (s *MovementTestSuite) SetupTest() { s.ctx = context.Background() }

func (s *MovementTestSuite) world() encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}},
			{ID: "alice", Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 1}},
			{ID: "zara", Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	return enc.ToData()
}

// runStep drives one movement interaction on a bus the test holds, so it can
// subscribe the way a condition would.
//
// reactors are the members in a fight: each gets one reaction to spend, which
// is also what lets the real opportunity attack condition offer them a swing.
// Everybody else carries no economy and so is never offered one.
func (s *MovementTestSuite) runStep(
	in *MovementInput, listen func(context.Context, events.EventBus), reactors ...string,
) (*Output, error) {
	machine, err := NewMovement(in)
	s.Require().NoError(err)

	return s.runMachine(machine, listen, reactors...)
}

// runMachine is [MovementTestSuite.runStep] over a machine already built — a
// resumed one, say — in the same world and cast.
func (s *MovementTestSuite) runMachine(
	machine Machine, listen func(context.Context, events.EventBus), reactors ...string,
) (*Output, error) {
	bus := events.NewEventBus()
	if listen != nil {
		listen(s.ctx, bus)
	}

	return resolveOn(s.ctx, s.input(machine, reactors...), newSurface(bus))
}

// input is the one interaction these scenes run: the suite's world as data,
// its four probes, and machine. reactors hold a reaction each.
func (s *MovementTestSuite) input(machine Machine, reactors ...string) *Input {
	return &Input{Game: rulebookGame(),
		World: s.world(),
		Participants: func() []Participant {
			fighting := map[string]bool{}
			for _, id := range reactors {
				fighting[id] = true
			}
			cast := make([]Participant, 0, 4)
			for _, id := range []string{heroID, wolfID, "alice", "zara"} {
				sheet := probeSheet(id)
				if fighting[id] {
					sheet = reactorSheet(s.T(), id)
				}
				cast = append(cast, Participant{Character: sheet})
			}
			return cast
		}(),
		Machine: machine,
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
	}
}

func (s *MovementTestSuite) stepInput() *MovementInput {
	return &MovementInput{
		Mover: wolfID, MoverKind: "monster",
		From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
		Reactions: &everyoneSwings{}, Roller: dice.NewRoller(),
	}
}

// subscribeMovement attaches a MovementChain subscriber that mutates nothing,
// which is how a condition that only WATCHES a step behaves.
func watchSteps(seen *[]dnd5eEvents.MovementChainEvent) func(context.Context, events.EventBus) {
	return func(ctx context.Context, bus events.EventBus) {
		_, _ = dnd5eEvents.MovementChain.On(bus).SubscribeWithChain(ctx,
			func(_ context.Context, e *dnd5eEvents.MovementChainEvent,
				c chain.Chain[*dnd5eEvents.MovementChainEvent],
			) (chain.Chain[*dnd5eEvents.MovementChainEvent], error) {
				*seen = append(*seen, *e)
				return c, nil
			})
	}
}

// TestAnOpportunityOfferCarriesItsProse: the asked opportunity attack's offer
// carries the offering condition's own authored detail, read through the
// registry, so a host shows what taking it does without a second table.
func (s *MovementTestSuite) TestAnOpportunityOfferCarriesItsProse() {
	display, ok := conditions.DisplayFor(*refs.Conditions.OpportunityAttack())
	s.Require().True(ok, "precondition: the opportunity attack is registered")
	s.Require().NotEmpty(display.Detail, "precondition: it authors prose to carry")

	moved := s.askedStep().Outcome.(MovementOutcome)
	s.Require().Len(moved.Asked, 2, "precondition: both players were asked")
	for _, asked := range moved.Asked {
		s.Require().Equal(PauseOpportunity, asked.Kind)
		s.Equal(display.Detail, asked.Ask.Offer.Description)
	}
}

// triggerFrom publishes a reaction trigger during the fold, which is exactly
// what OpportunityAttackCondition does when its predicate matches. It stands
// in for the condition where a scene needs a trigger from a member who is in
// no fight (no economy, so the real condition stays silent): the tests that
// decide whether to swing and never bill.
func triggerFrom(reactor, mover string) func(context.Context, events.EventBus) {
	return func(ctx context.Context, bus events.EventBus) {
		_, _ = dnd5eEvents.MovementChain.On(bus).SubscribeWithChain(ctx,
			func(inner context.Context, e *dnd5eEvents.MovementChainEvent,
				c chain.Chain[*dnd5eEvents.MovementChainEvent],
			) (chain.Chain[*dnd5eEvents.MovementChainEvent], error) {
				err := dnd5eEvents.ReactionTriggerTopic.On(bus).Publish(inner,
					dnd5eEvents.ReactionTriggerEvent{
						ReactorID:    reactor,
						ConditionRef: refs.Conditions.OpportunityAttack().String(),
						TriggerKind:  dnd5eEvents.TriggerKindMovementOA,
						SourceEntity: mover,
						Payload:      *e,
					})
				return c, err
			})
	}
}

// THE ALLY CASE, and the bug this ruling exists to fix. A reactor the caller
// declines to swing for — an ally the mover is not hostile to, an unarmed
// caster — is never billed, so a friend walking past a fighter no longer costs
// the fighter their reaction.
func (s *MovementTestSuite) TestARefusedReactorIsNeverBilled() {
	empty := &nobodySwings{}
	in := s.stepInput()
	in.Reactions = empty

	out, err := s.runStep(in, nil, heroID)
	s.Require().NoError(err)

	s.Require().Equal([]string{heroID}, empty.asked, "the capability was asked and said no")
	s.Empty(out.Outcome.(MovementOutcome).Reactions)
	s.Equal(reactorReactions, reactionsLeft(out, heroID), "a reaction the capability refused costs its reactor nothing")
}

// Two reactors, two bills, each off its own reactor's meter. A bill that did
// not name its payer would spend the wrong member's reaction.
func (s *MovementTestSuite) TestEachReactorIsBilledForTheirOwnSwing() {
	out, err := s.runStep(s.stepInput(), nil, "zara", "alice")
	s.Require().NoError(err)

	s.Equal(reactorReactions-1, reactionsLeft(out, "alice"))
	s.Equal(reactorReactions-1, reactionsLeft(out, "zara"))
	s.Equal(reactorReactions, reactionsLeft(out, heroID), "nobody else's meter moves")
}

// preventOA adds the chain stage Disengaging adds: opportunity attacks against
// mover are suppressed for this step.
func preventOA(mover string) func(context.Context, events.EventBus) {
	return func(ctx context.Context, bus events.EventBus) {
		_, _ = dnd5eEvents.MovementChain.On(bus).SubscribeWithChain(ctx,
			func(_ context.Context, _ *dnd5eEvents.MovementChainEvent,
				c chain.Chain[*dnd5eEvents.MovementChainEvent],
			) (chain.Chain[*dnd5eEvents.MovementChainEvent], error) {
				err := c.Add(combat.StageConditions, "test_disengage",
					func(_ context.Context, e *dnd5eEvents.MovementChainEvent) (*dnd5eEvents.MovementChainEvent, error) {
						e.OAPreventionSources = append(e.OAPreventionSources,
							dnd5eEvents.MovementModifierSource{
								Name: "Test Disengage", SourceType: "condition", EntityID: mover,
							})
						return e, nil
					})
				return c, err
			})
	}
}

// Identical inputs must produce identical stories (C8), so two reactors to one
// step are answered in a fixed order rather than in subscriber order.
func (s *MovementTestSuite) TestTwoReactorsAreAnsweredInADeterministicOrder() {
	swings := &everyoneSwings{}
	in := s.stepInput()
	in.Reactions = swings

	// Named deliberately in reverse-alphabetical order.
	out, err := s.runStep(in, nil, "zara", "alice")
	s.Require().NoError(err)

	moved := out.Outcome.(MovementOutcome)
	s.Require().Len(moved.Reactions, 2)
	s.Equal("alice", moved.Reactions[0].ReactorID)
	s.Equal("zara", moved.Reactions[1].ReactorID)
}

// Wiring being wrong is refused at the door, before the world is loaded — and a
// movement with no way to resolve a reaction is wiring being wrong, not a free
// movement. Accepting one would publish triggers and drop them, which looks
// exactly like an opportunity attack that never fired.
func (s *MovementTestSuite) TestMalformedMovementsAreRefusedAtTheDoor() {
	here := spatial.Position{X: 2, Y: 1}
	there := spatial.Position{X: 5, Y: 1}

	cases := map[string]*MovementInput{
		"no input at all": nil,
		"no mover": {
			From: here, To: there, Reactions: &everyoneSwings{}, Roller: dice.NewRoller(),
		},
		"a step that goes nowhere": {
			Mover: wolfID, From: here, To: here,
			Reactions: &everyoneSwings{}, Roller: dice.NewRoller(),
		},
		"no way to resolve a reaction": {
			Mover: wolfID, From: here, To: there, Roller: dice.NewRoller(),
		},
		"no roller": {
			Mover: wolfID, From: here, To: there, Reactions: &everyoneSwings{},
		},
	}

	for name, in := range cases {
		s.Run(name, func() {
			machine, err := NewMovement(in)
			s.Require().Error(err)
			s.Nil(machine, "a refused movement hands back no machine to drive")
		})
	}
}

// A machine constructed from a reused input must keep announcing the step it
// was built for, the same guarantee NewActivation makes about its ref.
func (s *MovementTestSuite) TestTheStepIsCopiedNotBorrowed() {
	in := s.stepInput()
	machine, err := NewMovement(in)
	s.Require().NoError(err)

	in.To = spatial.Position{X: 9, Y: 9}

	step, err := machine.Start(s.ctx, nil)
	s.Require().NoError(err)
	s.Contains(step.(Gather).Name(), "to (5,1)",
		"changing the caller's struct must not change what this machine announces")
}

// preventionSourceFor finds the prevention source raised by one ref, or nil.
// By membership rather than by index: what matters is that the cause is in
// there, not that it is the only thing in there — a disengaging creature that
// is then shoved has two, and both are true.
func preventionSourceFor(
	sources []dnd5eEvents.MovementModifierSource, ref *core.Ref,
) *dnd5eEvents.MovementModifierSource {
	for i, source := range sources {
		if source.SourceRef != nil && source.SourceRef.String() == ref.String() {
			return &sources[i]
		}
	}

	return nil
}

// unregisteredRef is a condition ref the registry does not recognize.
const unregisteredRef = "dnd5e:conditions:nonsense"

// strangerCondition is a held condition whose ref the registry does not know.
type strangerCondition struct{}

func (strangerCondition) Ref() *core.Ref {
	ref, _ := core.ParseString(unregisteredRef)
	return ref
}
func (strangerCondition) IsApplied() bool                               { return true }
func (strangerCondition) Apply(context.Context, events.EventBus) error  { return nil }
func (strangerCondition) Remove(context.Context, events.EventBus) error { return nil }
func (strangerCondition) ToJSON() (json.RawMessage, error)              { return json.RawMessage(`{}`), nil }

// removalsOn counts the removal facts published on a bus.
func removalsOn(t *testing.T, bus events.EventBus) *int {
	t.Helper()
	count := 0
	_, err := dnd5eEvents.ConditionRemovedTopic.On(bus).Subscribe(context.Background(),
		func(context.Context, dnd5eEvents.ConditionRemovedEvent) error {
			count++
			return nil
		})
	require.NoError(t, err)

	return &count
}

// A reaction's step is named for the condition that allowed it; a ref the
// registry does not know refuses before any charge, rather than printing the ref.
func TestAReactionByAnUnknownConditionIsRefusedBeforeItIsPaid(t *testing.T) {
	m := &movementMachine{}
	_, err := m.pay(0, dnd5eEvents.ReactionTriggerEvent{ReactorID: wolfID, ConditionRef: unregisteredRef},
		combatActions.Definition{})
	require.ErrorIs(t, err, conditions.ErrUnknownCondition)

	step, err := m.pay(0, dnd5eEvents.ReactionTriggerEvent{
		ReactorID: wolfID, ConditionRef: refs.Conditions.OpportunityAttack().String(),
	}, combatActions.Definition{})
	require.NoError(t, err)
	display, ok := conditions.DisplayFor(*refs.Conditions.OpportunityAttack())
	require.True(t, ok)
	require.Equal(t, wolfID+" takes "+display.Name, step.name)
}

// A concentration owner that cannot be named ends nothing: the error comes
// before the fact, and the continuation never runs.
func TestAnOwnerRemovalByAnUnknownConditionPublishesNothing(t *testing.T) {
	bus := events.NewEventBus()
	removals := removalsOn(t, bus)
	called := false
	step := publishRemoval(nil, &ConditionRemoval{
		Owner:  dnd5eEvents.ConditionAddress{MemberID: heroID, ConditionRef: unregisteredRef},
		Reason: "ended",
	}, func(ImposedEffect) (Step, error) { called = true; return Done{}, nil })

	_, err := step.run(context.Background(), bus)

	require.ErrorIs(t, err, conditions.ErrUnknownCondition)
	require.Zero(t, *removals, "no fact went out")
	require.False(t, called)
}

// A replacement of a held condition nobody can name refuses before it
// publishes the removal.
func TestReplacingAnUnknownConditionPublishesNothing(t *testing.T) {
	bus := events.NewEventBus()
	wolf, err := monster.LoadFromData(context.Background(), monsters.NewWolf(wolfID).ToData(), bus)
	require.NoError(t, err)
	require.NoError(t, wolf.AddCondition(strangerCondition{}))
	cast := &Participants{monsters: map[string]*monster.Monster{wolfID: wolf}, order: []string{wolfID}}
	removals := removalsOn(t, bus)

	_, err = replaceSameAddress(context.Background(), bus, cast, wolfID,
		dnd5eEvents.ConditionAddress{MemberID: wolfID, ConditionRef: unregisteredRef})

	require.ErrorIs(t, err, conditions.ErrUnknownCondition)
	require.Zero(t, *removals, "no fact went out")
}
