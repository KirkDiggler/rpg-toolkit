// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type PureLoadTestSuite struct {
	suite.Suite

	ctx context.Context
}

func (s *PureLoadTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *PureLoadTestSuite) sheet() *Data {
	return &Data{
		ID:   "skel-load",
		Name: "Skeleton",
		Ref:  refs.Monsters.Skeleton(),
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10,
			abilities.DEX: 14,
			abilities.CON: 15,
			abilities.INT: 6,
			abilities.WIS: 8,
			abilities.CHA: 5,
		},
		HitPoints:        9,
		MaxHitPoints:     13,
		ArmorClass:       13,
		ProficiencyBonus: 2,
		Speed:            SpeedData{Walk: 30},
		Senses:           SensesData{PassivePerception: 9},
		Actions: []combatActions.Definition{{
			Ref:  *refs.Weapons.Shortsword(),
			Name: "shortsword",
			Attack: &combatActions.AttackProfile{
				Category:    combatActions.AttackCategoryWeapon,
				Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
				AttackBonus: 4,
				Damage:      []damage.Damage{{Dice: "1d6", Type: damage.Piercing, FlatBonus: 2}},
			},
		}},
		Proficiencies: []ProficiencyData{{Skill: "stealth", Bonus: 4}},
		Statuses: []status.Data{{ID: refs.MonsterTraits.Immunity().ID, Link: "trait-immunity",
			With: map[string]any{"type": "poison"}}},
		Targeting: TargetLowestHP,
	}
}

func (s *PureLoadTestSuite) marshal(d *Data) string {
	raw, err := json.Marshal(d)
	s.Require().NoError(err)

	return string(raw)
}

// Data in, the same data out, with no bus in the call — actions and statuses included.
func (s *PureLoadTestSuite) TestRoundTripsByteIdenticalWithNoBus() {
	data := s.sheet()

	m, err := Load(s.ctx, data)
	s.Require().NoError(err)

	s.Require().Equal(s.marshal(data), s.marshal(m.ToData()))
}

func (s *PureLoadTestSuite) TestActionsReturnsDeepClones() {
	m, err := Load(s.ctx, s.sheet())
	s.Require().NoError(err)

	actions := m.Actions()
	s.Require().NotEmpty(actions)
	actions[0].Name = "changed"
	actions[0].Attack.Damage[0].Dice = "9d9"
	actions[0].Ref.ID = "changed"

	fresh := m.Actions()
	s.Equal("shortsword", fresh[0].Name)
	s.Equal("1d6", fresh[0].Attack.Damage[0].Dice)
	s.Equal("shortsword", fresh[0].Ref.ID)
	s.Equal(s.sheet().Actions, m.ToData().Actions)
}

func (s *PureLoadTestSuite) TestAddActionRejectsInvalidOpaqueConditionParameters() {
	m, err := Load(s.ctx, &Data{
		ID:           "bad-action-monster",
		Name:         "Bad Action Monster",
		HitPoints:    5,
		MaxHitPoints: 5,
		ArmorClass:   10,
	})
	s.Require().NoError(err)

	err = m.AddAction(combatActions.Definition{
		Ref:  *refs.Weapons.Shortsword(),
		Name: "Bad Shortsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Damage:      []damage.Damage{{Dice: "1d6", Type: damage.Piercing}},
			OnHit: []combatActions.ConditionApplication{{
				Ref:        *refs.Conditions.Prone(),
				Parameters: json.RawMessage(`{"duration":`),
			}},
		},
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "invalid monster action")
	s.Contains(err.Error(), "parameters")
	s.Empty(m.Actions())
}

func (s *PureLoadTestSuite) TestLegacyLoadDropsTheConditions() {
	data := s.sheet()
	data.Conditions = []json.RawMessage{json.RawMessage(`{"ref":{"module":"dnd5e","type":"conditions","id":"prone"}}`)}
	m, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)

	s.Require().Empty(m.ToData().Conditions)
}

func (s *PureLoadTestSuite) TestLoadAppliesNothing() {
	m, err := Load(s.ctx, s.sheet())
	s.Require().NoError(err)

	s.Require().Nil(m.bus, "a pure load holds no bus")
	s.Require().Empty(m.subscriptionIDs, "a pure load subscribes to nothing")
}

