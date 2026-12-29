// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// RowPoolTestSuite holds a pool a class row brings, on the sheet: built from
// the row, met full at a new level, sized from the row on load, never from
// the save. The monk's ki is the one such pool today.
type RowPoolTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
}

func (s *RowPoolTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func TestRowPoolSuite(t *testing.T) {
	suite.Run(t, new(RowPoolTestSuite))
}

// monk makes a level 1 monk through the public draft path, nothing seeded.
func (s *RowPoolTestSuite) monk() *Character {
	char, err := newMonkDraft(s.T()).ToCharacter(s.ctx, "row-pool-monk", s.bus)
	s.Require().NoError(err)
	return char
}

// advance takes the monk's next level.
func (s *RowPoolTestSuite) advance(char *Character) {
	char.experience = ExperienceThresholdForLevel(char.GetLevel() + 1)
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Monk,
		HitPointMethod: HitPointMethodAverage,
	})
	s.Require().NoError(err)
}

func (s *RowPoolTestSuite) TestTheMonkRowKeyIsTheKiResource() {
	var keys []string
	for _, grant := range classes.GetGrants(classes.Monk) {
		for _, pool := range grant.Pools {
			keys = append(keys, string(pool.Key))
		}
	}

	s.Equal([]string{string(resources.Ki)}, keys,
		"the row spells the key because classes cannot import resources; it is the same key")
}

func (s *RowPoolTestSuite) TestAdvanceFillsARowsPool() {
	char := s.monk()
	s.advance(char)
	s.Require().NoError(char.UseResource(resources.Ki, 1))
	s.Require().Equal(1, char.GetResource(resources.Ki).Current())

	// Level 3 asks for a subclass the monk has no rows for, so the level's
	// resize is called directly.
	changes := char.resizeClassResources(classes.Monk, 3, 3)

	ki := char.GetResource(resources.Ki)
	s.Equal(3, ki.Maximum())
	s.Equal(3, ki.Current(), "a level is taken at a long rest, so the pool meets its new size full")
	s.Contains(changes, ResourceChange{Key: resources.Ki, From: 2, To: 3})

	// The same level again moves no maximum, so it reports no change.
	s.Empty(char.resizeClassResources(classes.Monk, 3, 3),
		"a row's pool is reported only when its maximum moved")
}

// levelThreeMonkData is a level 3 monk's saved sheet holding the given ki,
// or no ki when saved is nil.
func (s *RowPoolTestSuite) levelThreeMonkData(saved *RecoverableResourceData) *Data {
	data := mustToData(s.T(), s.monk())
	data.Levels = syntheticLevels(classes.Monk, 3)
	data.Level = 3
	delete(data.Resources, resources.Ki)
	if saved != nil {
		ki := *saved
		ki.ResetType = coreResources.ResetShortRest
		data.Resources[resources.Ki] = ki
	}
	return data
}

// TestLenientLoadSizesARowsPoolFromItsRow holds the same sizing through
// LoadFromData, which shares loadSheet with Load. A malformed saved ki is
// dropped by the lenient loader and then added full from the row.
func (s *RowPoolTestSuite) TestLenientLoadSizesARowsPoolFromItsRow() {
	cases := []struct {
		name  string
		saved *RecoverableResourceData
		want  int
	}{
		{"a saved maximum below the row's", &RecoverableResourceData{Current: 1, Maximum: 2}, 1},
		{"a saved current above the row's maximum", &RecoverableResourceData{Current: 5, Maximum: 5}, 3},
		{"no ki in the save", nil, 3},
		{"a malformed saved ki", &RecoverableResourceData{Current: 5, Maximum: 3}, 3},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			loaded, err := LoadFromData(s.ctx, s.levelThreeMonkData(tc.saved), events.NewEventBus())
			s.Require().NoError(err)

			ki := loaded.GetResource(resources.Ki)
			s.Equal(3, ki.Maximum(), "the size is the row's rule at monk level 3, never the save's")
			s.Equal(tc.want, ki.Current())
		})
	}
}

func (s *RowPoolTestSuite) TestLoadSizesARowsPoolFromItsRow() {
	cases := []struct {
		name  string
		saved *RecoverableResourceData
		want  int
	}{
		{"a saved maximum below the row's", &RecoverableResourceData{Current: 1, Maximum: 2}, 1},
		{"a saved current above the row's maximum", &RecoverableResourceData{Current: 5, Maximum: 5}, 3},
		{"no ki in the save", nil, 3},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			loaded, err := Load(s.ctx, s.levelThreeMonkData(tc.saved))
			s.Require().NoError(err)

			ki := loaded.GetResource(resources.Ki)
			s.Require().NotNil(ki)
			s.Equal(3, ki.Maximum(), "the size is the row's rule at monk level 3, never the save's")
			s.Equal(tc.want, ki.Current())
		})
	}
}

func (s *RowPoolTestSuite) TestAMonksKiFromCreationToRest() {
	char := s.monk()
	_, hasKi := char.GetResourceData()[resources.Ki]
	s.Require().False(hasKi, "a level 1 monk has no ki")

	s.advance(char)
	ki := char.GetResource(resources.Ki)
	s.Equal(2, ki.Maximum())
	s.Equal(2, ki.Current())

	// Flurry of Blows' spend path.
	s.Require().NoError(char.UseResource(resources.Ki, 1))
	s.Equal(1, char.GetResource(resources.Ki).Current())

	_, err := char.ShortRest(s.ctx, &ShortRestInput{})
	s.Require().NoError(err)
	s.Equal(2, char.GetResource(resources.Ki).Current(), "a short rest fills it")

	loaded, err := Load(s.ctx, mustToData(s.T(), char))
	s.Require().NoError(err)
	ki = loaded.GetResource(resources.Ki)
	s.Equal(2, ki.Maximum())
	s.Equal(2, ki.Current())

	out, err := loaded.StatusView(&StatusViewInput{})
	s.Require().NoError(err)
	var named []ResourceView
	for _, row := range out.View.Resources {
		if row.Key == resources.Ki {
			named = append(named, row)
		}
	}
	s.Require().Len(named, 1, "the status view names ki once")
	s.Equal(2, named[0].Current)
	s.Equal(2, named[0].Maximum)
}
