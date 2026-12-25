// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// DamageCustodyTestSuite covers the fold this package took custody of in #965
// slice 2: resolution publishes and executes the damage chain itself and calls
// the bus-free combat.FinalDamage, where slice 1 handed its bus to
// combat.ResolveDamage and let the other module do both.
//
// The behavior must not have moved. What these pin is that the fold still
// reaches every subscriber, that the multiplier arithmetic still applies, and
// that both are true through resolution's own step rather than through
// combat's entry point.
type DamageCustodyTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestDamageCustodySuite(t *testing.T) {
	suite.Run(t, new(DamageCustodyTestSuite))
}

func (s *DamageCustodyTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// THE OUTCOME OWNS ITS TRACES. The folded damage event is publisher-owned
// state a chain subscriber can retain, so the outcome deep-clones every
// component at capture: mutating every roll fact on the publisher's event
// after the strike has reported cannot rewrite what it reported, and nothing
// the fold appended afterwards leaks in.
// A blow whose dealt total is below zero lands as nothing, not as an error:
// a STR -3 creature's 1d4 showing 1 deals -2, and the trace floors it back to
// zero on a line named for the dealt component that sank it.
func (s *DamageCustodyTestSuite) TestANegativeDealtTotalLandsAsZero() {
	definition := oozeProfile(damage.Damage{
		Dice: "1d4", Type: damage.Bludgeoning,
		Properties: []damage.Property{damage.AddsAttackAbilityModifier},
	})
	definition.Attack.Ability = &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: -3}

	target := monsters.NewWolf(secondWolfID).ToData()
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        s.roomWith(encounter.MemberID(target.ID)),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Monster: target}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: wolfID, TargetID: target.ID, Definition: definition,
			Roller: &sequenceRoller{singles: []int{15}, pair: []int{1}},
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
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err, "a blow that deals less than nothing still lands")

	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(struck.Hit)
	s.Zero(struck.Damage)
	s.Empty(struck.DamageInstances, "nothing landed")

	total := 0
	var floor *dnd5eEvents.DamageComponent
	for i, component := range struck.DamageComponents {
		total += component.Total()
		if component.Roll.Source.Label == flooredLabel {
			floor = &struck.DamageComponents[i]
		}
	}
	s.Zero(total, "the trace explains the zero")
	s.Require().NotNil(floor, "the floor is a line on the trace")
	s.Require().NotNil(floor.Roll.Modifier)
	s.Equal(2, *floor.Roll.Modifier)
	s.Equal(refs.Abilities.Strength().String(), floor.Roll.Source.Ref.String(),
		"named for the dealt component that sank the type")
}

// damage.Validate and dice.ParseNotation both accept uppercase D in pure dice
// notation, so a compiled definition saying "1D6" must roll, trace, and land —
// not fail after the dice were thrown. The trace records the physical pool the
// dice package normalized ("d6" — one die carries no count) with its die size,
// and the flat bonus lands.
func TestUppercaseDamageNotationRollsAndTraces(t *testing.T) {
	definition := combatActions.Definition{
		Ref:  *refs.Weapons.Greatsword(),
		Name: "Greatsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Damage:      []damage.Damage{{Dice: "1D6", Type: damage.Slashing, FlatBonus: 2}},
		},
	}
	require.NoError(t, definition.Validate(), "the compiled definition itself is valid")

	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: actionHero()}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: heroID,
			TargetID:   wolfID,
			Definition: definition,
			Roller:     &sequenceRoller{singles: []int{hitRoll}, pair: []int{4}},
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
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err, "the uppercase pool must roll, not die after the dice were thrown")

	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.True(t, outcome.Hit)
	require.Len(t, outcome.DamageComponents, 1)
	trace := outcome.DamageComponents[0].Roll.Dice
	require.NotNil(t, trace)
	require.Equal(t, 6, trace.DieSize)
	require.Equal(t, "d6", trace.Notation,
		"the trace records the physical pool notation the dice package normalized — one die is d6")
	require.Equal(t, []int{4}, trace.OriginalRolls)
	require.Equal(t, []int{4}, trace.FinalRolls)
	require.Equal(t, 4, trace.Subtotal)
	require.Equal(t, 6, outcome.Damage, "4 pool + 2 flat bonus")
	require.Len(t, out.DirtyMonsters, 1)
}

