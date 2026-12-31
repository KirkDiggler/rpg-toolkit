// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// PressBehindTheListSuite holds what a listed feature's press does once it
// is in play ([inPlayPress]): written and tested now, reached only when the
// feature leaves the not-in-play list.
type PressBehindTheListSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func TestPressBehindTheListSuite(t *testing.T) { suite.Run(t, new(PressBehindTheListSuite)) }

func (s *PressBehindTheListSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func (s *PressBehindTheListSuite) feature(ref *core.Ref) inPlayPress {
	out, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), CharacterID: "stocked"})
	s.Require().NoError(err)
	pressed, ok := out.Feature.(inPlayPress)
	s.Require().True(ok, "%s has a press behind the list", ref.ID)
	return pressed
}

// Flurry of Blows: a monk with ki who has taken the Attack action may press,
// and the press spends 1 ki and banks two flurry strikes.
func (s *PressBehindTheListSuite) TestFlurryOfBlowsSpendsOneKiAndBanksTwoStrikes() {
	flurry := s.feature(refs.Features.FlurryOfBlows())
	owner := newWellStockedOwner()

	s.Require().NoError(flurry.canPress(s.ctx, owner, FeatureInput{}))
	s.Require().NoError(flurry.press(s.ctx, owner, FeatureInput{}))

	s.Equal(4, owner.ki)
	s.Equal(2, owner.CapacityLeft(combat.CapacityFlurryStrike))
}

// Flurry of Blows comes immediately after the Attack action (2014): a monk
// who has not taken it this turn holds no record of it, and is refused in
// player words, and nothing is spent. A Martial Arts bonus attack held
// without the record does not stand in for it.
func (s *PressBehindTheListSuite) TestFlurryOfBlowsIsRefusedBeforeTheAttackAction() {
	flurry := s.feature(refs.Features.FlurryOfBlows())
	owner := newWellStockedOwner()
	owner.capacity = map[combat.CapacityType]int{combat.CapacityMartialArtsBonusAttack: 1}

	err := flurry.canPress(s.ctx, owner, FeatureInput{})
	s.Require().Error(err)
	s.Equal(rpgerr.CodePrerequisiteNotMet, rpgerr.GetCode(err))
	s.Equal("Flurry of Blows comes right after you take the Attack action this turn", err.Error())

	s.Require().Error(flurry.press(s.ctx, owner, FeatureInput{}))
	s.Equal(5, owner.ki)
	s.Zero(owner.CapacityLeft(combat.CapacityFlurryStrike))
}

// The press reads the record of the Attack action, not the Martial Arts
// bonus attack it may also bank (rpg-toolkit#3239's review): a monk who took
// the Attack action with darts, in armour or with a shield banks no Martial
// Arts bonus attack, and may still press.
func (s *PressBehindTheListSuite) TestFlurryOfBlowsReadsTheAttackActionNotTheMartialArtsBank() {
	flurry := s.feature(refs.Features.FlurryOfBlows())
	owner := newWellStockedOwner()
	owner.capacity = map[combat.CapacityType]int{combat.CapacityAttackActionTaken: 1}

	s.Require().NoError(flurry.canPress(s.ctx, owner, FeatureInput{}))
	s.Require().NoError(flurry.press(s.ctx, owner, FeatureInput{}))
	s.Equal(2, owner.CapacityLeft(combat.CapacityFlurryStrike))
	s.Equal(1, owner.CapacityLeft(combat.CapacityAttackActionTaken), "the record is read, never spent")
}

// With no ki the press is refused as exhausted, and nothing is banked.
func (s *PressBehindTheListSuite) TestFlurryOfBlowsWithoutKiIsRefused() {
	flurry := s.feature(refs.Features.FlurryOfBlows())
	owner := newWellStockedOwner()
	owner.ki = 0

	err := flurry.canPress(s.ctx, owner, FeatureInput{})
	s.Require().Error(err)
	s.Equal(rpgerr.CodeResourceExhausted, rpgerr.GetCode(err))
	s.Require().Error(flurry.press(s.ctx, owner, FeatureInput{}))
	s.Zero(owner.CapacityLeft(combat.CapacityFlurryStrike))
}

// Deflect Missiles (toolkit#1992): the deflection reduces by 1d10 +
// Dexterity modifier + monk level, asked of the owner when the reaction is
// taken.
func (s *PressBehindTheListSuite) TestDeflectionAsksTheOwnerAtThePress() {
	deflect := s.feature(refs.Features.DeflectMissiles())
	var heard []dnd5eEvents.DeflectMissilesTriggerEvent
	_, err := dnd5eEvents.DeflectMissilesTriggerTopic.On(s.bus).Subscribe(s.ctx,
		func(_ context.Context, event dnd5eEvents.DeflectMissilesTriggerEvent) error {
			heard = append(heard, event)
			return nil
		})
	s.Require().NoError(err)

	three := newWellStockedOwner()
	three.level, three.dex = 3, 16
	seven := newWellStockedOwner()
	seven.level, seven.dex = 7, 18
	s.Require().NoError(deflect.press(s.ctx, three, FeatureInput{Bus: s.bus, Roller: fixedRoll(4)}))
	s.Require().NoError(deflect.press(s.ctx, seven, FeatureInput{Bus: s.bus, Roller: fixedRoll(4)}))

	s.Require().Len(heard, 2)
	s.Equal(4+3+3, heard[0].Reduction, "1d10 (4) + DEX 16 (+3) + monk 3")
	s.Equal(4+4+7, heard[1].Reduction, "1d10 (4) + DEX 18 (+4) + monk 7")
	s.Equal("stocked", heard[0].CharacterID)
	s.Equal(refs.Features.DeflectMissiles().ID, heard[0].Source)
}

// An owner with no monk levels is refused: the reduction cannot be
// computed and nothing is published.
func (s *PressBehindTheListSuite) TestDeflectionRefusesAnOwnerWithNoMonkLevels() {
	deflect := s.feature(refs.Features.DeflectMissiles())
	published := 0
	_, err := dnd5eEvents.DeflectMissilesTriggerTopic.On(s.bus).Subscribe(s.ctx,
		func(context.Context, dnd5eEvents.DeflectMissilesTriggerEvent) error { published++; return nil })
	s.Require().NoError(err)
	noMonk := newWellStockedOwner()
	noMonk.level = 0

	s.Error(deflect.canPress(s.ctx, noMonk, FeatureInput{}))
	s.Error(deflect.press(s.ctx, noMonk, FeatureInput{Bus: s.bus}))
	s.Zero(published)
}

// The catch-and-throw publishes its event for the game server to resolve.
func (s *PressBehindTheListSuite) TestThrowPublishesTheThrowEvent() {
	deflect := s.feature(refs.Features.DeflectMissiles())
	var received *dnd5eEvents.DeflectMissilesThrowEvent
	_, err := dnd5eEvents.DeflectMissilesThrowTopic.On(s.bus).Subscribe(s.ctx,
		func(_ context.Context, event dnd5eEvents.DeflectMissilesThrowEvent) error {
			received = &event
			return nil
		})
	s.Require().NoError(err)

	s.Require().NoError(deflect.press(s.ctx, newWellStockedOwner(), FeatureInput{Bus: s.bus, Action: DeflectMissilesThrow}))

	s.Require().NotNil(received)
	s.Equal("stocked", received.CharacterID)
	s.Equal(refs.Features.DeflectMissiles().ID, received.Source)
}
