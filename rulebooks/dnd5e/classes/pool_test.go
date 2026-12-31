// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// PoolRefTestSuite holds the pools a class row brings: each is written as
// data on the row in the engine's words, a key, a size that is a number or a
// named number, and one refill line per event that fills it.
type PoolRefTestSuite struct {
	suite.Suite
}

func TestPoolRefSuite(t *testing.T) {
	suite.Run(t, new(PoolRefTestSuite))
}

// The two rest words, as the status rulebook raises them.
var (
	wantShortRest = string(status.ShortRest)
	wantLongRest  = string(status.LongRest)
)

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

// sizeAt is a row's size answered for one class at classLevel, the
// character at characterLevel, with every ability modifier reading modifier.
func sizeAt(pool PoolRef, class Class, classLevel, characterLevel, modifier int) int {
	mods := make(map[abilities.Ability]int)
	for _, a := range []abilities.Ability{abilities.STR, abilities.DEX, abilities.CON, abilities.INT, abilities.WIS, abilities.CHA} {
		mods[a] = modifier
	}
	numbers := Numbers(NumbersInput{
		ClassLevels:    map[Class]int{class: classLevel},
		CharacterLevel: characterLevel,
		Modifiers:      mods,
	})
	if pool.Size.From != "" {
		return numbers[pool.Size.From]
	}
	return pool.Size.N
}

// bothRestsFillAll is the two lines a pool that comes back on either rest
// writes out: a short rest fills all of it, and so does a long rest.
func bothRestsFillAll() []pools.Refill {
	return []pools.Refill{
		{On: wantShortRest, Fill: pools.Amount{All: true}},
		{On: wantLongRest, Fill: pools.Amount{All: true}},
	}
}

func (s *PoolRefTestSuite) TestMonkLevelTwoBringsKi() {
	var rows []PoolRef
	for _, grant := range GetGrantsGainedAtLevel(Monk, 2) {
		rows = append(rows, grant.Pools...)
	}

	s.Require().Len(rows, 1, "the monk's level 2 row brings one pool")
	ki := rows[0]
	s.Equal(coreResources.ResourceKey("ki"), ki.Key)
	s.Equal(pools.Amount{From: NumberMonkLevel}, ki.Size, "ki is the monk level")
	s.Equal(2, sizeAt(ki, Monk, 2, 2, 0), "ki is the monk level it is asked at")
	s.Equal(3, sizeAt(ki, Monk, 3, 3, 0), "and grows with it")
	s.Equal(bothRestsFillAll(), ki.Refills, "a short rest fills all of it, and so does a long rest, each written out")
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
		s.Equalf(tc.want, sizeAt(rage, Barbarian, tc.level, tc.level, 0), "barbarian %d: rage", tc.level)
		s.Equalf([]pools.Refill{{On: wantLongRest, Fill: pools.Amount{All: true}}}, rage.Refills,
			"barbarian %d: rage has one line, a long rest fills all of it", tc.level)
	}
}

func (s *PoolRefTestSuite) TestFighterRowsBringSecondWindThenActionSurge() {
	one := s.poolsAt(Fighter, 1)
	secondWind, ok := one["second_wind"]
	s.Require().True(ok, "fighter 1 brings Second Wind")
	s.Equal(pools.Amount{N: 1}, secondWind.Size)
	s.Equal(bothRestsFillAll(), secondWind.Refills)
	_, hasSurge := one["action_surge"]
	s.False(hasSurge, "fighter 1 has no Action Surge")

	two := s.poolsAt(Fighter, 2)
	s.Contains(two, coreResources.ResourceKey("second_wind"), "Second Wind stays at fighter 2")
	surge, ok := two["action_surge"]
	s.Require().True(ok, "fighter 2 brings Action Surge")
	s.Equal(pools.Amount{N: 1}, surge.Size)
	s.Equal(bothRestsFillAll(), surge.Refills)
}

func (s *PoolRefTestSuite) TestBardRowBringsBardicInspiration() {
	inspiration, ok := s.poolsAt(Bard, 1)["inspiration"]
	s.Require().True(ok, "bard 1 brings Bardic Inspiration")
	s.Equal(pools.Amount{From: NumberCharismaModifierAtLeast1}, inspiration.Size)
	s.Equal([]pools.Refill{{On: wantLongRest, Fill: pools.Amount{All: true}}}, inspiration.Refills)

	numbers := Numbers(NumbersInput{Modifiers: map[abilities.Ability]int{abilities.CHA: 3, abilities.STR: 5}})
	s.Equal(3, numbers[inspiration.Size.From], "the Charisma modifier, not another")
	s.Equal(1, sizeAt(inspiration, Bard, 1, 1, -1), "a modifier below one is one")
	s.Equal(1, sizeAt(inspiration, Bard, 1, 1, 0), "a modifier of zero is one")
}

