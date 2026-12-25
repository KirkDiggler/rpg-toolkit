// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// heroStepsPastWolf announces the hero stepping out of the wolf's reach, in
// the action world, with the wolf's own opportunity attack attached for real.
func heroStepsPastWolf(
	t *testing.T, hero *character.Data, wolf *monster.Data, machine Machine,
	listen ...func(context.Context, events.EventBus),
) (*Output, error) {
	t.Helper()
	if len(twinHeld(wolf.Statuses, "opportunity_attack")) == 0 {
		wolf.Statuses = append(wolf.Statuses, status.FreeReactions()...)
	}
	bus := events.NewEventBus()
	for _, l := range listen {
		l(context.Background(), bus)
	}
	return resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: wolf}, {Character: hero}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Driver: passDriver{},
			Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(bus))
}

// heroStep is the hero's step out of the wolf's reach, swung at by anybody
// the capability lets swing.
func heroStep(t *testing.T, reactions ReactionAttacks, roller dice.Roller) Machine {
	t.Helper()
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, MoverKind: "character",
		From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
		Reactions: reactions, Roller: roller,
	})
	require.NoError(t, err)
	return machine
}

// dirtyMonster is the wolf as the output handed it back to be saved.
func dirtyMonster(t *testing.T, out *Output, id string) *monster.Data {
	t.Helper()
	for _, data := range out.DirtyMonsters {
		if data.ID == id {
			return data
		}
	}
	require.Failf(t, "no dirty monster", "%q did not come back to be saved", id)
	return nil
}

// TestAMonstersOpportunityAttackSpendsItsReactionAtTheDoor: the wolf swings
// at a hero leaving its reach, and the door charges its one reaction through
// Monster.SpendReaction — exactly once, or the second charge would have failed
// the walk.
func TestAMonstersOpportunityAttackSpendsItsReactionAtTheDoor(t *testing.T) {
	out, err := heroStepsPastWolf(t, actionHero(), monsters.NewWolf(wolfID).ToData(),
		heroStep(t, &everyoneSwings{}, &actionRoller{singles: []int{15}, damage: [][]int{{3}}}))
	require.NoError(t, err)
	moved := out.Outcome.(MovementOutcome)
	require.Len(t, moved.Reactions, 1, "the wolf swung")
	require.Equal(t, wolfID, moved.Reactions[0].ReactorID)

	spent := dirtyMonster(t, out, wolfID)
	require.Zero(t, spent.SlotsLeft(coreCombat.ActionReaction), "the meter is on the monster's own sheet")
	reloaded, err := monster.LoadFromData(context.Background(), spent, events.NewEventBus())
	require.NoError(t, err)
	require.False(t, reloaded.CanReact())
}

// wrathMover is the hero holding Wrath of the Storm, stepping away from the
// wolf: the wolf's opportunity attack lands and the hero reacts to the hit.
func wrathMover(t *testing.T) *character.Data {
	t.Helper()
	return wrathHero(t)
}

// TestADrivenReactorWhoCannotPayDoesNotReact: a monster whose reaction was
// spent between its trigger and its swing is passed over rather than vetoing
// the step. Nothing rolls, nothing is told, and the step settles. The trigger
// is stood in for, because the real condition does not offer a spent reactor
// a swing at all.
func TestADrivenReactorWhoCannotPayDoesNotReact(t *testing.T) {
	cast, wolf := monsterCast(t)
	require.NoError(t, payAtTheDoor(context.Background(), reactionCost(wolfID, ""), cast))
	roller := &actionRoller{}
	out, err := heroStepsPastWolf(t, actionHero(), wolf.ToData(), heroStep(t, &everyoneSwings{}, roller),
		triggerFrom(wolfID, heroID))
	require.NoError(t, err, "an unpayable driven reactor is a reaction that did not happen")
	moved := out.Outcome.(MovementOutcome)
	require.Empty(t, moved.Reactions)
	require.Zero(t, roller.calls, "the charge comes before any dice")
	require.Equal(t, spatial.Position{X: 5, Y: 1}, moved.To, "the step settles")
}