// A monster holds statuses: the strict load refuses any condition blob, and
// the error names the ref the blob gives.
func (s *PureLoadTestSuite) TestStrictLoadRefusesACondition() {
	data := s.sheet()
	data.Conditions = append(data.Conditions, json.RawMessage(`{"ref":{"module":"dnd5e","type":"conditions","id":"prone"}}`))

	_, err := Load(s.ctx, data)

	s.Require().ErrorIs(err, ErrHoldsCondition)
	s.Require().Contains(err.Error(), "dnd5e:conditions:prone")
}

// A blob too broken to name a ref is refused as an unreadable condition,
// with its index, rather than an empty ref.
func (s *PureLoadTestSuite) TestStrictLoadRefusesAnUnreadableCondition() {
	data := s.sheet()
	data.Conditions = append(data.Conditions, json.RawMessage(`{"ref":`))

	_, err := Load(s.ctx, data)

	s.Require().ErrorIs(err, ErrHoldsCondition)
	s.Require().Contains(err.Error(), "an unreadable condition 0")
	s.Require().NotContains(err.Error(), "(::)")
}

func (s *PureLoadTestSuite) TestLoadRejectsNilData() {
	_, err := Load(s.ctx, nil)

	s.Require().Error(err)
}

// Two fields of Data survive no loader: a monster has nowhere to hold features
// or inventory and ToData does not write them. Pinned so the round-trip
// guarantee above is read with its actual scope.
func (s *PureLoadTestSuite) TestKnownRoundTripGaps() {
	data := s.sheet()
	data.Features = []json.RawMessage{json.RawMessage(`{"ref":"whatever"}`)}
	data.Inventory = []InventoryItemData{{ID: "potion", Name: "Potion", Quantity: 1}}

	m, err := Load(s.ctx, data)
	s.Require().NoError(err)

	out := m.ToData()
	s.Require().Empty(out.Features, "Features has no home on a monster")
	s.Require().Empty(out.Inventory, "Inventory has no home on a monster")
}

// The meter is persisted for the reason SneakAttackData gives for its own
// once-per-turn field: every call reconstructs the sheet from JSON, so a
// runtime-only bool resets on each RPC and meters nothing at all.
func (s *PureLoadTestSuite) TestASpentReactionSurvivesTheRoundTrip() {
	data := s.sheet()
	data.Economy = &combat.ActionEconomy{ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 0}

	m, err := Load(s.ctx, data)
	s.Require().NoError(err)

	s.False(m.CanReact(), "a monster reloaded mid-turn has already spent it")
	s.Equal(0, m.ToData().SlotsLeft(coreCombat.ActionReaction), "and writes it back out")
}

// The absent field reads as a full meter, which is what every blob written
// before this field existed says.
func (s *PureLoadTestSuite) TestAnOlderBlobWithNoMeterHasItsReaction() {
	m, err := Load(s.ctx, s.sheet())
	s.Require().NoError(err)

	s.True(m.CanReact())
	s.Equal(1, m.ToData().SlotsLeft(coreCombat.ActionReaction))
}

// What a monster is worth is authored, so it has to survive storage: a sheet
// reloaded between the encounter's start and the monster's fall must still
// know what the party earns for it.
func (s *PureLoadTestSuite) TestAuthoredExperienceSurvivesTheRoundTrip() {
	cases := []struct {
		name       string
		experience int
	}{
		{name: "the SRD value for a CR 1/4 block", experience: 50},
		{name: "a monster worth nothing", experience: 0},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			data := s.sheet()
			data.Experience = tc.experience

			m, err := Load(s.ctx, data)
			s.Require().NoError(err)

			s.Equal(tc.experience, m.Experience())
			s.Equal(tc.experience, m.ToData().Experience)
			s.Equal(s.marshal(data), s.marshal(m.ToData()))
		})
	}
}

// Zero is the honest answer and not an absent value waiting for a default: the
// proficiency bonus beside it reads an unstated 0 as 2, and experience
// deliberately does not.
func (s *PureLoadTestSuite) TestAnUnauthoredWorthIsNothingRatherThanADefault() {
	data := s.sheet()

	m, err := Load(s.ctx, data)
	s.Require().NoError(err)

	s.Zero(m.Experience(), "nothing grants a monster a worth it was not given")
	s.NotContains(s.marshal(m.ToData()), `"experience"`,
		"and an unstated worth stays absent from the blob")
}

