package combat

import (
	"testing"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/stretchr/testify/suite"
)

type RecoverableResourceTestSuite struct {
	suite.Suite
	resource *RecoverableResource
}

func TestRecoverableResourceSuite(t *testing.T) {
	suite.Run(t, new(RecoverableResourceTestSuite))
}

func (s *RecoverableResourceTestSuite) SetupTest() {
	// A pool that a short rest fills, all of it.
	s.resource = NewRecoverableResource(RecoverableResourceConfig{
		ID:          "test-resource",
		Maximum:     3,
		CharacterID: "char-1",
		ResetType:   coreResources.ResetShortRest,
	})
}

func (s *RecoverableResourceTestSuite) TestNewRecoverableResource() {
	config := RecoverableResourceConfig{
		ID:          "spell-slots",
		Maximum:     4,
		CharacterID: "wizard-1",
		ResetType:   coreResources.ResetLongRest,
	}

	resource := NewRecoverableResource(config)

	s.Require().NotNil(resource)
	s.Equal("spell-slots", resource.ID())
	s.Equal(4, resource.Maximum())
	s.Equal(4, resource.Current(), "should start at full")
	s.Equal("wizard-1", resource.CharacterID)
	s.Equal(coreResources.ResetLongRest, resource.ResetType)
	s.Equal(RefillAll, resource.Refill, "the zero value brings all of it back")
}

// A pool told the rest it resets on is full again, and says its count rose.
func (s *RecoverableResourceTestSuite) TestAPoolWithAllToldItsRestIsFull() {
	s.Require().NoError(s.resource.Use(2))

	rose := s.resource.Rest(coreResources.ResetShortRest)

	s.True(rose)
	s.Equal(3, s.resource.Current())
}

// A long-rest pool told a short rest is unchanged, and says nothing rose.
func (s *RecoverableResourceTestSuite) TestAPoolToldARestThatDoesNotFillItIsUnchanged() {
	pool := NewRecoverableResource(RecoverableResourceConfig{
		ID: "long-rest-resource", Maximum: 5, ResetType: coreResources.ResetLongRest,
	})
	s.Require().NoError(pool.Use(3))

	rose := pool.Rest(coreResources.ResetShortRest)

	s.False(rose)
	s.Equal(2, pool.Current())
}

// A long rest covers a short rest (PHB p.186).
func (s *RecoverableResourceTestSuite) TestAShortRestPoolToldALongRestIsFull() {
	s.Require().NoError(s.resource.Use(2))

	rose := s.resource.Rest(coreResources.ResetLongRest)

	s.True(rose)
	s.Equal(3, s.resource.Current())
}

// A full pool told its rest does not rise, and says so.
func (s *RecoverableResourceTestSuite) TestAFullPoolToldItsRestReportsNoRise() {
	s.False(s.resource.Rest(coreResources.ResetShortRest))
	s.Equal(3, s.resource.Current())
}

func (s *RecoverableResourceTestSuite) TestAPoolWithHalfAtLeastOne() {
	halfPool := func(maximum int) *RecoverableResource {
		return NewRecoverableResource(RecoverableResourceConfig{
			ID: "half", Maximum: maximum, ResetType: coreResources.ResetLongRest,
			Refill: RefillHalfAtLeastOne,
		})
	}

	s.Run("maximum 5, at 0, reads 2", func() {
		pool := halfPool(5)
		s.Require().NoError(pool.Use(5))

		s.True(pool.Rest(coreResources.ResetLongRest))
		s.Equal(2, pool.Current())
	})

	s.Run("maximum 1, at 0, reads 1", func() {
		pool := halfPool(1)
		s.Require().NoError(pool.Use(1))

		s.True(pool.Rest(coreResources.ResetLongRest))
		s.Equal(1, pool.Current())
	})

	s.Run("at 4 of 5 reads 5, never above the maximum", func() {
		pool := halfPool(5)
		s.Require().NoError(pool.Use(1))

		s.True(pool.Rest(coreResources.ResetLongRest))
		s.Equal(5, pool.Current())
	})

	s.Run("told a short rest, unchanged", func() {
		pool := halfPool(5)
		s.Require().NoError(pool.Use(5))

		s.False(pool.Rest(coreResources.ResetShortRest))
		s.Equal(0, pool.Current())
	})
}

func (s *RecoverableResourceTestSuite) TestRestSatisfies() {
	s.True(RestSatisfies(coreResources.ResetShortRest, coreResources.ResetShortRest))
	s.True(RestSatisfies(coreResources.ResetLongRest, coreResources.ResetLongRest))
	s.True(RestSatisfies(coreResources.ResetLongRest, coreResources.ResetShortRest))
	s.False(RestSatisfies(coreResources.ResetShortRest, coreResources.ResetLongRest))
}

func (s *RecoverableResourceTestSuite) TestResourceFunctionality() {
	s.Equal(3, s.resource.Maximum())
	s.Equal(3, s.resource.Current())
	s.True(s.resource.IsFull())

	s.Require().NoError(s.resource.Use(2))
	s.Equal(1, s.resource.Current())
	s.False(s.resource.IsFull())
	s.True(s.resource.IsAvailable())

	s.resource.Restore(1)
	s.Equal(2, s.resource.Current())

	s.resource.RestoreToFull()
	s.Equal(3, s.resource.Current())
	s.True(s.resource.IsFull())
}
