// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// ConcentrationTestSuite drives the check that runs INSIDE the interaction
// that caused it: damage lands, the caster's hold answers with a follow-up,
// and the machine that applied the damage runs it before it finishes.
//
// Nothing here starts a second interaction, and nothing outside a machine
// rolls.
type ConcentrationTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestConcentrationSuite(t *testing.T) {
	suite.Run(t, new(ConcentrationTestSuite))
}

func (s *ConcentrationTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// clawBonus is high enough that every scripted d20 hits, so the attack roll
// never competes with the save roll for a face.
const clawBonus = 20

func (s *ConcentrationTestSuite) fixtures() *ContestDamageTestSuite {
	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	fixtures.ctx = s.ctx

	return fixtures
}

// claw is a swing with no rider and no ability contribution, so the only thing
// the damage number depends on is the scripted dice.
func claw(dice string) combatActions.Definition {
	return combatActions.Definition{
		Ref:  *refs.Weapons.Greatsword(),
		Name: "Claw",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: clawBonus,
			Damage:      []damage.Damage{{Dice: dice, Type: damage.Slashing}},
		},
	}
}

// trueStrikeAddress is where True Strike's child sits: on the CASTER, keyed to
// the creature it was aimed at.
func trueStrikeAddress(casterID string) dnd5eEvents.ConditionAddress {
	return dnd5eEvents.ConditionAddress{
		MemberID:     casterID,
		ConditionRef: refs.Conditions.TrueStrike().String(),
	}
}

func concentratingAddress(casterID string) dnd5eEvents.ConditionAddress {
	return dnd5eEvents.ConditionAddress{
		MemberID:     casterID,
		ConditionRef: refs.Conditions.LinkedEffects().String(),
		SourceID:     fixtureApplicationID(casterID),
	}
}

// holding builds the two blobs a caster mid-True-Strike carries: the hold, and
// the child it owns.
func (s *ConcentrationTestSuite) holding(casterID, targetID string) []json.RawMessage {
	return s.holdingFor(casterID, targetID, spells.TrueStrikeTurnEnds)
}

// holdingFor is [ConcentrationTestSuite.holding] with the spell's clock named,
// so a scene can put the hold one turn end from running out.
func (s *ConcentrationTestSuite) holdingFor(
	casterID, targetID string, turnEnds int,
) []json.RawMessage {
	hold := fixtureHold(s.T(), holdFixtureInput{Member: casterID, Source: refs.Spells.TrueStrike(), Name: "True Strike", Turns: turnEnds, Children: []dnd5eEvents.ConditionAddress{trueStrikeAddress(casterID)}})

	holdJSON, err := hold.ToJSON()
	s.Require().NoError(err)

	child := conditions.NewTrueStrikeCondition(casterID, targetID, refs.Spells.TrueStrike().String())
	childJSON, err := child.ToJSON()
	s.Require().NoError(err)

	return []json.RawMessage{holdJSON, childJSON}
}

// removalLog records every removal fact in publication order, which is the
// only place the strip is visible: nothing reaches across to another sheet.
func (s *ConcentrationTestSuite) removalLog(bus events.EventBus) *[]dnd5eEvents.ConditionRemovedEvent {
	seen := &[]dnd5eEvents.ConditionRemovedEvent{}
	_, err := dnd5eEvents.ConditionRemovedTopic.On(bus).Subscribe(s.ctx,
		func(_ context.Context, event dnd5eEvents.ConditionRemovedEvent) error {
			*seen = append(*seen, event)
			return nil
		})
	s.Require().NoError(err)

	return seen
}

// strike runs one claw at the hero on a bus the scene can observe.
func (s *ConcentrationTestSuite) strike(
	hero *character.Data, definition combatActions.Definition, roller dice.Roller,
	bus events.EventBus, extra ...Participant,
) (*Output, error) {
	fixtures := s.fixtures()
	participants := append(
		[]Participant{{Character: hero}, {Monster: fixtures.wolfData()}}, extra...)

	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        fixtures.world(),
		Participants: participants,
		Machine: NewStrike(&StrikeInput{
			AttackerID: wolfID,
			TargetID:   heroID,
			Definition: definition,
			Roller:     roller,
		}),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	}, newSurface(bus))
}

func (s *ConcentrationTestSuite) struck(out *Output) StrikeOutcome {
	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok, "a strike produces a StrikeOutcome")

	return outcome
}

// concentrating and trueStrike are the hold and its child, by stored ref.
var (
	concentrating = refs.Conditions.LinkedEffects().String()
	trueStrike    = refs.Conditions.TrueStrike().String()
)

