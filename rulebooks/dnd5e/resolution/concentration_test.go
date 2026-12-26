// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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

// A member who is not concentrating produces no check and no break, and
// comes back holding nothing.
func (s *ConcentrationTestSuite) TestADefenderHoldingNothingOwesNothing() {
	bus := events.NewEventBus()

	out, err := s.strike(
		s.fixtures().saver(40),
		claw("1d6"),
		&sequenceRoller{singles: []int{straightRoll}, pair: []int{6}},
		bus,
	)
	s.Require().NoError(err)

	s.Empty(out.ConcentrationBreaks)
	s.Empty(out.ConcentrationChecks)
	for _, sheet := range out.DirtyCharacters {
		s.Empty(sheet.Statuses, "%s comes back holding nothing", sheet.ID)
	}
}

// castingBard is a bard with actions to spend and whatever statuses it is
// already holding.
func (s *ConcentrationTestSuite) castingBard(actions int, held ...status.Data) *character.Data {
	data := s.fixtures().bard(actions)
	data.Statuses = held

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

// A cast refused at the door drops nothing, which is what RAW means by "when
// you cast another spell that requires concentration": the bard keeps Bane up
// with no action to spend, so True Strike is refused at its price, nothing
// is cast, and the old concentration is never displaced (the refused call
// hands nothing back to be written).
func (s *ConcentrationTestSuite) TestACastRefusedAtTheDoorDropsNothing() {
	bus := events.NewEventBus()

	out, err := s.resolveCast(s.castingBard(0, heldBaneConcentration()...), s.trueStrike(), bus)
	s.Require().ErrorIs(err, ErrCannotPay, "refused at the door, for its price")
	s.Nil(out, "nothing to write back, nothing displaced: the hold stands")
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

// TestTheMirrorCarriesEachSourcesOrigin: a roll source's origin crosses
// the seam as its text form on a component, a reroll and a keep source
// alike, and a source that recorded none crosses as empty, never the zero
// Origin's bare ":". Catches: an origin dropped at any of the three
// mappings, or the zero Origin spelled out.
func TestTheMirrorCarriesEachSourcesOrigin(t *testing.T) {
	spell := status.OriginOfRef(refs.Spells.Bless())
	place := status.OriginOfPlace("haze")
	feature := status.OriginOfRef(refs.Features.WardingFlare())
	blessed := dnd5eEvents.RollSource{Ref: status.RefOf("blessed"), Name: "Blessed", SourceID: "bard-1", Origin: spell}
	hazed := dnd5eEvents.RollSource{Ref: status.RefOf("thin_smoke"), Name: "Thin smoke", Label: "status", SourceID: "haze", Origin: place}
	flare := dnd5eEvents.RollSource{Ref: status.RefOf("warding_flare"), Name: "Warding Flare", SourceID: "ally", Origin: feature}
	plain := dnd5eEvents.RollSource{Ref: refs.Spells.SacredFlame(), Name: "Sacred Flame", SourceID: "bard-1"}
	calculation := dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{
		{
			Source: blessed,
			Dice: &dnd5eEvents.DiceTrace{
				Notation: "2d20", DieSize: 20,
				OriginalRolls: []int{1, 18}, FinalRolls: []int{12, 18},
				KeptIndices: []int{0}, Subtotal: 12,
				Rerolls: []dnd5eEvents.DiceReroll{{DieIndex: 0, Before: 1, After: 12, Source: flare}},
				Keep:    &dnd5eEvents.DiceKeep{Rule: dnd5eEvents.KeepDisadvantage, Imposed: []dnd5eEvents.RollSource{hazed}},
			},
		},
		{Source: plain, Modifier: new(int)},
	})

	mirrored := encounterRollCalculation(calculation)

	require.Equal(t, spell.String(), mirrored.Components[0].Source.Origin, "a component")
	require.Equal(t, feature.String(), mirrored.Components[0].Dice.Rerolls[0].Source.Origin, "a reroll")
	require.Equal(t, place.String(), mirrored.Components[0].Dice.Keep.Imposed[0].Origin, "a keep source")
	require.Empty(t, mirrored.Components[1].Source.Origin, "none recorded crosses as none")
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
