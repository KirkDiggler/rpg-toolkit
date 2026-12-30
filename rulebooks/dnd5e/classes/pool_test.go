// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
)

// PoolRefTestSuite holds the pools a class row brings: each is written as
// data on the row, with a key, one rule for its size and the rest that
// fills it.
type PoolRefTestSuite struct {
	suite.Suite
}

func TestPoolRefSuite(t *testing.T) {
	suite.Run(t, new(PoolRefTestSuite))
}

func (s *PoolRefTestSuite) TestMonkLevelTwoBringsKi() {
	var pools []PoolRef
	for _, grant := range GetGrantsGainedAtLevel(Monk, 2) {
		pools = append(pools, grant.Pools...)
	}

	s.Require().Len(pools, 1, "the monk's level 2 row brings one pool")
	ki := pools[0]
	s.Equal(coreResources.ResourceKey("ki"), ki.Key)
	s.Equal(2, ki.Size.At(2), "ki is the monk level it is asked at")
	s.Equal(3, ki.Size.At(3), "and grows with it")
	s.Equal([]coreResources.ResetType{coreResources.ResetShortRest}, ki.RestoreOn)
}

func (s *PoolRefTestSuite) TestEveryGrantedPoolIsWellFormed() {
	for _, class := range All {
		for _, grant := range GetGrants(class) {
			for _, pool := range grant.Pools {
				s.NotEmptyf(pool.Key, "%s level %d: a pool has a key", class, grant.Level)

				rules := 0
				if pool.Size.Number != 0 {
					rules++
				}
				if pool.Size.ClassLevel {
					rules++
				}
				s.Equalf(1, rules, "%s level %d pool %s: exactly one size rule is set",
					class, grant.Level, pool.Key)

				s.Lenf(pool.RestoreOn, 1, "%s level %d pool %s: exactly one rest fills it",
					class, grant.Level, pool.Key)
			}
		}
	}
}

func (s *PoolRefTestSuite) TestAPoolSizeReadsItsOneRule() {
	s.Equal(4, PoolSize{Number: 4}.At(1), "a fixed size ignores the class level")
	s.Equal(4, PoolSize{Number: 4}.At(9))
	s.Equal(7, PoolSize{ClassLevel: true}.At(7), "a class-level size is the level asked at")
}

func (s *PoolRefTestSuite) TestMergeGrantsCarriesPools() {
	merged := MergeGrants(GetGrantsForLevel(Monk, 2))

	s.Require().NotNil(merged)
	s.Require().Len(merged.Pools, 1)
	s.Equal(coreResources.ResourceKey("ki"), merged.Pools[0].Key)
}