func (s *ConcentrationTestSuite) conditionRefs(out *Output) []string {
	for _, data := range out.DirtyCharacters {
		if data.ID != heroID {
			continue
		}
		return storedRefs(s.T(), data.Conditions)
	}
	s.Require().Failf("sheet not dirty", "%s did not come back changed", heroID)

	return nil
}

// A member who is not concentrating produces zero follow-ups and zero nested
// steps. The fact is still published; nobody answers it.
func (s *ConcentrationTestSuite) TestADefenderHoldingNothingOwesNothing() {
	bus := events.NewEventBus()
	removals := s.removalLog(bus)

	out, err := s.strike(
		s.fixtures().saver(40),
		claw("1d6"),
		&sequenceRoller{singles: []int{straightRoll}, pair: []int{6}},
		bus,
	)
	s.Require().NoError(err)

	s.Empty(s.struck(out).FollowUps)
	s.Empty(*removals)
	s.Empty(out.ConcentrationBreaks)
	s.Empty(out.ConcentrationChecks)
}

// R2's recursion bound, stated rather than discovered: a contest built from a
// follow-up may not declare damage, so the depth is exactly one.
//
// The day a consequence damages, THIS is what has to be replaced with an
// explicit bound rather than deleted.
func (s *ConcentrationTestSuite) TestAFollowUpContestMayNotDeclareDamage() {
	s.Require().Error(refuseFollowUpDamage(&ContestInput{
		Damage: []damage.Damage{{Dice: "1d4", Type: damage.Psychic}},
	}), "damage on a follow-up's contest is refused")

	built, err := followUpContest(dnd5eEvents.FollowUp{
		SaverID: heroID,
		Ability: abilities.CON,
		DC:      conditions.ConcentrationDCFloor,
		OnFailure: dnd5eEvents.Consequence{
			Owner:  concentratingAddress(heroID),
			Reason: conditions.ConcentrationEndedDamage,
		},
	}, nil)
	s.Require().NoError(err)
	s.Empty(built.Damage, "and none is ever built")
	s.Require().NotNil(built.Removal)
	s.Equal(concentratingAddress(heroID), built.Removal.Owner)
}

// A follow-up naming no owner is refused: a check with nothing to end is a roll
// the player is asked for and nothing happens.
func (s *ConcentrationTestSuite) TestAFollowUpWithNoOwnerIsRefused() {
	_, err := followUpContest(dnd5eEvents.FollowUp{
		SaverID: heroID,
		Ability: abilities.CON,
		DC:      conditions.ConcentrationDCFloor,
	}, nil)
	s.Require().ErrorIs(err, ErrBadAction)
}

// castingBard is a bard with an action to spend and whatever it is already
// holding.
func (s *ConcentrationTestSuite) castingBard(actions int, conds ...json.RawMessage) *character.Data {
	data := s.fixtures().bard(actions)
	data.Conditions = conds

	return data
}

// resolveCast runs one cast at the door's price, on a bus the scene can observe.
func (s *ConcentrationTestSuite) resolveCast(
	bard *character.Data, machine Machine, bus events.EventBus,
) (*Output, error) {
	fixtures := s.fixtures()

	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: fixtures.world(),
		Participants: []Participant{
			{Character: fixtures.saver(14)}, {Monster: fixtures.wolfData()}, {Character: bard},
		},
		Machine: machine,
		Cost:    castCost(),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	}, newSurface(bus))
}

func (s *ConcentrationTestSuite) trueStrike() Machine {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TrueStrike, SpellSaveDC: spellSaveDC})
	s.Require().NotNil(definition)
	definition.Cost = oneAction()

	machine, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()), Definition: *definition, AttackerID: bardID, TargetIDs: []string{wolfID},
	})
	s.Require().NoError(err)

	return machine
}

func baneConditionJSON(t *testing.T, memberID, sourceID string) json.RawMessage {
	t.Helper()
	condition := fixtureNamed(t, namedFixtureInput{Ref: refs.Conditions.Baned(), Member: memberID, Source: sourceID, Origin: refs.Spells.Bane()})
	stored, err := condition.ToJSON()
	require.NoError(t, err)
	return stored
}

func baneOwnerJSON(t *testing.T, casterID string, turns int, children ...dnd5eEvents.ConditionAddress) json.RawMessage {
	t.Helper()
	owner := fixtureHold(t, holdFixtureInput{Member: casterID, Source: refs.Spells.Bane(), Name: "Bane", Turns: turns, Skip: true, Children: children})
	stored, err := owner.ToJSON()
	require.NoError(t, err)
	return stored
}

