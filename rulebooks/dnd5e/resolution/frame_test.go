// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// FrameTestSuite holds the frame contract: the action facts both frames share,
// the information frame's mapping from what the actor knows, and the
// execution frame a strike builds once and hands to every rule it asks.
type FrameTestSuite struct {
	suite.Suite
	ctx context.Context
}

func TestFrameTestSuite(t *testing.T) {
	suite.Run(t, new(FrameTestSuite))
}

func (s *FrameTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// holdOut borrows the hold-out camp: a rogue with Sneak Attack, a fighter
// ally beside the raider scout, and the raider chief — a real run whose
// graph answers who is whose enemy.
func (s *FrameTestSuite) holdOut() *HoldOutSuite {
	fixtures := &HoldOutSuite{}
	fixtures.SetT(s.T())
	return fixtures
}

// resolveCamp runs one strike on the hold-out camp on the given bus.
func (s *FrameTestSuite) resolveCamp(bus events.EventBus, strike *StrikeInput) (*Output, error) {
	camp := s.holdOut()
	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: camp.camp().ToData(),
		Participants: []Participant{
			{Character: camp.rogue()}, {Character: camp.ally()},
			{Monster: camp.raider(holdOutScout)}, {Monster: camp.raider(holdOutChief)},
		},
		Machine: NewStrike(strike),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        strike.Roller,
			Actors:        Actors,
		},
	}, newSurface(bus))
}

// monkSheet is a level-1 monk with Dexterity above Strength, empty-handed,
// carrying its persisted Martial Arts.
func (s *FrameTestSuite) monkSheet() *character.Data {
	martialArts, err := conditions.NewMartialArtsCondition(conditions.MartialArtsInput{
		MemberID: heroID,
	}).ToJSON()
	s.Require().NoError(err)

	return &character.Data{
		ID: heroID, PlayerID: "player-monk", Name: "Mira", Level: 1, ClassID: classes.Monk, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 16, abilities.CON: 12,
			abilities.INT: 10, abilities.WIS: 14, abilities.CHA: 8,
		},
		HitPoints: 9, MaxHitPoints: 9, ProficiencyBonus: 2,
		Conditions: []json.RawMessage{martialArts},
	}
}

// unarmedStrike assembles the monk's unarmed strike the way the host does:
// from the loaded sheet, with every override settled at assembly.
func (s *FrameTestSuite) unarmedStrike(data *character.Data) combatActions.Definition {
	monk, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	definition, err := character.AssembleAttack(monk, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)
	s.Require().NotNil(definition.Attack)
	return definition
}

func (s *FrameTestSuite) TestAttackActionFactsWeaponFinesse() {
	facts := attackActionFacts(dagger().Attack, false)

	s.Equal(contributions.Known(contributions.RollKindAttack), facts.Roll)
	s.Equal(contributions.Known(abilities.DEX), facts.Ability)
	s.Equal(contributions.Known(true), facts.Melee)
	s.Equal(contributions.Known(true), facts.WeaponPool)
	s.Equal(contributions.Unknown[bool](), facts.Advantage, "advantage is a fold result, not an assembly fact")
}

func (s *FrameTestSuite) TestAttackActionFactsSpellAttack() {
	facts := attackActionFacts(&combatActions.AttackProfile{
		Category: combatActions.AttackCategorySpell,
		Delivery: combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 120}},
		Ability:  &combatActions.AbilityContribution{Ability: abilities.WIS, Modifier: 3},
		Damage: []damage.Damage{{
			Dice: "4d6", Type: damage.Radiant, Properties: []damage.Property{damage.AddsAttackAbilityModifier},
		}},
	}, false)

	s.Equal(contributions.Known(false), facts.WeaponPool, "a spell attack has no weapon pool, even one adding its ability")
	s.Equal(contributions.Known(false), facts.Melee)
	s.Equal(contributions.Known(abilities.WIS), facts.Ability)
}

func (s *FrameTestSuite) TestAttackActionFactsNoAbilityIsKnownNone() {
	facts := attackActionFacts(bite().Attack, false)

	ability, known := facts.Ability.Get()
	s.True(known, "a stat block that names no ability has answered")
	s.Equal(abilities.Ability(""), ability)
	s.Equal(contributions.Known(false), facts.WeaponPool, "no pool adds an attack ability modifier")
}

// TestAttackActionFactsForMonkUnarmedIsDexterity is R10 seen from the frame:
// Martial Arts settled the swing's ability at assembly, so the facts every
// rule reads already say Dexterity.
func (s *FrameTestSuite) TestAttackActionFactsForMonkUnarmedIsDexterity() {
	definition := s.unarmedStrike(s.monkSheet())

	facts := attackActionFacts(definition.Attack, false)

	s.Equal(contributions.Known(abilities.DEX), facts.Ability)
	s.Equal(contributions.Known(true), facts.Melee)
}