// A CRITICAL STRIKE TRACES THE POOL AS ROLLED: the doubled pool — four physical
// faces for a 2d6 — under the notation that describes those faces, with the
// flat bonus and the ability modifier each applied exactly once. No reroll
// history is invented and nothing is summed away.
func TestCriticalStrikeTracesTheDoubledPool(t *testing.T) {
	definition := combatActions.Definition{
		Ref:  *refs.Weapons.Greatsword(),
		Name: "Greatsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Ability:     &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 3},
			Weapon:      &combatActions.WeaponContext{TwoHanded: true},
			Damage: []damage.Damage{{
				Dice:       "2d6",
				Type:       damage.Slashing,
				FlatBonus:  2,
				Properties: []damage.Property{damage.AddsAttackAbilityModifier},
			}},
		},
	}

	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: actionHero()}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: heroID,
			TargetID:   wolfID,
			Definition: definition,
			// Natural 20, then the pool twice: [3,4] and the crit's [5,6].
			Roller: &sequenceRoller{singles: []int{20}, pair: []int{3, 4, 5, 6}},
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
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.True(t, outcome.Critical)
	require.True(t, outcome.Hit)
	require.Len(t, outcome.DamageComponents, 2)

	weapon := outcome.DamageComponents[0]
	require.True(t, weapon.IsCritical)
	require.NotNil(t, weapon.Roll.Dice)
	require.Equal(t, "4d6", weapon.Roll.Dice.Notation,
		"the trace's notation describes the four faces it carries")
	require.Equal(t, 6, weapon.Roll.Dice.DieSize)
	require.Equal(t, []int{3, 4, 5, 6}, weapon.Roll.Dice.OriginalRolls)
	require.Equal(t, []int{3, 4, 5, 6}, weapon.Roll.Dice.FinalRolls)
	require.Equal(t, 18, weapon.Roll.Dice.Subtotal)
	require.Empty(t, weapon.Roll.Dice.Rerolls)
	require.NotNil(t, weapon.Roll.Modifier)
	require.Equal(t, 2, *weapon.Roll.Modifier,
		"the declared flat bonus participates once, never doubled")
	require.Equal(t, "Greatsword", weapon.Roll.Source.Name)

	ability := outcome.DamageComponents[1]
	require.Equal(t, dnd5eEvents.DamageSourceAbility, ability.Source)
	require.False(t, ability.IsCritical)
	require.NotNil(t, ability.Roll.Modifier)
	require.Equal(t, 3, *ability.Roll.Modifier,
		"the ability modifier participates once, never doubled")
	require.Nil(t, ability.Roll.Dice)

	require.Equal(t, 23, outcome.Damage, "doubled dice 18 + flat 2 + Strength 3")
	require.Equal(t, []damage.Instance{{Amount: 23, Type: damage.Slashing}}, outcome.DamageInstances)
}

// AN ORDINARY NON-OFF-HAND SWING WITH A ZERO COMPILED MODIFIER KEEPS THE ZERO
// PRESENT. The modifier pointer is non-nil and its value is a real zero — nil
// is reserved for "the modifier did not participate", and here it did.
func TestZeroAbilityModifierIsAPresentZero(t *testing.T) {
	definition := combatActions.Definition{
		Ref:  *refs.Weapons.Greatsword(),
		Name: "Greatsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Ability:     &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 0},
			Damage: []damage.Damage{{
				Dice:       "1d6",
				Type:       damage.Slashing,
				Properties: []damage.Property{damage.AddsAttackAbilityModifier},
			}},
		},
	}

	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: actionHero()}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: heroID,
			TargetID:   wolfID,
			Definition: definition,
			Roller:     &sequenceRoller{singles: []int{hitRoll}, pair: []int{3}},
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
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.Len(t, outcome.DamageComponents, 2)
	ability := outcome.DamageComponents[1]
	require.Equal(t, dnd5eEvents.DamageSourceAbility, ability.Source)
	require.NotNil(t, ability.Roll.Modifier, "a zero compiled modifier is a present zero")
	require.Equal(t, 0, *ability.Roll.Modifier)
	require.Equal(t, 3, outcome.Damage, "3 pool + 0 modifier")
}