// New is the other way a monster gets built, and a worth stated on the Config
// has to reach ToData by the same route the loaded one does.
func (s *PureLoadTestSuite) TestAConfiguredWorthReachesTheData() {
	m := New(Config{ID: "goblin-1", Name: "Goblin", HP: 7, AC: 15, Experience: 50})

	s.Equal(50, m.Experience())
	s.Equal(50, m.ToData().Experience)
}

// MonsterKeeperTestSuite drives every row of the monster keeper's
// subscription table. Each one fails outright for a keeper whose Apply
// subscribes nothing, which is what this suite is for: the wiring is invisible,
// so a missing row shows up only as behaviour that quietly stopped happening.
type MonsterKeeperTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
	mon *Monster
}

func (s *MonsterKeeperTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()

	m, err := Load(s.ctx, &Data{
		ID:           "skel-keeper",
		Name:         "Skeleton",
		HitPoints:    10,
		MaxHitPoints: 13,
		ArmorClass:   13,
	})
	s.Require().NoError(err)
	s.Require().NoError(m.SheetKeeper().Apply(s.ctx, s.bus))

	s.mon = m
}

func (s *MonsterKeeperTestSuite) TestDamageReceivedMovesHitPoints() {
	err := dnd5eEvents.DamageReceivedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.DamageReceivedEvent{
		TargetID: s.mon.GetID(),
		Amount:   4,
	})

	s.Require().NoError(err)
	s.Require().Equal(6, s.mon.HP())
	s.Require().True(s.mon.IsDirty(), "a monster that took damage needs saving")
}

func (s *MonsterKeeperTestSuite) TestHealingReceivedMovesHitPoints() {
	err := dnd5eEvents.HealingReceivedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: s.mon.GetID(),
		Amount:   2,
	})

	s.Require().NoError(err)
	s.Require().Equal(12, s.mon.HP())
	s.Require().True(s.mon.IsDirty())
}

// validMonsterHealingCalculation builds a valid sourced healing calculation:
// one 1d10 trace plus the Fighter-level modifier, totalling 7.
func validMonsterHealingCalculation() *dnd5eEvents.RollCalculation {
	modifier := 1
	return &dnd5eEvents.RollCalculation{
		Components: []dnd5eEvents.RollComponent{
			{
				Source: dnd5eEvents.RollSource{
					Ref: refs.Features.SecondWind(), Name: "Second Wind", SourceID: "healer-1",
				},
				Dice: &dnd5eEvents.DiceTrace{
					Notation:      "1d10",
					DieSize:       10,
					OriginalRolls: []int{6},
					FinalRolls:    []int{6},
					Subtotal:      6,
				},
			},
			{
				Source: dnd5eEvents.RollSource{
					Ref: refs.Classes.Fighter(), Name: "Fighter", Label: "Fighter level",
				},
				Modifier: &modifier,
			},
		},
		Total: 7,
	}
}

func (s *MonsterKeeperTestSuite) TestHealingReceivedCarriesCalculationToApplied() {
	calculation := validMonsterHealingCalculation()

	var got *dnd5eEvents.HealingAppliedEvent
	_, err := dnd5eEvents.HealingAppliedTopic.On(s.bus).Subscribe(
		s.ctx, func(_ context.Context, event dnd5eEvents.HealingAppliedEvent) error {
			got = &event
			return nil
		})
	s.Require().NoError(err)

	err = dnd5eEvents.HealingReceivedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID:    s.mon.GetID(),
		Amount:      7,
		SourceRef:   refs.Features.SecondWind(),
		SourceName:  "Second Wind",
		Calculation: calculation,
	})

	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().Equal(7, got.Requested)
	s.Require().Equal(3, got.Applied, "10/13 heals to the 13 cap")
	s.Require().Equal(10, got.HPBefore)
	s.Require().Equal(13, got.HPAfter)
	s.Require().NotNil(got.Calculation)
	s.Require().Equal(calculation, got.Calculation)
	s.Require().NotSame(calculation, got.Calculation, "the applied fact owns its calculation")

	calculation.Components[0].Dice.FinalRolls[0] = 9
	calculation.Total = 14
	s.Require().Equal(7, got.Calculation.Total,
		"mutating the received calculation cannot rewrite the applied total")
	s.Require().Equal([]int{6}, got.Calculation.Components[0].Dice.FinalRolls,
		"mutating the received calculation cannot rewrite the applied faces")
}