// postHitOnce subscribes a post-hit reaction for the target of the FIRST hit
// on this bus, and none after: one window, so the scene pauses exactly once.
func postHitOnce(t *testing.T, bus events.EventBus) {
	t.Helper()
	offered := false
	_, err := dnd5eEvents.PostHitChain.On(bus).SubscribeWithChain(context.Background(),
		func(_ context.Context, e *dnd5eEvents.PostHitEvent,
			c chain.Chain[*dnd5eEvents.PostHitEvent],
		) (chain.Chain[*dnd5eEvents.PostHitEvent], error) {
			if offered {
				return c, nil
			}
			offered = true
			e.Offers = append(e.Offers, dnd5eEvents.PostHitOffer{
				ReactorID: e.TargetID, Ref: *refs.Conditions.Dodging(), Name: "a test reaction",
				Options: []dnd5eEvents.PostHitOption{{
					ID: "zap", Label: "Zap", Ability: abilities.DEX, DC: 10, Dice: "1d4", DamageType: damage.Lightning,
				}},
			})
			return c, nil
		})
	require.NoError(t, err)
}

// pausedMultiattack is a two-swing multiattack whose first swing hits a
// concentrating caster holding Fog Cloud, who fails the check, and then poses
// a post-hit reaction.
func (s *ConcentrationTestSuite) pausedMultiattack() *Output {
	hold := fixtureHold(s.T(), holdFixtureInput{Member: heroID, Source: refs.Spells.FogCloud(), Name: "Fog Cloud", Turns: 600})
	holdJSON, err := hold.ToJSON()
	s.Require().NoError(err)

	world := s.fixtures().world()
	world.SightAreas = []encounter.SightAreaData{fogCloudArea(heroID)}
	bus := events.NewEventBus()
	postHitOnce(s.T(), bus)
	machine, err := NewAction(&ActionInput{
		Definition: twoClawSequence, AttackerID: wolfID, TargetID: heroID,
		Components: []combatActions.Definition{twoClawSequence, claw("1d6")},
		// The first claw's d20, then the concentration save's: 3 + CON 2
		// fails DC 10.
		Roller: &sequenceRoller{singles: []int{straightRoll, straightRoll}, pair: []int{6}},
	})
	s.Require().NoError(err)
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        world,
		Participants: []Participant{{Character: s.fixtures().saver(40, holdJSON)}, {Monster: s.fixtures().wolfData()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(bus))
	s.Require().NoError(err)
	return out
}

// askEveryone answers every reactor with a question.
type askEveryone struct{}

func (askEveryone) AttackFor(string) (combatActions.Definition, ReactionAnswer) {
	return validMeleeDefinition(), ReactionAsk
}

// askedStep is the wolf stepping out of alice's and zara's reach, with both
// players asked.
func (s *MovementTestSuite) askedStep() *Output {
	in := s.stepInput()
	in.Reactions = askEveryone{}
	out, err := s.runStep(in, nil, "alice", "zara")
	s.Require().NoError(err)
	return out
}

// TestATakenOpportunityThatCannotPayIsRefused: a player's Take is the whole
// of its call, so a reaction spent in the meantime refuses the answer with
// ErrCannotPay rather than passing it over.
func (s *MovementTestSuite) TestATakenOpportunityThatCannotPayIsRefused() {
	asked := s.askedStep().Outcome.(MovementOutcome).Asked[0]
	machine, err := Resume(&ResumeInput{Pause: asked, Answer: Take(""), Roller: dice.NewRoller()})
	s.Require().NoError(err)

	_, err = s.runMachine(machine, nil, "zara") // alice comes back with no economy
	s.Require().ErrorIs(err, ErrCannotPay)
}

// TestDecliningAnOpportunitySpendsNothing: the step lands with nothing to
// report, and nobody's meter moves.
func (s *MovementTestSuite) TestDecliningAnOpportunitySpendsNothing() {
	asked := s.askedStep().Outcome.(MovementOutcome).Asked[0]

	machine, err := Resume(&ResumeInput{Pause: asked, Answer: Decline(), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	out, err := s.runMachine(machine, nil, "alice", "zara")
	s.Require().NoError(err)

	moved := out.Outcome.(MovementOutcome)
	s.Equal(wolfID, moved.Mover)
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To, "the step lands")
	s.Empty(moved.Reactions)
	s.Equal(reactorReactions, reactionsLeft(out, "alice"))
	s.Equal(reactorReactions, reactionsLeft(out, "zara"))
}

// headerOf reads a frozen blob's header and fails the test on anything stale
// or unreadable.
func headerOf(t *testing.T, frozen []byte) frozenHeader {
	t.Helper()
	h, err := readFrozen(frozen)
	require.NoError(t, err)
	require.Equal(t, PauseVersion, h.V)
	return h
}

// innerOf reads a container's inner header out of its state, by field name.
func innerOf(t *testing.T, h frozenHeader, field string) frozenHeader {
	t.Helper()
	var state map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(h.State, &state))
	raw, ok := state[field]
	require.True(t, ok, "%s holds no %q", h.Machine, field)
	return headerOf(t, raw)
}

// resistingAttacker is a character standing where the wolf stands, holding a
// Resistance die: a retaliation's save against it is offered that die.
func resistingAttacker(t *testing.T) *character.Data {
	t.Helper()
	attacker := actionHero()
	attacker.ID = wolfID
	held, err := conditions.NewResistanceCondition(conditions.NewResistanceConditionInput{
		MemberID: wolfID, SourceID: "cleric-1", SourceRef: refs.Spells.Resistance(),
	})
	require.NoError(t, err)
	raw, err := held.ToJSON()
	require.NoError(t, err)
	attacker.Conditions = []json.RawMessage{raw}
	return attacker
}

// allyID is a second target standing beside the hero, holding a Resistance
// die so its save pauses the cast after the hero's has resolved.
const allyID = "ally-1"

// resolveCastScene runs one machine in the concentration suite's world with
// the ally added, on a bus the scene may observe.
func (s *ConcentrationTestSuite) resolveCastScene(
	participants []Participant, machine Machine, cost *Cost, bus events.EventBus,
) *Output {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)}},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: allyID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 2}},
			{ID: bardID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 1}},
			{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: enc.ToData(), Participants: participants, Machine: machine, Cost: cost,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(bus))
	s.Require().NoError(err)
	return out
}

