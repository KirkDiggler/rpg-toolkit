// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

type SkeletonTestSuite struct {
	suite.Suite
}

func TestSkeletonSuite(t *testing.T) {
	suite.Run(t, new(SkeletonTestSuite))
}

func (s *SkeletonTestSuite) TestNewSkeleton() {
	skeleton := NewSkeleton("skeleton-1")

	s.Require().NotNil(skeleton)
	s.Assert().Equal("skeleton-1", skeleton.GetID())
	s.Assert().Equal("Skeleton", skeleton.Name())

	// Check stats
	s.Assert().Equal(13, skeleton.HP())
	s.Assert().Equal(13, skeleton.MaxHP())
	s.Assert().Equal(13, skeleton.AC())

	// Check ability scores
	scores := skeleton.AbilityScores()
	s.Assert().Equal(10, scores[abilities.STR])
	s.Assert().Equal(14, scores[abilities.DEX])
	s.Assert().Equal(15, scores[abilities.CON])
	s.Assert().Equal(6, scores[abilities.INT])
	s.Assert().Equal(8, scores[abilities.WIS])
	s.Assert().Equal(5, scores[abilities.CHA])

	// Check speed
	speed := skeleton.Speed()
	s.Assert().Equal(30, speed.Walk)

	// Check actions - should have shortsword and shortbow, melee first
	actions := skeleton.Actions()
	s.Require().Len(actions, 2)
	s.Equal(refs.Weapons.Shortsword(), &actions[0].Ref)
	s.Equal(refs.Weapons.Shortbow(), &actions[1].Ref)
}

func (s *SkeletonTestSuite) TestWeaponDefinitionsHaveDistinctIdentityAndDelivery() {
	actions := NewSkeleton("skeleton-1").Actions()
	s.Require().Len(actions, 2)

	shortsword := actions[0]
	s.Equal(refs.Weapons.Shortsword(), &shortsword.Ref)
	s.Equal("Shortsword", shortsword.Name)
	s.Require().NotNil(shortsword.Attack)
	s.Equal(&combatActions.MeleeDelivery{ReachFeet: 5}, shortsword.Attack.Delivery.Melee)
	s.Nil(shortsword.Attack.Delivery.Ranged)

	shortbow := actions[1]
	s.Equal(refs.Weapons.Shortbow(), &shortbow.Ref)
	s.Equal("Shortbow", shortbow.Name)
	s.Require().NotNil(shortbow.Attack)
	s.Equal(&combatActions.RangedDelivery{NormalFeet: 80, LongFeet: 320}, shortbow.Attack.Delivery.Ranged)
	s.Nil(shortbow.Attack.Delivery.Melee)
	s.NotEqual(shortsword.Ref, shortbow.Ref)
}

func (s *SkeletonTestSuite) TestSkeletonTraits() {
	skeleton := NewSkeleton("skeleton-1")
	s.Require().NotNil(skeleton)

	// Verify basic trait expectations via stats
	scores := skeleton.AbilityScores()
	s.Assert().Equal(15, scores[abilities.CON], "skeletons have good CON")
	s.Assert().Equal(5, scores[abilities.CHA], "skeletons have very low CHA")
}

// TestSkeletonTraitsLoadedFromData proves the vulnerability and immunity survive the save: loaded back from its data, the
// monster holds the statuses it was made with, each filling intact.
func (s *SkeletonTestSuite) TestSkeletonTraitsLoadedFromData() {
	ctx := context.Background()

	made := NewSkeleton("skeleton-1")
	data := made.ToData()
	s.Require().NotEmpty(data.Statuses)

	loaded, err := monster.LoadFromData(ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	defer func() { _ = loaded.Cleanup(ctx) }()

	s.Equal(data.Statuses, loaded.ToData().Statuses)
}
