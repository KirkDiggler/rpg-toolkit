// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// PoolFillsByItsLinesTestSuite holds a pool filling by its own lines on the
// sheet: the rest verb raises the rest's event at the pool, and each pool's
// line says how much comes back. Hit dice bring back half the character
// level, at least one, on a character built through the public path and on
// one loaded from its save.
type PoolFillsByItsLinesTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
}

func (s *PoolFillsByItsLinesTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func TestPoolFillsByItsLinesSuite(t *testing.T) {
	suite.Run(t, new(PoolFillsByItsLinesTestSuite))
}

// levelFourFighter finalizes a level 1 fighter through the draft path and
// takes three more levels, the Champion at the third.
func (s *PoolFillsByItsLinesTestSuite) levelFourFighter() *Character {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "pool-refill-fighter", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)

	for level := 2; level <= 4; level++ {
		input := &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage}
		if level == 3 {
			input.Choices = []choices.ChoiceData{archetype(classes.Champion)}
		}
		_, err := char.Advance(s.ctx, input)
		s.Require().NoError(err, "level %d", level)
	}
	s.Require().Equal(4, char.GetLevel())
	return char
}

// spendHitDice empties the character's hit dice pool.
func (s *PoolFillsByItsLinesTestSuite) spendHitDice(char *Character) {
	s.Require().NoError(char.UseResource(resources.HitDice, heldPool(char, resources.HitDice).Have))
	s.Require().Equal(0, heldPool(char, resources.HitDice).Have)
}

// longRestBringsBackHalf spends every hit die, takes a long rest and checks
// half came back.
func (s *PoolFillsByItsLinesTestSuite) longRestBringsBackHalf(char *Character) {
	s.spendHitDice(char)

	s.Require().NoError(restErr(char.LongRest(s.ctx)))

	pool := heldPool(char, resources.HitDice)
	s.Equal(4, pool.Max)
	s.Equal(2, pool.Have, "a long rest brings back half the hit dice, at least one")
}

func (s *PoolFillsByItsLinesTestSuite) TestALevelFourCharacterGetsHalfItsHitDiceBack() {
	s.longRestBringsBackHalf(s.levelFourFighter())
}

// The pool rebuilt from the save carries the same rule: no by-name case in
// the rest verb stands in for it.
func (s *PoolFillsByItsLinesTestSuite) TestALoadedCharacterGetsHalfItsHitDiceBack() {
	char := s.levelFourFighter()
	s.longRestBringsBackHalf(char)

	loaded, err := Load(s.ctx, mustToData(s.T(), char))
	s.Require().NoError(err)
	s.Require().NoError(Attach(s.ctx, loaded, events.NewEventBus()))

	s.longRestBringsBackHalf(loaded)
}

func (s *PoolFillsByItsLinesTestSuite) TestALenientlyLoadedCharacterGetsHalfItsHitDiceBack() {
	char := s.levelFourFighter()
	s.longRestBringsBackHalf(char)

	loaded, err := LoadFromData(s.ctx, mustToData(s.T(), char), events.NewEventBus())
	s.Require().NoError(err)

	s.longRestBringsBackHalf(loaded)
}

// A row says how much of its pool comes back on each event, and the sheet's
// pool carries the row's lines: a line that fills by a named number fills by
// what the rulebook answers for it, and the monk's ki lines fill all of it.
func (s *PoolFillsByItsLinesTestSuite) TestARowsRefillReachesItsPool() {
	row := classes.PoolRef{
		Key:  "row_refill_test",
		Size: pools.Amount{N: 5},
		Refills: []pools.Refill{
			{On: string(status.LongRest), Fill: pools.Amount{From: classes.NumberHalfHitDice}},
		},
	}
	half, held := newRowPool(row, nil)
	s.Require().True(held)
	s.Equal(row.Refills, half.Refills)
	row.Refills[0].On = "written_through_the_row"
	s.Equal(string(status.LongRest), half.Refills[0].On, "the built pool's lines are its own copy")
	half.Have = 0
	numbers := classes.Numbers(classes.NumbersInput{CharacterLevel: 5})
	after := pools.Pool{"row_refill_test": half}.Raised(string(status.LongRest), numbers)
	s.Equal(2, after["row_refill_test"].Have, "half of 5, rounded down")

	var kiRow *classes.PoolRef
	for _, pool := range classes.GetPoolsForLevel(classes.Monk, 2) {
		if pool.Key == resources.Ki {
			kiRow = &pool
		}
	}
	s.Require().NotNil(kiRow, "the monk's level 2 row brings ki")
	ki, held := newRowPool(*kiRow, classes.Numbers(classes.NumbersInput{ClassLevels: map[classes.Class]int{classes.Monk: 2}}))
	s.Require().True(held)
	s.Equal(2, ki.Max)
	s.Equal(fillsOnBothRests(), ki.Refills)
}
