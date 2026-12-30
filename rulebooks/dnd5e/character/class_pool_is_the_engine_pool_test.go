// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ClassPoolIsTheEnginePoolTestSuite holds a sheet's class pools as the
// engine's pool: a rest raises its event once at the sheet's pools, and each
// pool fills by its own line on that event, or not at all.
type ClassPoolIsTheEnginePoolTestSuite struct {
	suite.Suite

	ctx context.Context
}

func (s *ClassPoolIsTheEnginePoolTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func TestClassPoolIsTheEnginePoolSuite(t *testing.T) {
	suite.Run(t, new(ClassPoolIsTheEnginePoolTestSuite))
}

// count is what the sheet reports of a pool: left, and its size.
type count struct{ have, max int }

func (s *ClassPoolIsTheEnginePoolTestSuite) count(c *Character, key coreResources.ResourceKey) count {
	have, maximum, ok := c.ResourceStatus(key)
	s.Require().Truef(ok, "the sheet holds %s", key)
	return count{have, maximum}
}

// levelThreeMonk is a monk made through the draft, saved as a level 3 monk
// with no pools saved but its own, and loaded, so its ki and hit dice are
// sized and filled by its rows at monk level 3; then ki is
// spent to 1 and every hit die is spent.
func (s *ClassPoolIsTheEnginePoolTestSuite) levelThreeMonk() *Character {
	monk, err := newMonkDraft(s.T()).ToCharacter(s.ctx, "monk-3", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), monk)
	data.Levels = syntheticLevels(classes.Monk, 3)
	data.Level = 3
	delete(data.Resources, resources.HitDice) // so the load adds them full at 3
	c, err := Load(s.ctx, data)
	s.Require().NoError(err)
	s.Require().NoError(Attach(s.ctx, c, events.NewEventBus()))

	s.Require().Equal(count{3, 3}, s.count(c, resources.Ki))
	s.Require().Equal(count{3, 3}, s.count(c, resources.HitDice))
	s.Require().NoError(c.UseResource(resources.Ki, 2))
	s.Require().NoError(c.UseResource(resources.HitDice, 3))
	return c
}

func (s *ClassPoolIsTheEnginePoolTestSuite) TestALongRestFillsKiAndHalfTheHitDice() {
	c := s.levelThreeMonk()

	_, err := c.LongRest(s.ctx)
	s.Require().NoError(err)

	s.Equal(count{3, 3}, s.count(c, resources.Ki), "ki's long rest line fills all of it")
	s.Equal(count{1, 3}, s.count(c, resources.HitDice), "hit dice fill by half_hit_dice: half of 3 is 1")
}

func (s *ClassPoolIsTheEnginePoolTestSuite) TestAShortRestFillsKiAndNoHitDice() {
	c := s.levelThreeMonk()

	_, err := c.ShortRest(s.ctx, &ShortRestInput{})
	s.Require().NoError(err)

	s.Equal(count{3, 3}, s.count(c, resources.Ki), "ki's short rest line fills all of it")
	s.Equal(count{0, 3}, s.count(c, resources.HitDice), "hit dice have no short rest line")
}

func (s *ClassPoolIsTheEnginePoolTestSuite) TestRageWaitsForALongRest() {
	c, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "barbarian-1", events.NewEventBus())
	s.Require().NoError(err)
	s.Require().NoError(c.UseResource(resources.RageCharges, 2))
	s.Require().Equal(count{0, 2}, s.count(c, resources.RageCharges))

	_, err = c.ShortRest(s.ctx, &ShortRestInput{})
	s.Require().NoError(err)
	s.Equal(count{0, 2}, s.count(c, resources.RageCharges), "rage has no short rest line")

	_, err = c.LongRest(s.ctx)
	s.Require().NoError(err)
	s.Equal(count{2, 2}, s.count(c, resources.RageCharges), "rage's long rest line fills all of it")
}

// No row is like this pool: it has a short rest line and nothing else, so a
// long rest, which is not a short rest, leaves it alone.
func (s *ClassPoolIsTheEnginePoolTestSuite) TestAShortRestLineDoesNotHearALongRest() {
	c, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "fighter-1", events.NewEventBus())
	s.Require().NoError(err)
	givePool(c, "short_rest_only", pools.Resource{Max: 2, Have: 0, Refills: []pools.Refill{
		{On: string(status.ShortRest), Fill: pools.Amount{All: true}},
	}})

	_, err = c.LongRest(s.ctx)
	s.Require().NoError(err)
	s.Equal(count{0, 2}, s.count(c, "short_rest_only"), "one event never stands for another")

	_, err = c.ShortRest(s.ctx, &ShortRestInput{})
	s.Require().NoError(err)
	s.Equal(count{2, 2}, s.count(c, "short_rest_only"), "its own event fills it")
}

// TestASavedResetTypeDecidesNothing: a sheet saved with the old reset_type
// on its resources loads; what fills a pool comes from the rulebook. Ki
// saved as filled by a long rest still fills on a short rest, hit dice saved
// as filled by a short rest do not, and a key the rulebook does not give
// keeps its saved count and fills on neither rest.
func (s *ClassPoolIsTheEnginePoolTestSuite) TestASavedResetTypeDecidesNothing() {
	monk, err := newMonkDraft(s.T()).ToCharacter(s.ctx, "monk-2", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), monk)
	data.Levels = syntheticLevels(classes.Monk, 2)
	data.Level = 2
	raw, err := json.Marshal(data)
	s.Require().NoError(err)

	var sheet map[string]any
	s.Require().NoError(json.Unmarshal(raw, &sheet))
	sheet["resources"] = map[string]any{
		"ki":            map[string]any{"current": 0, "maximum": 2, "reset_type": "long_rest"},
		"hit_dice":      map[string]any{"current": 0, "maximum": 2, "reset_type": "short_rest"},
		"old_pool":      map[string]any{"current": 0, "maximum": 3, "reset_type": "short_rest"},
		"old_long_pool": map[string]any{"current": 1, "maximum": 3, "reset_type": "long_rest"},
	}
	old, err := json.Marshal(sheet)
	s.Require().NoError(err)

	var saved Data
	s.Require().NoError(json.Unmarshal(old, &saved))
	c, err := Load(s.ctx, &saved)
	s.Require().NoError(err)
	s.Require().NoError(Attach(s.ctx, c, events.NewEventBus()))

	_, err = c.ShortRest(s.ctx, &ShortRestInput{})
	s.Require().NoError(err)
	s.Equal(count{2, 2}, s.count(c, resources.Ki), "ki's row fills it on a short rest")
	s.Equal(count{0, 2}, s.count(c, resources.HitDice), "hit dice have no short rest line, whatever was saved")
	s.Equal(count{0, 3}, s.count(c, "old_pool"), "a key no row gives fills on no rest")

	_, err = c.LongRest(s.ctx)
	s.Require().NoError(err)
	s.Equal(count{1, 2}, s.count(c, resources.HitDice), "hit dice fill by their row on a long rest")
	s.Equal(count{0, 3}, s.count(c, "old_pool"))
	s.Equal(count{1, 3}, s.count(c, "old_long_pool"), "saved as filled by a long rest, and still not filled")

	written, err := json.Marshal(mustToData(s.T(), c))
	s.Require().NoError(err)
	s.False(bytes.Contains(written, []byte("reset_type")), "the sheet saves no reset_type")
}
