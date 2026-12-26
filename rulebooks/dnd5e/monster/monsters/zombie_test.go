// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

//nolint:dupl // Monster factory tests intentionally follow same structure with different values
package monsters

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

type ZombieTestSuite struct {
	suite.Suite
}

func TestZombieSuite(t *testing.T) {
	suite.Run(t, new(ZombieTestSuite))
}

func (s *ZombieTestSuite) TestNewZombie() {
	zombie := NewZombie("zombie-1")

	s.Require().NotNil(zombie)
	s.Assert().Equal("zombie-1", zombie.GetID())
	s.Assert().Equal("Zombie", zombie.Name())

	// Check stats
	s.Assert().Equal(22, zombie.HP())
	s.Assert().Equal(22, zombie.MaxHP())
	s.Assert().Equal(8, zombie.AC())

	// Check ability scores
	scores := zombie.AbilityScores()
	s.Assert().Equal(13, scores[abilities.STR])
	s.Assert().Equal(6, scores[abilities.DEX])
	s.Assert().Equal(16, scores[abilities.CON])
	s.Assert().Equal(3, scores[abilities.INT])
	s.Assert().Equal(6, scores[abilities.WIS])
	s.Assert().Equal(5, scores[abilities.CHA])

	// Check speed
	speed := zombie.Speed()
	s.Assert().Equal(20, speed.Walk)

	// Check actions - should have slam attack
	actions := zombie.Actions()
	s.Require().Len(actions, 1)
	s.Assert().Equal(refs.MonsterActions.ZombieSlam(), &actions[0].Ref)
}

func (s *ZombieTestSuite) TestZombieTraits() {
	zombie := NewZombie("zombie-1")
	s.Require().NotNil(zombie)

	// Zombies have high CON (+3) for Undead Fortitude
	scores := zombie.AbilityScores()
	s.Assert().Equal(16, scores[abilities.CON], "zombies have high CON for undead fortitude")
	s.Assert().Equal(6, scores[abilities.DEX], "zombies are very slow")
}

// TestZombieTraitsLoadedFromData proves the poison immunity survive the save: loaded back from its data, the
// monster holds the statuses it was made with, each filling intact.
func (s *ZombieTestSuite) TestZombieTraitsLoadedFromData() {
	ctx := context.Background()

	made := NewZombie("zombie-1")
	data := made.ToData()
	s.Require().NotEmpty(data.Statuses)

	loaded, err := monster.LoadFromData(ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	defer func() { _ = loaded.Cleanup(ctx) }()

	s.Equal(data.Statuses, loaded.ToData().Statuses)
}