// TestInformationFrameCarriesTheObservedStance: every observed pair names a
// stance, the no-side pair included, so the information frame knows each one;
// the frame never claims to be complete, and advantage is not a fact
// information has.
func (s *FrameTestSuite) TestInformationFrameCarriesTheObservedStance() {
	out, err := informationFrame(&informationFrameInput{
		Observed: &encounter.ObservedContextOutput{
			Observer: holdOutRogue,
			Pairs: []encounter.ObservedContextPair{
				{From: holdOutRogue, To: holdOutScout, DistanceCells: 1, Stance: encounter.StanceHostile},
				{From: holdOutScout, To: holdOutLetter, DistanceCells: 2, Stance: encounter.StanceNone},
			},
		},
		Attack:           dagger().Attack,
		Target:           holdOutScout,
		ActorClassLevels: contributions.KnownClassLevels(),
	})
	s.Require().NoError(err)

	frame := out.Frame
	s.Equal(holdOutRogue, frame.Actor)
	s.Equal(contributions.Known(holdOutScout), frame.Target)
	s.False(frame.Complete, "sightings never prove nobody else is there")
	s.Equal(contributions.Unknown[bool](), frame.Action.Advantage)
	s.Equal(contributions.Known(contributions.StanceHostile), frame.Pair(holdOutRogue, holdOutScout).Stance)
	noSide := frame.Pair(holdOutScout, holdOutLetter)
	s.Equal(contributions.Known(contributions.StanceNone), noSide.Stance, "no side is a known fact, never unknown")
	s.Equal(contributions.Known(2.0), noSide.DistanceCells)
}

// frameSpy records the frames the strike hands its rules.
type frameSpy struct {
	offered []contributions.Frame
	damaged []contributions.Frame
}

func (s *FrameTestSuite) watchFrames(bus events.EventBus) *frameSpy {
	spy := &frameSpy{}
	_, err := dnd5eEvents.PostRollOfferChain.On(bus).SubscribeWithChain(s.ctx,
		func(_ context.Context, e *dnd5eEvents.PostRollOfferEvent,
			c chain.Chain[*dnd5eEvents.PostRollOfferEvent],
		) (chain.Chain[*dnd5eEvents.PostRollOfferEvent], error) {
			spy.offered = append(spy.offered, e.Frame.Clone())
			return c, nil
		})
	s.Require().NoError(err)
	_, err = dnd5eEvents.DamageChain.On(bus).SubscribeWithChain(s.ctx,
		func(_ context.Context, e *dnd5eEvents.DamageChainEvent,
			c chain.Chain[*dnd5eEvents.DamageChainEvent],
		) (chain.Chain[*dnd5eEvents.DamageChainEvent], error) {
			spy.damaged = append(spy.damaged, e.Frame.Clone())
			return c, nil
		})
	s.Require().NoError(err)
	return spy
}

// TestStrikeSneakAttackFromExecutionFrame: the rogue's hit on the scout with
// the fighter beside it rolls Sneak Attack, decided from the frame alone.
func (s *FrameTestSuite) TestStrikeSneakAttackFromExecutionFrame() {
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{15}},
		{count: 1, sides: 4, faces: []int{3}},
		{count: 1, sides: 6, faces: []int{5}},
	}}

	out, err := s.resolveCamp(events.NewEventBus(),
		&StrikeInput{AttackerID: holdOutRogue, TargetID: holdOutScout, Definition: dagger(), Roller: roller})
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.True(sneakAttackFired(outcome), "components: %+v", outcome.DamageComponents)
	s.Equal(11, outcome.Damage, "1d4=3, Dexterity 3, Sneak Attack 1d6=5")
}

// grantAdvantage has the fold grant the rogue advantage, as a condition would,
// so the execution frame's advantage is read from a fold that granted it.
func (s *FrameTestSuite) grantAdvantage(bus events.EventBus) {
	_, err := dnd5eEvents.AttackChain.On(bus).SubscribeWithChain(s.ctx,
		func(_ context.Context, e dnd5eEvents.AttackChainEvent,
			c chain.Chain[dnd5eEvents.AttackChainEvent],
		) (chain.Chain[dnd5eEvents.AttackChainEvent], error) {
			if e.AttackerID != holdOutRogue {
				return c, nil
			}
			return c, c.Add(combat.StageConditions, "granted-advantage",
				func(_ context.Context, e dnd5eEvents.AttackChainEvent) (dnd5eEvents.AttackChainEvent, error) {
					e.AdvantageSources = append(e.AdvantageSources, dnd5eEvents.AttackModifierSource{
						SourceRef: refs.Conditions.Dodging(), SourceID: holdOutAlly, Reason: "granted for the test",
					})
					return e, nil
				})
		})
	s.Require().NoError(err)
}
