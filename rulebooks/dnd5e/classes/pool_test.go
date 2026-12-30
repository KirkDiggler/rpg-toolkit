// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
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

// poolsAt returns the pools a class holds at classLevel, by key.
func (s *PoolRefTestSuite) poolsAt(class Class, classLevel int) map[coreResources.ResourceKey]PoolRef {
	byKey := make(map[coreResources.ResourceKey]PoolRef)
	for _, pool := range GetPoolsForLevel(class, classLevel) {
		_, twice := byKey[pool.Key]
		s.Falsef(twice, "%s level %d: pool %s is held once", class, classLevel, pool.Key)
		byKey[pool.Key] = pool
	}
	return byKey
}

// at is a size question at one class and character level, with every
// ability modifier reading modifier.
func at(classLevel, characterLevel, modifier int) PoolSizeInput {
	return PoolSizeInput{
		ClassLevel:     classLevel,
		CharacterLevel: characterLevel,
		Modifier:       func(abilities.Ability) int { return modifier },
	}
}

func (s *PoolRefTestSuite) TestMonkLevelTwoBringsKi() {
	var pools []PoolRef
	for _, grant := range GetGrantsGainedAtLevel(Monk, 2) {
		pools = append(pools, grant.Pools...)
	}

	s.Require().Len(pools, 1, "the monk's level 2 row brings one pool")
	ki := pools[0]
	s.Equal(coreResources.ResourceKey("ki"), ki.Key)
	s.Equal(2, ki.Size.At(at(2, 2, 0)), "ki is the monk level it is asked at")
	s.Equal(3, ki.Size.At(at(3, 3, 0)), "and grows with it")
	s.Equal([]coreResources.ResetType{coreResources.ResetShortRest}, ki.RestoreOn)
}

func (s *PoolRefTestSuite) TestAPoolSizeReadsItsOneRule() {
	s.Equal(4, PoolSize{Number: 4}.At(at(1, 1, 0)), "a fixed size ignores the levels")
	s.Equal(4, PoolSize{Number: 4}.At(at(9, 9, 5)), "and the modifier")
	s.Equal(7, PoolSize{ClassLevel: true}.At(at(7, 9, 0)), "a class-level size is the class level asked at")
	s.Equal(9, PoolSize{CharacterLevel: true}.At(at(7, 9, 0)), "a character-level size is the character level")

	modifier := PoolSize{Modifier: PoolModifier{Ability: abilities.CHA, AtLeast: 1}}
	s.Equal(3, modifier.At(at(1, 1, 3)), "a modifier size is the modifier")
	s.Equal(1, modifier.At(at(1, 1, -2)), "never below its floor")
}

func (s *PoolRefTestSuite) TestMergeGrantsCarriesPools() {
	merged := MergeGrants(GetGrantsForLevel(Monk, 2))

	s.Require().NotNil(merged)
	s.Require().Len(merged.Pools, 1)
	s.Equal(coreResources.ResourceKey("ki"), merged.Pools[0].Key)
}

func (s *PoolRefTestSuite) TestBarbarianRowsBringRage() {
	cases := []struct {
		level int
		want  int
	}{
		{1, 2}, {2, 2}, {3, 3}, {5, 3}, {6, 4}, {11, 4}, {12, 5}, {16, 5}, {17, 6}, {19, 6}, {20, 0},
	}
	for _, tc := range cases {
		rage, ok := s.poolsAt(Barbarian, tc.level)["rage_charges"]
		s.Require().Truef(ok, "barbarian %d: a row says rage", tc.level)
		s.Equalf(tc.want, rage.Size.At(at(tc.level, tc.level, 0)), "barbarian %d: rage", tc.level)
		s.Equal([]coreResources.ResetType{coreResources.ResetLongRest}, rage.RestoreOn)
	}
}

func (s *PoolRefTestSuite) TestFighterRowsBringSecondWindThenActionSurge() {
	one := s.poolsAt(Fighter, 1)
	secondWind, ok := one["second_wind"]
	s.Require().True(ok, "fighter 1 brings Second Wind")
	s.Equal(1, secondWind.Size.At(at(1, 1, 0)))
	s.Equal([]coreResources.ResetType{coreResources.ResetShortRest}, secondWind.RestoreOn)
	_, hasSurge := one["action_surge"]
	s.False(hasSurge, "fighter 1 has no Action Surge")

	two := s.poolsAt(Fighter, 2)
	s.Contains(two, coreResources.ResourceKey("second_wind"), "Second Wind stays at fighter 2")
	surge, ok := two["action_surge"]
	s.Require().True(ok, "fighter 2 brings Action Surge")
	s.Equal(1, surge.Size.At(at(2, 2, 0)))
	s.Equal([]coreResources.ResetType{coreResources.ResetShortRest}, surge.RestoreOn)
}

