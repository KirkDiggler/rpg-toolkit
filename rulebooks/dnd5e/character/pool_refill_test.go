// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// PoolRefillTestSuite holds "a pool refills itself" on the sheet: the rest
// verb tells each pool the rest happened, and the pool answers from its own
// data how much comes back. Hit dice bring back half, at least one — on a
// character built through the public path and on one loaded from its save.
type PoolRefillTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
}

func (s *PoolRefillTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func TestPoolRefillSuite(t *testing.T) {
	suite.Run(t, new(PoolRefillTestSuite))
}

// levelFourFighter finalizes a level 1 fighter through the draft path and
// takes three more levels, the Champion at the third.
func (s *PoolRefillTestSuite) levelFourFighter() *Character {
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
func (s *PoolRefillTestSuite) spendHitDice(char *Character) {
	pool := char.GetResource(resources.HitDice)
	s.Require().NoError(pool.Use(pool.Current()))
	s.Require().Equal(0, pool.Current())
}

// longRestBringsBackHalf spends every hit die, takes a long rest and checks
// half came back.
func (s *PoolRefillTestSuite) longRestBringsBackHalf(char *Character) {
	s.spendHitDice(char)

	s.Require().NoError(restErr(char.LongRest(s.ctx)))

	pool := char.GetResource(resources.HitDice)
	s.Equal(4, pool.Maximum())
	s.Equal(2, pool.Current(), "a long rest brings back half the hit dice, at least one")
}

func (s *PoolRefillTestSuite) TestALevelFourCharacterGetsHalfItsHitDiceBack() {
	s.longRestBringsBackHalf(s.levelFourFighter())
}

// The pool rebuilt from the save carries the same rule: no by-name case in
// the rest verb stands in for it.
func (s *PoolRefillTestSuite) TestALoadedCharacterGetsHalfItsHitDiceBack() {
	char := s.levelFourFighter()
	s.longRestBringsBackHalf(char)

	loaded, err := Load(s.ctx, mustToData(s.T(), char))
	s.Require().NoError(err)
	s.Require().NoError(Attach(s.ctx, loaded, events.NewEventBus()))

	s.longRestBringsBackHalf(loaded)
}

func (s *PoolRefillTestSuite) TestALenientlyLoadedCharacterGetsHalfItsHitDiceBack() {
	char := s.levelFourFighter()
	s.longRestBringsBackHalf(char)

	loaded, err := LoadFromData(s.ctx, mustToData(s.T(), char), events.NewEventBus())
	s.Require().NoError(err)

	s.longRestBringsBackHalf(loaded)
}

// A row says how much of its pool comes back, and the sheet's pool carries
// it. The monk's ki row says nothing, so ki comes back all the way.
func (s *PoolRefillTestSuite) TestARowsRefillReachesItsPool() {
	half := newRowPool("row-refill", classes.PoolRef{
		Key:       "row_refill_test",
		Size:      classes.PoolSize{Number: 5},
		RestoreOn: []coreResources.ResetType{coreResources.ResetLongRest},
		Refill:    classes.PoolRefillHalfAtLeastOne,
	}, classes.PoolSizeInput{ClassLevel: 1, CharacterLevel: 1})
	s.Equal(combat.RefillHalfAtLeastOne, half.Refill)
	s.Require().NoError(half.Use(5))
	s.True(half.Rest(coreResources.ResetLongRest))
	s.Equal(2, half.Current())

	var kiRow *classes.PoolRef
	for _, pool := range classes.GetPoolsForLevel(classes.Monk, 2) {
		if pool.Key == resources.Ki {
			kiRow = &pool
		}
	}
	s.Require().NotNil(kiRow, "the monk's level 2 row brings ki")
	ki := newRowPool("row-refill", *kiRow, classes.PoolSizeInput{ClassLevel: 2, CharacterLevel: 2})
	s.Equal(combat.RefillAll, ki.Refill)
}