// A cast refused at the door drops nothing, which is what RAW means by "when
// you cast another spell that requires concentration".
func (s *ConcentrationTestSuite) TestACastRefusedAtTheDoorDropsNothing() {
	bus := events.NewEventBus()
	removals := s.removalLog(bus)

	_, err := s.resolveCast(
		s.castingBard(0, s.holding(bardID, heroID)...), s.trueStrike(), bus)
	s.Require().Error(err)
	s.Empty(*removals, "nothing was cast, so nothing was displaced")
}

// resolveBoundary runs one clock advance, which is the interaction the session
// drives through announcerSeam.Announce for every turn end and every combat
// end. Two of the six reasons a hold ends land here and nowhere else.
func (s *ConcentrationTestSuite) resolveBoundary(
	hero *character.Data, crossed []encounter.Boundary,
) *Output {
	fixtures := s.fixtures()
	machine, err := NewBoundary(&BoundaryInput{Crossed: crossed})
	s.Require().NoError(err)

	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        fixtures.world(),
		Participants: []Participant{{Character: hero}, {Monster: fixtures.wolfData()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err)

	return out
}

// onlyBreak is the one break a scene expects, with its shared assertions made
// once: the caster, the spell, and the addresses that came off.
func (s *ConcentrationTestSuite) onlyBreak(
	out *Output, casterID, reason string,
) encounter.ConcentrationBreak {
	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal(encounter.MemberID(casterID), broke.Caster)
	s.Equal(refs.Spells.TrueStrike().String(), broke.Spell.Ref)
	s.Equal("True Strike", broke.Spell.Name)
	s.Equal(reason, broke.Reason)
	s.Nil(broke.Save, "only a failed check carries a save beat")

	return broke
}

// TestTheMirrorCarriesTheKeepRecord pins the seam where the record would
// otherwise be lost. The persistence carrier is a separate spelling of the
// trace — encounter cannot import the rulebook — so every field crosses by
// hand, and a field that nobody copies is a field the story never sees. A
// concentration save made at disadvantage would reach the record as a pair of
// faces with nothing to say which one counted or why.
func TestTheMirrorCarriesTheKeepRecord(t *testing.T) {
	source := dnd5eEvents.RollSource{
		Ref: refs.Spells.SacredFlame(), Name: "Sacred Flame", SourceID: "bard-1",
	}
	poisoned := dnd5eEvents.RollSource{
		Ref: refs.Conditions.Poisoned(), Name: "Poisoned", Label: "condition", SourceID: "bard-1",
	}
	modifier := 2
	calculation := dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{
		{
			Source: source,
			Dice: &dnd5eEvents.DiceTrace{
				Notation: "2d20", DieSize: 20,
				OriginalRolls: []int{7, 18}, FinalRolls: []int{7, 18},
				KeptIndices: []int{0}, Subtotal: 7,
				Keep: &dnd5eEvents.DiceKeep{
					Rule:    dnd5eEvents.KeepDisadvantage,
					Imposed: []dnd5eEvents.RollSource{poisoned},
				},
			},
		},
		{Source: source, Modifier: &modifier},
	})
	require.NoError(t, dnd5eEvents.ValidateRollCalculation(calculation))

	mirrored := encounterRollCalculation(calculation)

	require.NoError(t, encounter.ValidateRollCalculation(mirrored),
		"and it is valid on the other side of the seam, not merely copied")
	keep := mirrored.Components[0].Dice.Keep
	require.NotNil(t, keep)
	require.Equal(t, encounter.KeepDisadvantage, keep.Rule)
	require.Len(t, keep.Imposed, 1)
	require.Equal(t, "Poisoned", keep.Imposed[0].Name)
	require.Equal(t, refs.Conditions.Poisoned().String(), keep.Imposed[0].Ref,
		"the ref crosses as its canonical string, like every other ref here")
	require.Equal(t, "condition", keep.Imposed[0].Label)
	require.Equal(t, "bard-1", keep.Imposed[0].SourceID)
	require.Empty(t, keep.Granted)
}

// TestTheMirrorLeavesAStraightRollAlone: nil in, nil out. A straight roll has
// no rule to record, and a zero-valued keep record on the far side would be a
// rule the story would have to explain.
func TestTheMirrorLeavesAStraightRollAlone(t *testing.T) {
	source := dnd5eEvents.RollSource{
		Ref: refs.Spells.SacredFlame(), Name: "Sacred Flame", SourceID: "bard-1",
	}
	calculation := dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{{
		Source: source,
		Dice: &dnd5eEvents.DiceTrace{
			Notation: "1d20", DieSize: 20,
			OriginalRolls: []int{11}, FinalRolls: []int{11}, Subtotal: 11,
		},
	}})

	mirrored := encounterRollCalculation(calculation)

	require.NoError(t, encounter.ValidateRollCalculation(mirrored))
	require.Nil(t, mirrored.Components[0].Dice.Keep)
}
