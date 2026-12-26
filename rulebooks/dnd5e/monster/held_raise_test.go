// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type monsterHeldRaiseSuite struct {
	suite.Suite
	ctx  context.Context
	bus  events.EventBus
	game *status.Game
	m    *monster.Monster
}

func TestMonsterHeldRaiseSuite(t *testing.T) { suite.Run(t, new(monsterHeldRaiseSuite)) }

func (s *monsterHeldRaiseSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	world := map[string]json.RawMessage{
		"held": json.RawMessage(`{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`),
	}
	for _, amount := range []string{"2", "3", "5"} {
		world["feast-"+amount] = json.RawMessage(`{"name":"Feasted","changes":[{"max_hit_points":` + amount + `}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)
	}
	game, err := status.RulebookGame().WithWorld(world)
	s.Require().NoError(err)
	s.game = game
	m, err := monster.Load(s.ctx, &monster.Data{ID: "ogre-1", Name: "Ogre", HitPoints: 20, MaxHitPoints: 20, ArmorClass: 11})
	s.Require().NoError(err)
	s.Require().NoError(m.SheetKeeper().Apply(s.ctx, s.bus))
	m.ReadStatusesIn(game)
	s.m = m
}

// give hands the monster the site's status id, linked to application.
func (s *monsterHeldRaiseSuite) give(application, id string) {
	given, err := s.game.Give(&status.GiveInput{ID: id, With: map[string]any{status.GiverHole: "cook"}})
	s.Require().NoError(err)
	given.Status.Link = application
	held, err := status.ToData(given.Status)
	s.Require().NoError(err)
	s.m.SetStatuses(append(s.m.Statuses(), held))
}

// raise gives the monster a status raising its hit point maximum by amount.
func (s *monsterHeldRaiseSuite) raise(application string, amount string) {
	s.give(application, "feast-"+amount)
}

// end takes away the status application gave, as the courier ends it.
func (s *monsterHeldRaiseSuite) end(application string) {
	var kept []status.Data
	for _, held := range s.m.Statuses() {
		if held.Link != application {
			kept = append(kept, held)
		}
	}
	s.m.SetStatuses(kept)
}

func (s *monsterHeldRaiseSuite) heal(amount int) {
	s.Require().NoError(dnd5eEvents.HealingReceivedTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.HealingReceivedEvent{TargetID: "ogre-1", Amount: amount, Source: "fixture"}))
}

// Catches a monster reader left on the stored field: the getter, MaxHP, the
// percent and the heal cap must each use the raised number, and gaining the
// raise must not heal.
func (s *monsterHeldRaiseSuite) TestARaiseShowsInEveryReader() {
	s.raise("application:feast", "5")
	s.Equal(25, s.m.GetMaxHitPoints())
	s.Equal(25, s.m.MaxHP())
	s.Equal(20, s.m.HP(), "gaining a raise does not heal")
	s.Equal(80, s.m.HPPercent(), "20 of 25")

	s.heal(50)
	s.Equal(25, s.m.HP(), "healing to full reaches the raised maximum, and no further")
	s.Equal(100, s.m.HPPercent())
}

// Catches a sum that keeps only one raise.
func (s *monsterHeldRaiseSuite) TestTwoRaisesAdd() {
	s.raise("application:feast", "2")
	s.raise("application:stew", "3")
	s.Equal(25, s.m.GetMaxHitPoints())
}

// Catches a removal that leaves current above the new maximum, lowers the
// base, or does not mark the sheet changed; and one that ends the other raise.
func (s *monsterHeldRaiseSuite) TestEndingARaiseCapsCurrentAndKeepsTheBase() {
	s.raise("application:feast", "2")
	s.raise("application:stew", "3")
	s.heal(5)
	s.Require().Equal(25, s.m.HP())
	s.end("application:stew")
	s.Equal(22, s.m.GetMaxHitPoints(), "the other raise is still held")
	s.Equal(22, s.m.HP(), "current is capped at the new maximum")
	s.True(s.m.IsDirty())
	s.Equal(20, s.m.ToData().MaxHitPoints, "the base is unchanged")
}

// Catches a save that writes the effective maximum as the base.
func (s *monsterHeldRaiseSuite) TestSaveKeepsTheBase() {
	s.raise("application:feast", "2")
	s.heal(2)
	data := s.m.ToData()
	s.Equal(20, data.MaxHitPoints, "the stored number is the base")
	s.Equal(22, data.HitPoints)
}

// Catches a monster's Initiative that skips the rule, reads the wrong ability,
// or reads a stat block with no scores as Dexterity 0 (-5).
func (s *monsterHeldRaiseSuite) TestInitiativeAddsDexterityByRule() {
	quick, err := monster.Load(s.ctx, &monster.Data{ID: "wolf-1", Name: "Wolf", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 13,
		AbilityScores: shared.AbilityScores{abilities.DEX: 15, abilities.STR: 12}})
	s.Require().NoError(err)
	out, err := quick.Initiative()
	s.Require().NoError(err)
	s.Equal([]status.InitiativeContribution{{Ref: &core.Ref{Module: "dnd5e", Type: "rules", ID: "dexterity-initiative"}, Source: "Dexterity", Amount: 2}}, out.Contributions)

	blank, err := s.m.Initiative()
	s.Require().NoError(err)
	s.Empty(blank.Contributions, "the ogre fixture states no ability scores")
}

// Catches damage that reads the raised maximum as a floor or ceiling: damage
// is unchanged by a raise.
func (s *monsterHeldRaiseSuite) TestDamageIsUnchanged() {
	s.raise("application:feast", "2")
	s.m.ApplyDamage(s.ctx, &combat.ApplyDamageInput{Instances: []combat.DamageInstance{{Amount: 5, Type: "slashing"}}})
	s.Equal(15, s.m.HP())
}
