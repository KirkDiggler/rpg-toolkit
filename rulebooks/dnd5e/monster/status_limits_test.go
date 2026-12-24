// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MonsterStatusLimitsSuite is a live monster's own limits read from its
// statuses over the game its host gives it (ReadStatusesIn), as the
// character's are.
type MonsterStatusLimitsSuite struct {
	suite.Suite
	game *status.Game
}

func TestMonsterStatusLimitsSuite(t *testing.T) { suite.Run(t, new(MonsterStatusLimitsSuite)) }

func (s *MonsterStatusLimitsSuite) SetupTest() {
	site := map[string]json.RawMessage{}
	for id, doc := range map[string]string{
		"asleep":  `{"name":"Asleep","changes":[{"cannot":["move","act","notice","speak"]}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`,
		"feasted": `{"name":"Feasted","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`,
	} {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(doc)})
		s.Require().NoError(err, id)
		for k, v := range out.Site {
			site[k] = v
		}
	}
	g, err := status.RulebookGame().WithSite(site)
	s.Require().NoError(err)
	s.game = g
}

// wolf is a wolf holding the statuses ids, and conditions blobs if any.
func (s *MonsterStatusLimitsSuite) wolf(conditions []json.RawMessage, ids ...string) *monster.Monster {
	var held []status.Data
	for _, id := range ids {
		held = append(held, status.Data{ID: id, Link: "giving-" + id})
	}
	m, err := monster.Load(context.Background(), &monster.Data{
		ID: "wolf-1", Name: "Wolf", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 13,
		Statuses: held, Conditions: conditions,
	})
	s.Require().NoError(err)
	return m
}

func (s *MonsterStatusLimitsSuite) TestAsleepThroughASiteStatusPlansNothing() {
	m := s.wolf(nil, "asleep")
	m.ReadStatusesIn(s.game)
	cannot, err := m.CannotAct()
	s.Require().NoError(err)
	s.Equal([]string{"Asleep"}, cannot.Sources)
	s.Zero(m.SlotsLeft(coreCombat.ActionStandard))
	s.Zero(m.SlotsLeft(coreCombat.ActionBonus))
	s.False(combat.CanPay(m, profileOf(coreCombat.ActionStandard)))
	move, err := m.CannotMove()
	s.Require().NoError(err)
	s.True(move.CannotMove)
}

func (s *MonsterStatusLimitsSuite) TestWithNoGameASiteStatusFailsClosed() {
	m := s.wolf(nil, "asleep")
	_, err := m.CannotAct()
	s.ErrorIs(err, status.ErrNotInGame)
	s.Zero(m.SlotsLeft(coreCombat.ActionStandard))
}

func (s *MonsterStatusLimitsSuite) TestRulebookStatusesAloneAreTheSameWithOrWithoutAGame() {
	for _, game := range []*status.Game{nil, s.game} {
		m := s.wolf(nil, "pack_tactics")
		m.ReadStatusesIn(game)
		cannot, err := m.CannotAct()
		s.Require().NoError(err)
		s.False(cannot.CannotAct)
		s.Equal(1, m.SlotsLeft(coreCombat.ActionStandard))
		s.Equal(11, m.GetMaxHitPoints())
	}
}

func (s *MonsterStatusLimitsSuite) TestACarriedConditionMakesItReadByItsConditions() {
	m := s.wolf([]json.RawMessage{json.RawMessage(`{"ref":"dnd5e:monster_traits:pack_tactics","owner_id":"wolf-1"}`)}, "asleep")
	m.ReadStatusesIn(s.game)
	cannot, err := m.CannotAct()
	s.Require().NoError(err)
	s.False(cannot.CannotAct, "one system: its conditions")
	s.Equal(1, m.SlotsLeft(coreCombat.ActionStandard))
}

func (s *MonsterStatusLimitsSuite) TestAStatusRaisesTheMaximumInItsGame() {
	m := s.wolf(nil, "feasted")
	s.Equal(11, m.GetMaxHitPoints(), "with no game: the base")
	m.ReadStatusesIn(s.game)
	s.Equal(13, m.GetMaxHitPoints())
}