// resumedCast hands the paused output's dirty sheets back in place of the
// originals, the way a host would.
func resumedCast(paused *Output, originals []Participant) []Participant {
	dirty := map[string]*character.Data{}
	for _, sheet := range paused.DirtyCharacters {
		dirty[sheet.ID] = sheet
	}
	out := make([]Participant, len(originals))
	for i, p := range originals {
		out[i] = p
		if p.Character != nil && dirty[p.Character.ID] != nil {
			out[i] = Participant{Character: dirty[p.Character.ID]}
		}
	}
	return out
}

// runAtHero resolves a machine against the concentration suite's hero and
// wolf, on a bus the scene may observe.
func (s *ConcentrationTestSuite) runAtHero(hero *character.Data, machine Machine, bus events.EventBus) *Output {
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        s.fixtures().world(),
		Participants: []Participant{{Character: hero}, {Monster: s.fixtures().wolfData()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(bus))
	s.Require().NoError(err)
	return out
}

// heroAfter is the hero's sheet as an output handed it back.
func (s *ConcentrationTestSuite) heroAfter(out *Output) *character.Data {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == heroID {
			return sheet
		}
	}
	s.FailNow("the hero did not come back to be saved")
	return nil
}

// asJSON is a value as the story would store it, for comparing tellings.
func (s *ConcentrationTestSuite) asJSON(v any) string {
	raw, err := json.Marshal(v)
	s.Require().NoError(err)
	return string(raw)
}

// askAliceSwingZara asks alice and lets zara swing.
type askAliceSwingZara struct{}

func (askAliceSwingZara) AttackFor(reactor string) (combatActions.Definition, ReactionAnswer) {
	if reactor == "alice" {
		return validMeleeDefinition(), ReactionAsk
	}
	return validMeleeDefinition(), ReactionSwing
}
