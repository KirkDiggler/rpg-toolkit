// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
)

// NumbersTestSuite holds the named numbers a row's pool reads: the rulebook
// answers every one in one place, from plain inputs.
type NumbersTestSuite struct {
	suite.Suite
}

func TestNumbersSuite(t *testing.T) {
	suite.Run(t, new(NumbersTestSuite))
}

// TestEveryNameARowWritesIsAnswered walks every pool every class's and
// subclass's rows bring, and the pools every class brings, and holds each From it writes,
// as a size or as a fill, to a name Numbers answers.
func (s *NumbersTestSuite) TestEveryNameARowWritesIsAnswered() {
	answered := Numbers(NumbersInput{})
	var rows []PoolRef
	rows = append(rows, everyClassPools...)
	for _, class := range All {
		for _, grant := range GetGrants(class) {
			rows = append(rows, grant.Pools...)
		}
		for _, sub := range GetData(class).Subclasses {
			for _, grant := range GetSubclassGrants(sub) {
				rows = append(rows, grant.Pools...)
			}
		}
	}
	s.Require().NotEmpty(rows)

	written := 0
	for _, pool := range rows {
		if pool.Size.From != "" {
			written++
			s.Containsf(answered, pool.Size.From, "pool %s is sized by a name the rulebook answers", pool.Key)
		}
		for _, line := range pool.Refills {
			if line.Fill.From != "" {
				written++
				s.Containsf(answered, line.Fill.From, "pool %s fills on %s by a name the rulebook answers", pool.Key, line.On)
			}
		}
	}
	s.NotZero(written, "the rows write named numbers, so the walk reads some")
}

// TestTheWalkRefusesAnUnansweredName shows the walk above can fail: a name
// nobody answers is not in what Numbers returns.
func (s *NumbersTestSuite) TestTheWalkRefusesAnUnansweredName() {
	s.NotContains(Numbers(NumbersInput{}), "sorcery_point_level")
}

func (s *NumbersTestSuite) TestEveryClassHasItsLevel() {
	levels := map[Class]int{}
	for i, class := range []Class{Barbarian, Bard, Cleric, Druid, Fighter, Monk, Paladin, Ranger, Rogue, Sorcerer, Warlock, Wizard} {
		levels[class] = i + 1
	}
	numbers := Numbers(NumbersInput{ClassLevels: levels, CharacterLevel: 3})

	s.Equal(6, numbers[NumberMonkLevel], "the monk's level")
	s.Equal(1, numbers[NumberBarbarianLevel])
	s.Equal(12, numbers[NumberWizardLevel])
	for class, level := range levels {
		s.Equalf(level, numbers[string(class)+"_level"], "%s_level is the %s's level", class, class)
	}
	s.Zero(Numbers(NumbersInput{})[NumberMonkLevel], "a class not taken is level 0")
}

func (s *NumbersTestSuite) TestCharacterLevelAndHalfHitDice() {
	cases := []struct {
		level, half int
	}{
		{1, 1}, {2, 1}, {3, 1}, {4, 2}, {5, 2}, {20, 10},
	}
	for _, tc := range cases {
		numbers := Numbers(NumbersInput{CharacterLevel: tc.level})
		s.Equalf(tc.level, numbers[NumberCharacterLevel], "character level %d", tc.level)
		s.Equalf(tc.half, numbers[NumberHalfHitDice], "half of %d, rounded down, at least 1", tc.level)
	}
}

func (s *NumbersTestSuite) TestEveryAbilityModifierAtLeastOne() {
	numbers := Numbers(NumbersInput{Modifiers: map[abilities.Ability]int{
		abilities.STR: 4, abilities.DEX: -2, abilities.CON: 0,
		abilities.INT: 1, abilities.WIS: 2, abilities.CHA: 3,
	}})
	s.Equal(4, numbers[NumberStrengthModifierAtLeast1])
	s.Equal(1, numbers[NumberDexterityModifierAtLeast1], "a negative modifier is 1")
	s.Equal(1, numbers[NumberConstitutionModifierAtLeast1], "a zero modifier is 1")
	s.Equal(1, numbers[NumberIntelligenceModifierAtLeast1])
	s.Equal(2, numbers[NumberWisdomModifierAtLeast1])
	s.Equal(3, numbers[NumberCharismaModifierAtLeast1])
	s.Equal("charisma_modifier_at_least_1", NumberCharismaModifierAtLeast1)
}