func (s *MonsterKeeperTestSuite) TestHealingReceivedRejectsInvalidCalculation() {
	testCases := []struct {
		name        string
		amount      int
		calculation *dnd5eEvents.RollCalculation
	}{
		{
			name:        "amount does not match calculation total",
			amount:      8,
			calculation: validMonsterHealingCalculation(), // total 7
		},
		{
			name:        "calculation has no components",
			amount:      7,
			calculation: &dnd5eEvents.RollCalculation{Total: 7},
		},
		{
			name:   "calculation arithmetic disagrees with its components",
			amount: 9,
			calculation: func() *dnd5eEvents.RollCalculation {
				calc := validMonsterHealingCalculation()
				calc.Total = 9 // components sum to 7
				return calc
			}(),
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			published := 0
			_, err := dnd5eEvents.HealingAppliedTopic.On(s.bus).Subscribe(
				s.ctx, func(_ context.Context, _ dnd5eEvents.HealingAppliedEvent) error {
					published++
					return nil
				})
			s.Require().NoError(err)

			err = dnd5eEvents.HealingReceivedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.HealingReceivedEvent{
				TargetID:    s.mon.GetID(),
				Amount:      tc.amount,
				SourceRef:   refs.Features.SecondWind(),
				SourceName:  "Second Wind",
				Calculation: tc.calculation,
			})

			s.Require().Error(err, "an invalid calculation is refused")
			s.Require().Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err))
			s.Zero(published, "no applied fact precedes validation")
			s.Equal(10, s.mon.HP(), "HP is untouched")
			s.False(s.mon.IsDirty(), "the sheet is not dirtied")
		})
	}
}

func (s *MonsterKeeperTestSuite) TestEventsForOtherMonstersAreIgnored() {
	err := dnd5eEvents.DamageReceivedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.DamageReceivedEvent{
		TargetID: "someone-else",
		Amount:   4,
	})

	s.Require().NoError(err)
	s.Require().Equal(10, s.mon.HP())
	s.Require().False(s.mon.IsDirty())
}

func (s *MonsterKeeperTestSuite) TestRemoveStopsTheMonsterListening() {
	s.Require().NoError(s.mon.SheetKeeper().Remove(s.ctx, s.bus))

	err := dnd5eEvents.DamageReceivedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.DamageReceivedEvent{
		TargetID: s.mon.GetID(),
		Amount:   4,
	})

	s.Require().NoError(err)
	s.Require().Equal(10, s.mon.HP())
	s.Require().Empty(s.mon.subscriptionIDs)
}

func (s *MonsterKeeperTestSuite) TestApplyingTwiceIsRefused() {
	s.Require().Error(s.mon.SheetKeeper().Apply(s.ctx, s.bus))
}

// spendReaction publishes the bill a reacting condition publishes, addressed
// to whichever member the caller names.
func (s *MonsterKeeperTestSuite) spendReaction(memberID string) {
	s.Require().NoError(dnd5eEvents.SpendRequestedTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.SpendRequestedEvent{
			MemberID:   memberID,
			ActionType: coreCombat.ActionReaction,
			Amount:     1,
			SourceRef:  refs.Conditions.OpportunityAttack(),
		}))
}

// A monster has exactly one reaction, and this keeper is what meters it.
//
// The bill used to pass a monster by: the keeper had no row for the topic, so
// a wolf could swing an opportunity attack every time anybody moved. Kirk
// ruled it on 2026-09-11 — "monsters should have reaction and it should
// replace that used once hack" — because Dissonant Whispers spends a monster's
// reaction from outside any condition the monster carries, and there was
// nothing for it to spend.
func (s *MonsterKeeperTestSuite) TestASpentReactionIsMeteredOnThisSheet() {
	markSaved(s.mon)
	s.Require().True(s.mon.CanReact(), "a monster starts its turn with its reaction")

	s.spendReaction(s.mon.GetID())

	s.False(s.mon.CanReact(), "the bill lands on the sheet that has to pay it")
	s.True(s.mon.IsDirty(), "a spent reaction that is not written down is not spent")
}