// A NEGATIVE DECLARED FLAT BONUS IS A PRESENT NEGATIVE MODIFIER, and the
// component's total arithmetic subtracts it exactly once.
func TestNegativeFlatBonusIsAPresentNegativeModifier(t *testing.T) {
	definition := combatActions.Definition{
		Ref:  *refs.Weapons.Greatsword(),
		Name: "Greatsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Damage:      []damage.Damage{{Dice: "1d6", Type: damage.Slashing, FlatBonus: -2}},
		},
	}
	require.NoError(t, definition.Validate(), "a negative flat bonus is a legal compiled pool")

	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: actionHero()}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: heroID,
			TargetID:   wolfID,
			Definition: definition,
			Roller:     &sequenceRoller{singles: []int{hitRoll}, pair: []int{5}},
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
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.Len(t, outcome.DamageComponents, 1)
	require.NotNil(t, outcome.DamageComponents[0].Roll.Modifier,
		"a declared negative bonus is a present modifier, not an absent one")
	require.Equal(t, -2, *outcome.DamageComponents[0].Roll.Modifier)
	require.Equal(t, 3, outcome.Damage, "5 pool − 2 penalty")
	require.Equal(t, []damage.Instance{{Amount: 3, Type: damage.Slashing}}, outcome.DamageInstances)
}

func oozeProfile(pools ...damage.Damage) combatActions.Definition {
	return combatActions.Definition{
		Ref:  *refs.MonsterActions.WolfBite(),
		Name: "Ooze Strike",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Damage:      pools,
		},
	}
}

// --- chain-subscriber helpers -------------------------------------------------

// multiplyOnBus installs a target answer on the incoming fold carrying the
// given factor — the shape resistance, vulnerability, and immunity all take.
func (s *DamageCustodyTestSuite) multiplyOnBus(bus events.EventBus, t damage.Type, factor float64) {
	_, err := dnd5eEvents.IncomingDamageChain.On(bus).SubscribeWithChain(s.ctx,
		func(_ context.Context, _ *dnd5eEvents.IncomingDamageEvent,
			c chain.Chain[*dnd5eEvents.IncomingDamageEvent],
		) (chain.Chain[*dnd5eEvents.IncomingDamageEvent], error) {
			err := c.Add(combat.StageFinal, "test_multiplier_"+string(t),
				func(_ context.Context, e *dnd5eEvents.IncomingDamageEvent) (*dnd5eEvents.IncomingDamageEvent, error) {
					e.Multipliers = append(e.Multipliers, dnd5eEvents.DamageMultiplier{
						Category: dnd5eEvents.DamageSourceCondition,
						Source: dnd5eEvents.RollSource{
							Ref:      &core.Ref{Module: "test", Type: "conditions", ID: "multiplier"},
							Name:     "Test Multiplier",
							SourceID: heroID,
						},
						DamageType: t,
						Factor:     factor,
					})
					return e, nil
				})

			return c, err
		})
	s.Require().NoError(err)
}

// roomWith puts two monsters a cell apart. Monster-versus-monster on purpose:
// it keeps a character's AC chain out of the arithmetic under test, and the
// damage fold is the same fold whoever is swinging.
func (s *DamageCustodyTestSuite) roomWith(target encounter.MemberID) encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: encounter.MemberID(wolfID), Kind: encounter.KindMonster, Position: spatial.Position{X: 5, Y: 5}},
			{ID: target, Kind: encounter.KindMonster, Position: spatial.Position{X: 5, Y: 6}},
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
