// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

type AnimatedArmorTestSuite struct {
	suite.Suite
}

func TestAnimatedArmorSuite(t *testing.T) {
	suite.Run(t, new(AnimatedArmorTestSuite))
}

func (s *AnimatedArmorTestSuite) TestNewAnimatedArmor() {
	armor := NewAnimatedArmor("animated-armor-1")

	s.Require().NotNil(armor)
	s.Assert().Equal("animated-armor-1", armor.GetID())
	s.Assert().Equal("Animated Armor", armor.Name())

	// Check stats
	s.Assert().Equal(33, armor.HP())
	s.Assert().Equal(33, armor.MaxHP())
	s.Assert().Equal(18, armor.AC())

	// Check ability scores
	scores := armor.AbilityScores()
	s.Assert().Equal(14, scores[abilities.STR])
	s.Assert().Equal(11, scores[abilities.DEX])
	s.Assert().Equal(13, scores[abilities.CON])
	s.Assert().Equal(1, scores[abilities.INT])
	s.Assert().Equal(3, scores[abilities.WIS])
	s.Assert().Equal(1, scores[abilities.CHA])

	// Check speed
	speed := armor.Speed()
	s.Assert().Equal(25, speed.Walk)

	// The SRD's Multiattack (two slams) first, then the one slam it scripts
	// twice. One component, two steps: a sequence is a script over a
	// repertoire, not a second copy of the attack.
	actions := armor.Actions()
	s.Require().GreaterOrEqual(len(actions), 2)
	s.Assert().Equal(refs.MonsterActions.AnimatedArmorMultiattack(), &actions[0].Ref)
	s.Require().NotNil(actions[0].Sequence)
	s.Assert().Equal([]combatActions.SequenceStep{
		{Action: *refs.MonsterActions.AnimatedArmorSlam()},
		{Action: *refs.MonsterActions.AnimatedArmorSlam()},
	}, actions[0].Sequence.Steps)
	s.Assert().Equal(refs.MonsterActions.AnimatedArmorSlam(), &actions[1].Ref)
}

// TestAnimatedArmorImmunitiesLoadedFromData proves the two immunities (one id held twice) survive the save: loaded back from its data, the
// monster holds the statuses it was made with, each filling intact.
func (s *AnimatedArmorTestSuite) TestAnimatedArmorImmunitiesLoadedFromData() {
	ctx := context.Background()

	made := NewAnimatedArmor("animated-armor-1")
	data := made.ToData()
	s.Require().NotEmpty(data.Statuses)

	loaded, err := monster.LoadFromData(ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	defer func() { _ = loaded.Cleanup(ctx) }()

	s.Equal(data.Statuses, loaded.ToData().Statuses)
}
