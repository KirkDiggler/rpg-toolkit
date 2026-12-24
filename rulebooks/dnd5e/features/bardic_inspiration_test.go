package features

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

type BardicInspirationTestSuite struct {
	suite.Suite
	ctx     context.Context
	bus     events.EventBus
	feature *BardicInspiration
}

func (s *BardicInspirationTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	s.feature = NewBardicInspiration()
}

func (s *BardicInspirationTestSuite) bard(uses int) *StubEntity {
	return &StubEntity{
		id:        "bard-1",
		resources: map[coreResources.ResourceKey]int{resources.Inspiration: uses},
	}
}

func (s *BardicInspirationTestSuite) TestItIsABonusActionNamedForThePlayer() {
	s.Equal(coreCombat.ActionBonus, s.feature.ActionType())
	s.Equal(refs.Features.BardicInspiration(), s.feature.Ref())
	s.Equal(InspirationName, s.feature.Name())
}

// TestBardicInspirationGivesTheDieToTheTarget is #397's first done-when, as a
// description: one use and a bonus action, and the inspired status with its
// die lands on ANOTHER creature, never the bard. Who gave it is the courier's
// to fill; the rulebook game takes the giving with it.
func (s *BardicInspirationTestSuite) TestBardicInspirationGivesTheDieToTheTarget() {
	definition, err := s.feature.Definition(s.bard(3))

	s.Require().NoError(err)
	s.Equal(*refs.Features.BardicInspiration(), definition.Ref)
	s.Equal(InspirationName, definition.Name)
	s.Require().NotNil(definition.Cost)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, definition.Cost.Slots)
	s.Equal(map[coreResources.ResourceKey]int{resources.Inspiration: 1}, definition.Cost.Pools)
	s.Require().NotNil(definition.Effect)
	s.Equal(actions.EffectOther, definition.Effect.To, "the die lands on another creature")
	s.Equal(&actions.StatusGiving{ID: "inspired", With: map[string]any{"die": InspirationDie}}, definition.Effect.Status)
	s.Require().NoError(definition.Validate())
	_, onUser := definition.RulebookStatusOnUser()
	s.False(onUser, "the bard holds nothing she could already hold")

	given, err := giveFromDescription(s.T(), definition, map[string]any{"giver": "bard-1"})
	s.Require().NoError(err, "the rulebook's inspired takes the die")
	s.Equal("inspired", given.ID)
	s.Equal(map[string]any{"die": "1d6", "giver": "bard-1"}, given.With)
}

// TestAnEmptyPoolStillGetsADescriptionAndTheRowReadsUnavailable: a want of a
// use is the gate's to refuse, and CanActivate greys the row out.
func (s *BardicInspirationTestSuite) TestAnEmptyPoolStillGetsADescriptionAndTheRowReadsUnavailable() {
	owner := s.bard(0)

	s.Require().Error(s.feature.CanActivate(s.ctx, owner, FeatureInput{}))
	definition, err := s.feature.Definition(owner)
	s.Require().NoError(err)
	s.NotNil(definition)
}

// TestCanActivateSaysNothingAboutTheTarget pins the reason CanActivate does not
// check one: Afford calls it with an EMPTY input on every compile, and a target
// check there would report every bard as unable to inspire anybody, always.
func (s *BardicInspirationTestSuite) TestCanActivateSaysNothingAboutTheTarget() {
	s.Require().NoError(s.feature.CanActivate(s.ctx, s.bard(1), FeatureInput{}))
}

// TestTheFeaturesOwnCodeRefusesAndTouchesNothing: Bardic Inspiration is used
// from its description; its Activate spends nothing.
func (s *BardicInspirationTestSuite) TestTheFeaturesOwnCodeRefusesAndTouchesNothing() {
	owner := s.bard(2)

	err := s.feature.Activate(s.ctx, owner, FeatureInput{Bus: s.bus, Target: &StubEntity{id: "fighter-1"}})

	s.Require().Error(err)
	s.True(errors.Is(err, ErrUsedFromItsDescription), "got %v", err)
	s.Equal(2, owner.resources[resources.Inspiration], "nothing spent")
}

func (s *BardicInspirationTestSuite) TestRoundTripsThroughJSON() {
	raw, err := s.feature.ToJSON()
	s.Require().NoError(err)

	loaded, err := LoadJSON(raw)
	s.Require().NoError(err)
	s.Equal(refs.Features.BardicInspiration().String(), loaded.Ref().String())
	s.Equal(InspirationName, loaded.Name())
	s.Equal(coreCombat.ActionBonus, loaded.ActionType())
}

func (s *BardicInspirationTestSuite) TestStatusReportsTheOwnersPool() {
	out, err := s.feature.Status(&StatusInput{Owner: stubPoolOwner{current: 1, maximum: 3}})
	s.Require().NoError(err)
	s.Require().NotNil(out.Status.Resource)
	s.Equal(resources.Inspiration, out.Status.Resource.Key)
	s.Equal(1, out.Status.Resource.Current)
	s.Equal(3, out.Status.Resource.Maximum)
}

func (s *BardicInspirationTestSuite) TestStatusRefusesAnOwnerWithoutThePool() {
	_, err := s.feature.Status(&StatusInput{Owner: stubPoolOwner{missing: true}})
	s.Require().Error(err)
	_, err = s.feature.Status(nil)
	s.Require().Error(err)
}

// stubPoolOwner answers the one question Status asks.
type stubPoolOwner struct {
	current, maximum int
	missing          bool
}

func (o stubPoolOwner) ResourceStatus(_ coreResources.ResourceKey) (int, int, bool) {
	if o.missing {
		return 0, 0, false
	}
	return o.current, o.maximum, true
}

var _ core.Entity = (*StubEntity)(nil)

func TestBardicInspirationSuite(t *testing.T) {
	suite.Run(t, new(BardicInspirationTestSuite))
}