func (s *PoolRefTestSuite) TestBardRowBringsBardicInspiration() {
	inspiration, ok := s.poolsAt(Bard, 1)["inspiration"]
	s.Require().True(ok, "bard 1 brings Bardic Inspiration")
	s.Equal([]coreResources.ResetType{coreResources.ResetLongRest}, inspiration.RestoreOn)

	var asked []abilities.Ability
	size := inspiration.Size.At(PoolSizeInput{
		ClassLevel: 1, CharacterLevel: 1,
		Modifier: func(a abilities.Ability) int { asked = append(asked, a); return 3 },
	})
	s.Equal(3, size, "the Charisma modifier")
	s.Equal([]abilities.Ability{abilities.CHA}, asked, "the rule reads Charisma")

	s.Equal(1, inspiration.Size.At(at(1, 1, -1)), "a modifier below one is one")
	s.Equal(1, inspiration.Size.At(at(1, 1, 0)), "a modifier of zero is one")
}

func (s *PoolRefTestSuite) TestEveryClassBringsHitDiceAtLevelOne() {
	for _, class := range All {
		hitDice, ok := s.poolsAt(class, 1)["hit_dice"]
		s.Require().Truef(ok, "%s 1 brings hit dice", class)
		s.Equalf(4, hitDice.Size.At(at(1, 4, 0)), "%s: hit dice count the character level", class)
		s.Equal([]coreResources.ResetType{coreResources.ResetLongRest}, hitDice.RestoreOn)
		s.Equal(PoolRefillHalfAtLeastOne, hitDice.Refill, "%s: half back, at least one", class)
	}
}

func (s *PoolRefTestSuite) TestNoPoolsBeforeLevelOneOrForAnUnknownClass() {
	s.Empty(GetPoolsForLevel(Fighter, 0))
	s.Empty(GetPoolsForLevel(Class("not_a_class"), 1))
}

// A later row says the pool again: the later level's row is the pool.
func (s *PoolRefTestSuite) TestALaterRowSaysThePoolAgain() {
	var rages []PoolRef
	for _, pool := range GetPoolsForLevel(Barbarian, 12) {
		if pool.Key == "rage_charges" {
			rages = append(rages, pool)
		}
	}
	s.Require().Len(rages, 1, "four rows say rage by level 12, and the character holds one")
	s.Equal(5, rages[0].Size.At(at(12, 12, 0)), "the level 12 row's size")
}

// poolProblems names what is wrong with a pool a row says, nothing when it
// is well formed. firstSaying is true when no earlier row said its key.
func poolProblems(pool PoolRef, firstSaying bool) []string {
	var problems []string
	if pool.Key == "" {
		problems = append(problems, "a pool has a key")
	}

	// With no other rule set, the fixed number (zero included) is the rule.
	rules := 0
	if pool.Size.Number != 0 {
		rules++
	}
	if pool.Size.ClassLevel {
		rules++
	}
	if pool.Size.CharacterLevel {
		rules++
	}
	if pool.Size.Modifier.Ability != "" {
		rules++
	}
	if rules > 1 {
		problems = append(problems, "exactly one size rule is set")
	}
	if rules == 0 && firstSaying {
		problems = append(problems, "a pool is first said with a size; a fixed zero only says it again to end it")
	}
	if pool.Size.Modifier.Ability == "" && pool.Size.Modifier.AtLeast != 0 {
		problems = append(problems, "a floor belongs to an ability modifier")
	}

	if len(pool.RestoreOn) != 1 {
		problems = append(problems, "exactly one rest fills it")
	}
	return problems
}

func (s *PoolRefTestSuite) TestEveryGrantedPoolIsWellFormed() {
	for _, pool := range everyClassPools {
		s.Emptyf(poolProblems(pool, true), "every class level 1 pool %s", pool.Key)
	}
	for _, class := range All {
		said := make(map[coreResources.ResourceKey]bool)
		for _, grant := range GetGrants(class) {
			for _, pool := range grant.Pools {
				s.Emptyf(poolProblems(pool, !said[pool.Key]), "%s level %d pool %s", class, grant.Level, pool.Key)
				said[pool.Key] = true
			}
		}
	}
}

// TestTheWellFormedCheckRefusesWhatItNames runs the check against pools it
// must refuse, so a check that cannot fail does not pass for one.
func (s *PoolRefTestSuite) TestTheWellFormedCheckRefusesWhatItNames() {
	long := []coreResources.ResetType{coreResources.ResetLongRest}
	bad := map[string]PoolRef{
		"no key":               {Size: PoolSize{Number: 1}, RestoreOn: long},
		"two rules":            {Key: "x", Size: PoolSize{Number: 1, ClassLevel: true}, RestoreOn: long},
		"first said with zero": {Key: "x", Size: PoolSize{}, RestoreOn: long},
		"a floor alone":        {Key: "x", Size: PoolSize{Number: 1, Modifier: PoolModifier{AtLeast: 1}}, RestoreOn: long},
		"no rest":              {Key: "x", Size: PoolSize{Number: 1}},
	}
	for name, pool := range bad {
		s.NotEmptyf(poolProblems(pool, true), "%s is refused", name)
	}
	s.Empty(poolProblems(PoolRef{Key: "x", Size: PoolSize{}, RestoreOn: long}, false),
		"a fixed zero said again ends the pool")
}
