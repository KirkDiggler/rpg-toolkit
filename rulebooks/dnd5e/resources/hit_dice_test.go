package resources

import (
	"testing"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/stretchr/testify/suite"
)

type HitDiceResourceTestSuite struct {
	suite.Suite
}

func TestHitDiceResourceSuite(t *testing.T) {
	suite.Run(t, new(HitDiceResourceTestSuite))
}

func (s *HitDiceResourceTestSuite) TestNewHitDiceResource() {
	s.Run("creates resource with correct configuration", func() {
		resource := NewHitDiceResource(HitDiceResourceConfig{
			CharacterID: "char-1",
			Level:       5,
		})

		s.Equal(5, resource.Maximum())
		s.Equal(5, resource.Current())
		s.Equal(string(HitDice), resource.ID())
		s.Equal(coreResources.ResetLongRest, resource.ResetType)
		s.Equal(combat.RefillHalfAtLeastOne, resource.Refill)
	})

	s.Run("recovers half on long rest (rounded down, min 1)", func() {
		// Level 8 character - should recover 4 on long rest
		resource := NewHitDiceResource(HitDiceResourceConfig{
			CharacterID: "char-1",
			Level:       8,
		})

		// Use all hit dice
		err := resource.Use(8)
		s.Require().NoError(err)
		s.Equal(0, resource.Current())

		// Tell the pool a long rest happened
		resource.Rest(coreResources.ResetLongRest)

		// Should recover half (4)
		s.Equal(4, resource.Current(), "should recover half of maximum")
	})

	s.Run("recovers minimum of 1 for level 1 character", func() {
		// Level 1 character - half of 1 = 0, but min 1
		resource := NewHitDiceResource(HitDiceResourceConfig{
			CharacterID: "char-1",
			Level:       1,
		})

		// Use the one hit die
		err := resource.Use(1)
		s.Require().NoError(err)
		s.Equal(0, resource.Current())

		// Tell the pool a long rest happened
		resource.Rest(coreResources.ResetLongRest)

		// Should recover 1 (minimum)
		s.Equal(1, resource.Current(), "should recover minimum of 1")
	})

	s.Run("recovers odd levels correctly", func() {
		// Level 5 character - half of 5 = 2 (rounded down)
		resource := NewHitDiceResource(HitDiceResourceConfig{
			CharacterID: "char-1",
			Level:       5,
		})

		// Use all hit dice
		err := resource.Use(5)
		s.Require().NoError(err)
		s.Equal(0, resource.Current())

		// Tell the pool a long rest happened
		resource.Rest(coreResources.ResetLongRest)

		// Should recover 2 (half of 5 rounded down)
		s.Equal(2, resource.Current(), "should recover 2 for level 5")
	})

	s.Run("does not recover on short rest", func() {
		resource := NewHitDiceResource(HitDiceResourceConfig{
			CharacterID: "char-1",
			Level:       4,
		})

		// Use all hit dice
		err := resource.Use(4)
		s.Require().NoError(err)
		s.Equal(0, resource.Current())

		// Tell the pool a short rest happened
		resource.Rest(coreResources.ResetShortRest)

		// Should NOT recover - hit dice only recover on long rest
		s.Equal(0, resource.Current(), "should not recover on short rest")
	})

	s.Run("does not exceed maximum when partially spent", func() {
		// Level 6 character - recovers 3 per long rest
		resource := NewHitDiceResource(HitDiceResourceConfig{
			CharacterID: "char-1",
			Level:       6,
		})

		// Use only 2 hit dice (leaving 4)
		err := resource.Use(2)
		s.Require().NoError(err)
		s.Equal(4, resource.Current())

		// Tell the pool a long rest happened
		resource.Rest(coreResources.ResetLongRest)

		// 4 + 3 = 7, but max is 6, so should cap at 6
		s.Equal(6, resource.Current(), "should not exceed maximum")
	})
}
