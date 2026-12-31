// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// SubclassPoolTestSuite holds the pools a subclass row brings: the Light
// and Tempest domains' level 1 rows bring the cleric's reaction uses, and
// [GetPoolsForClassAndSubclass] answers them beside the class's own.
type SubclassPoolTestSuite struct {
	suite.Suite
}

func TestSubclassPoolSuite(t *testing.T) {
	suite.Run(t, new(SubclassPoolTestSuite))
}

// poolsOf is what GetPoolsForClassAndSubclass returns, by key, each held
// once.
func (s *SubclassPoolTestSuite) poolsOf(class Class, sub Subclass, classLevel int) map[coreResources.ResourceKey]PoolRef {
	byKey := make(map[coreResources.ResourceKey]PoolRef)
	for _, pool := range GetPoolsForClassAndSubclass(class, sub, classLevel) {
		_, twice := byKey[pool.Key]
		s.Falsef(twice, "%s/%s level %d: pool %s is held once", class, sub, classLevel, pool.Key)
		byKey[pool.Key] = pool
	}
	return byKey
}

// The Light domain brings warding_flare and the Tempest domain
// wrath_of_the_storm, each sized by the Wisdom modifier (at least 1) and
// filled whole by a long rest, with no short-rest line; neither brings the
// other's, and another domain brings neither.
func (s *SubclassPoolTestSuite) TestTheLightAndTempestDomainsBringTheirReactionsUses() {
	want := func(key coreResources.ResourceKey) PoolRef {
		return PoolRef{
			Key:     key,
			Size:    pools.Amount{From: NumberWisdomModifierAtLeast1},
			Refills: []pools.Refill{{On: wantLongRest, Fill: pools.Amount{All: true}}},
		}
	}
	for _, level := range []int{1, 5, 20} {
		light := s.poolsOf(Cleric, LightDomain, level)
		s.Equal(want("warding_flare"), light["warding_flare"], "light %d", level)
		s.NotContains(light, coreResources.ResourceKey("wrath_of_the_storm"), "light %d", level)

		tempest := s.poolsOf(Cleric, TempestDomain, level)
		s.Equal(want("wrath_of_the_storm"), tempest["wrath_of_the_storm"], "tempest %d", level)
		s.NotContains(tempest, coreResources.ResourceKey("warding_flare"), "tempest %d", level)

		life := s.poolsOf(Cleric, LifeDomain, level)
		s.NotContains(life, coreResources.ResourceKey("warding_flare"), "life %d", level)
		s.NotContains(life, coreResources.ResourceKey("wrath_of_the_storm"), "life %d", level)
	}
	s.Equal(3, sizeAt(s.poolsOf(Cleric, LightDomain, 1)["warding_flare"], Cleric, 1, 1, 3), "Wisdom +3: three uses")
	s.Equal(1, sizeAt(s.poolsOf(Cleric, TempestDomain, 1)["wrath_of_the_storm"], Cleric, 1, 1, -1), "Wisdom -1: one use")
}

// The class's own pools come too, and GetPoolsForLevel stays the class's
// half: it names no subclass pool.
func (s *SubclassPoolTestSuite) TestTheClassPoolsComeWithTheSubclassPools() {
	light := s.poolsOf(Cleric, LightDomain, 1)
	s.Contains(light, coreResources.ResourceKey("hit_dice"))
	s.Equal(len(GetPoolsForLevel(Cleric, 1))+1, len(light), "the class's pools and the domain's one")
	for _, pool := range GetPoolsForLevel(Cleric, 20) {
		s.NotEqual(coreResources.ResourceKey("warding_flare"), pool.Key)
		s.NotEqual(coreResources.ResourceKey("wrath_of_the_storm"), pool.Key)
	}
	s.Equal(GetPoolsForLevel(Fighter, 3), GetPoolsForClassAndSubclass(Fighter, Champion, 3),
		"a subclass row with no pools adds none")
	s.Equal(GetPoolsForLevel(Cleric, 3), GetPoolsForClassAndSubclass(Cleric, "", 3), "no subclass: the class's pools")
}

// A subclass brings its pools only to its own class: a Light domain named
// beside a fighter brings the fighter nothing.
func (s *SubclassPoolTestSuite) TestASubclassOfAnotherClassBringsNothing() {
	s.Equal(GetPoolsForLevel(Fighter, 3), GetPoolsForClassAndSubclass(Fighter, LightDomain, 3))
}

func (s *SubclassPoolTestSuite) TestNoPoolsBeforeLevelOneOrForAnUnknownClass() {
	s.Empty(GetPoolsForClassAndSubclass(Cleric, LightDomain, 0))
	s.Empty(GetPoolsForClassAndSubclass(Class("not_a_class"), LightDomain, 1))
}