// Every sheet hears the bill; only one of them is the one being billed.
func (s *MonsterKeeperTestSuite) TestAReactionSomebodyElseSpentIsNotThisMonstersBill() {
	markSaved(s.mon)

	s.spendReaction("someone-else")

	s.True(s.mon.CanReact())
	s.False(s.mon.IsDirty())
}

// Only the reaction is metered here. A monster has no action and no bonus
// action to run out of, so a request for one is not this sheet's business and
// must not quietly empty the one meter it does keep.
func (s *MonsterKeeperTestSuite) TestASpentActionIsNotTheReactionMeter() {
	markSaved(s.mon)

	s.Require().NoError(dnd5eEvents.SpendRequestedTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.SpendRequestedEvent{
			MemberID:   s.mon.GetID(),
			ActionType: coreCombat.ActionStandard,
			Amount:     1,
		}))

	s.True(s.mon.CanReact())
	s.False(s.mon.IsDirty())
}

// TURN START, NOT TURN END. A reaction is spent on somebody else's turn, so a
// meter cleared at the end of its holder's turn would be full again for the
// whole window it governs. 2014 PHB: "you regain a spent reaction at the start
// of each of your turns."
func (s *MonsterKeeperTestSuite) TestTheReactionComesBackAtThisMonstersTurnStart() {
	s.spendReaction(s.mon.GetID())
	s.Require().False(s.mon.CanReact())
	markSaved(s.mon)

	s.Require().NoError(dnd5eEvents.TurnStartTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.TurnStartEvent{SubjectID: s.mon.GetID(), Round: 2}))

	s.True(s.mon.CanReact())
	s.True(s.mon.IsDirty(), "a refreshed meter is a sheet worth saving")
}

// Somebody ELSE's turn beginning is exactly the window a reaction is spent in.
// Refreshing on it would make the meter meaningless.
func (s *MonsterKeeperTestSuite) TestAnotherSubjectsTurnStartLeavesTheMeterSpent() {
	s.spendReaction(s.mon.GetID())
	markSaved(s.mon)

	s.Require().NoError(dnd5eEvents.TurnStartTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.TurnStartEvent{SubjectID: "someone-else", Round: 2}))

	s.False(s.mon.CanReact())
	s.False(s.mon.IsDirty(), "a turn start that changed nothing is not a write")
}

// A turn start with nothing to clear is not a write either. A boundary runs
// for every participant of every round, so marking unconditionally would flag
// every monster in the fight dirty on every turn of it.
func (s *MonsterKeeperTestSuite) TestATurnStartWithAFullMeterWritesNothing() {
	markSaved(s.mon)

	s.Require().NoError(dnd5eEvents.TurnStartTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.TurnStartEvent{SubjectID: s.mon.GetID(), Round: 2}))

	s.True(s.mon.CanReact())
	s.False(s.mon.IsDirty())
}

// THE TURN START IS THE ONLY RESET, and a rest is not a second one.
//
// The flag this meter replaced cleared on a long rest as well, so the row is
// an obvious thing to re-add. It would have no caller: every publisher of
// RestEvent is a character verb naming a character, so no rest in this
// rulebook can carry a monster's id. This pins the absence so the row is not
// put back without the publisher that would make it mean something.
func (s *MonsterKeeperTestSuite) TestARestDoesNotGiveAMonsterItsReactionBack() {
	s.spendReaction(s.mon.GetID())
	markSaved(s.mon)

	for _, restType := range []coreResources.ResetType{
		coreResources.ResetShortRest, coreResources.ResetLongRest,
	} {
		s.Require().NoError(dnd5eEvents.RestTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.RestEvent{
			RestType:    restType,
			CharacterID: s.mon.GetID(),
		}))
		s.False(s.mon.CanReact(), "%s", restType)
		s.False(s.mon.IsDirty(), "%s: a sheet that did not change is not a write", restType)
	}

	s.Require().NoError(dnd5eEvents.TurnStartTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.TurnStartEvent{SubjectID: s.mon.GetID(), Round: 2}))
	s.True(s.mon.CanReact(), "the monster's own turn start is what gives it back")
}

func TestPureLoadSuite(t *testing.T) {
	suite.Run(t, new(PureLoadTestSuite))
}

func TestMonsterKeeperSuite(t *testing.T) {
	suite.Run(t, new(MonsterKeeperTestSuite))
}
