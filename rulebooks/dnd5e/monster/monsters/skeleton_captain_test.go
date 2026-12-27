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

type SkeletonCaptainTestSuite struct {
	suite.Suite
}

func TestSkeletonCaptainSuite(t *testing.T) {
	suite.Run(t, new(SkeletonCaptainTestSuite))
}

func (s *SkeletonCaptainTestSuite) TestNewSkeletonCaptain() {
	captain := NewSkeletonCaptain("skeleton-captain-1")

	s.Require().NotNil(captain)
	s.Assert().Equal("skeleton-captain-1", captain.GetID())
	s.Assert().Equal("Skeleton Captain", captain.Name())
	s.Assert().Equal(refs.Monsters.SkeletonCaptain(), captain.Ref())

	// Check stats (CR 2 crypt boss)
	s.Assert().Equal(45, captain.HP())
	s.Assert().Equal(45, captain.MaxHP())
	s.Assert().Equal(16, captain.AC())

	// Check ability scores
	scores := captain.AbilityScores()
	s.Assert().Equal(16, scores[abilities.STR])
	s.Assert().Equal(14, scores[abilities.DEX])
	s.Assert().Equal(16, scores[abilities.CON])
	s.Assert().Equal(6, scores[abilities.INT])
	s.Assert().Equal(8, scores[abilities.WIS])
	s.Assert().Equal(5, scores[abilities.CHA])

	// Check speed
	speed := captain.Speed()
	s.Assert().Equal(30, speed.Walk)

	// Multiattack first, then the component it scripts twice.
	actions := captain.Actions()
	s.Require().GreaterOrEqual(len(actions), 2)
	s.Equal(refs.MonsterActions.SkeletonCaptainMultiattack(), &actions[0].Ref)
	s.Require().NotNil(actions[0].Sequence)
	s.Equal([]combatActions.SequenceStep{
		{Action: *refs.MonsterActions.SkeletonCaptainLongsword()},
		{Action: *refs.MonsterActions.SkeletonCaptainLongsword()},
	}, actions[0].Sequence.Steps, "two longsword swings, neither penalised")
	s.Equal(refs.MonsterActions.SkeletonCaptainLongsword(), &actions[1].Ref)
}

// TestSkeletonCaptainTraitsLoadedFromData proves the vulnerability and immunity survive the save: loaded back from its data, the
// monster holds the statuses it was made with, each filling intact.
func (s *SkeletonCaptainTestSuite) TestSkeletonCaptainTraitsLoadedFromData() {
	ctx := context.Background()

	made := NewSkeletonCaptain("skeleton-captain-1")
	data := made.ToData()
	s.Require().NotEmpty(data.Statuses)

	loaded, err := monster.LoadFromData(ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	defer func() { _ = loaded.Cleanup(ctx) }()

	s.Equal(data.Statuses, loaded.ToData().Statuses)
}