func (s *PoolRefTestSuite) TestEveryClassBringsHitDiceAtLevelOne() {
	for _, class := range All {
		hitDice, ok := s.poolsAt(class, 1)["hit_dice"]
		s.Require().Truef(ok, "%s 1 brings hit dice", class)
		s.Equalf(pools.Amount{From: NumberCharacterLevel}, hitDice.Size, "%s: hit dice are the character level", class)
		s.Equalf(4, sizeAt(hitDice, class, 1, 4, 0), "%s: hit dice count the character level", class)
		s.Equalf([]pools.Refill{{On: wantLongRest, Fill: pools.Amount{From: NumberHalfHitDice}}}, hitDice.Refills,
			"%s: a long rest fills half the hit dice, and a short rest has no line", class)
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
	s.Equal(5, sizeAt(rages[0], Barbarian, 12, 12, 0), "the level 12 row's size")
}

// TestAReturnedPoolSharesNoLinesWithTheRulebook: writing to a pool's lines
// that GetPoolsForLevel returned never reaches the next caller's.
func (s *PoolRefTestSuite) TestAReturnedPoolSharesNoLinesWithTheRulebook() {
	first := s.poolsAt(Fighter, 1)["hit_dice"]
	first.Refills[0].On = "spoiled"
	second := s.poolsAt(Fighter, 1)["hit_dice"]
	s.Equal(wantLongRest, second.Refills[0].On)
}

// poolProblems names what is wrong with a pool a row says, nothing when it
// is well formed. firstSaying is true when no earlier row said its key.
func poolProblems(pool PoolRef, firstSaying bool) []string {
	var problems []string
	if pool.Key == "" {
		problems = append(problems, "a pool has a key")
	}
	if pool.Size.All {
		problems = append(problems, "all is not a size")
	}
	if pool.Size.N != 0 && pool.Size.From != "" {
		problems = append(problems, "a size is a number or a named number, not both")
	}
	if pool.Size.N < 0 {
		problems = append(problems, "a size is not negative")
	}
	if pool.Size.N == 0 && pool.Size.From == "" && firstSaying {
		problems = append(problems, "a pool is first said with a size; a fixed zero only says it again to end it")
	}
	if len(pool.Refills) == 0 {
		problems = append(problems, "at least one event fills it")
	}
	if err := (pools.Pool{string(pool.Key): {Refills: pool.Refills}}).Check(); err != nil {
		problems = append(problems, err.Error())
	}
	for _, line := range pool.Refills {
		if line.On != wantShortRest && line.On != wantLongRest {
			problems = append(problems, "a line is on a rest the status rulebook raises: "+line.On)
		}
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
		for _, sub := range GetData(class).Subclasses {
			subSaid := make(map[coreResources.ResourceKey]bool)
			for _, grant := range GetSubclassGrants(sub) {
				for _, pool := range grant.Pools {
					s.Emptyf(poolProblems(pool, !said[pool.Key] && !subSaid[pool.Key]), "%s level %d pool %s", sub, grant.Level, pool.Key)
					subSaid[pool.Key] = true
				}
			}
		}
	}
}

// TestTheWellFormedCheckRefusesWhatItNames runs the check against pools it
// must refuse, so a check that cannot fail does not pass for one.
func (s *PoolRefTestSuite) TestTheWellFormedCheckRefusesWhatItNames() {
	long := []pools.Refill{{On: wantLongRest, Fill: pools.Amount{All: true}}}
	bad := map[string]PoolRef{
		"no key":               {Size: pools.Amount{N: 1}, Refills: long},
		"all as a size":        {Key: "x", Size: pools.Amount{All: true}, Refills: long},
		"two sizes":            {Key: "x", Size: pools.Amount{N: 1, From: NumberMonkLevel}, Refills: long},
		"first said with zero": {Key: "x", Size: pools.Amount{}, Refills: long},
		"no line":              {Key: "x", Size: pools.Amount{N: 1}},
		"two lines on one rest": {Key: "x", Size: pools.Amount{N: 1}, Refills: []pools.Refill{
			{On: wantLongRest, Fill: pools.Amount{All: true}}, {On: wantLongRest, Fill: pools.Amount{N: 1}},
		}},
		"a line on another word": {Key: "x", Size: pools.Amount{N: 1}, Refills: []pools.Refill{
			{On: "dawn", Fill: pools.Amount{All: true}},
		}},
	}
	for name, pool := range bad {
		s.NotEmptyf(poolProblems(pool, true), "%s is refused", name)
	}
	s.Empty(poolProblems(PoolRef{Key: "x", Size: pools.Amount{}, Refills: long}, false),
		"a fixed zero said again ends the pool")
}
