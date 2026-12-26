// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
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
	words := map[string]json.RawMessage{}
	for id, doc := range map[string]string{
		"asleep":  `{"name":"Asleep","changes":[{"cannot":["move","act","notice","speak"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
		"feasted": `{"name":"Feasted","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
		"warmed":  `{"name":"Warmed by the kitchen","changes":[{"initiative":1}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
	} {
		s.Require().Empty(status.CheckWorld(map[string]json.RawMessage{id: json.RawMessage(doc)}, id), id)
		words[id] = json.RawMessage(doc)
	}
	g, err := status.RulebookGame().WithWorld(words)
	s.Require().NoError(err)
	s.game = g
}

// wolf is a wolf holding the statuses ids.
func (s *MonsterStatusLimitsSuite) wolf(ids ...string) *monster.Monster {
	var held []status.Data
	for _, id := range ids {
		held = append(held, status.Data{ID: id, Link: "giving-" + id})
	}
	m, err := monster.Load(context.Background(), &monster.Data{
		ID: "wolf-1", Name: "Wolf", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 13,
		AbilityScores: shared.AbilityScores{abilities.STR: 12, abilities.DEX: 15, abilities.CON: 12,
			abilities.INT: 3, abilities.WIS: 12, abilities.CHA: 6},
		Statuses: held,
	})
	s.Require().NoError(err)
	return m
}

func (s *MonsterStatusLimitsSuite) TestAsleepThroughASiteStatusPlansNothing() {
	m := s.wolf("asleep")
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
	m := s.wolf("asleep")
	_, err := m.CannotAct()
	s.ErrorIs(err, status.ErrNotInGame)
	s.Zero(m.SlotsLeft(coreCombat.ActionStandard))
}

// Read over a game whose list lacks it (the rulebook's alone), a world
// status loads inert, gone from the world's list: it takes nothing away and
// nothing fails, the rule the character's reads follow.
func (s *MonsterStatusLimitsSuite) TestInAGameLackingItASiteStatusIsInert() {
	m := s.wolf("asleep", "feasted")
	m.ReadStatusesIn(status.RulebookGame())
	limits, err := m.StatusLimits()
	s.Require().NoError(err)
	s.Empty(limits.Cannot[status.CanAct])
	s.Empty(limits.MaxHitPoints)
	s.Equal(1, m.SlotsLeft(coreCombat.ActionStandard))
	s.Equal(11, m.GetMaxHitPoints())
}

func (s *MonsterStatusLimitsSuite) TestRulebookStatusesAloneAreTheSameWithOrWithoutAGame() {
	for _, game := range []*status.Game{nil, s.game} {
		m := s.wolf("pack_tactics")
		m.ReadStatusesIn(game)
		cannot, err := m.CannotAct()
		s.Require().NoError(err)
		s.False(cannot.CannotAct)
		s.Equal(1, m.SlotsLeft(coreCombat.ActionStandard))
		s.Equal(11, m.GetMaxHitPoints())
	}
}

func (s *MonsterStatusLimitsSuite) TestAStatusRaisesTheMaximumInItsGame() {
	m := s.wolf("feasted")
	s.Equal(11, m.GetMaxHitPoints(), "with no game: the base")
	m.ReadStatusesIn(s.game)
	s.Equal(13, m.GetMaxHitPoints())
}

func (s *MonsterStatusLimitsSuite) TestASavedSheetReadsItsSlotsInTheGameItIsGiven() {
	saved := func(id string) *monster.Data {
		return &monster.Data{ID: "wolf-1", Name: "Wolf", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 13,
			Statuses: []status.Data{{ID: id, Link: "giving-" + id}}}
	}
	asleep := saved("asleep")
	s.Zero(asleep.SlotsLeft(coreCombat.ActionStandard), "with no game a site's status fails closed")
	asleep.ReadStatusesIn(s.game)
	s.Zero(asleep.SlotsLeft(coreCombat.ActionStandard), "asleep in its game")
	awake := saved("pack_tactics")
	s.Equal(1, awake.SlotsLeft(coreCombat.ActionStandard))
	awake.ReadStatusesIn(s.game)
	s.Equal(1, awake.SlotsLeft(coreCombat.ActionStandard))

	raw, err := json.Marshal(asleep)
	s.Require().NoError(err)
	var back monster.Data
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Zero(back.SlotsLeft(coreCombat.ActionStandard), "decoded again, the game is gone and it fails closed")
}

func (s *MonsterStatusLimitsSuite) TestAStatusAddsToInitiativeInItsGame() {
	m := s.wolf("warmed")
	_, err := m.Initiative()
	s.ErrorIs(err, status.ErrNotInGame)
	m.ReadStatusesIn(s.game)
	out, err := m.Initiative()
	s.Require().NoError(err)
	s.Equal(3, out.Total, "Dexterity's 2 and the kitchen's 1")
	s.Equal("Warmed by the kitchen", out.Contributions[len(out.Contributions)-1].Source)
}

func (s *MonsterStatusLimitsSuite) TestRulebookStatusesAddNothingToInitiativeWithOrWithoutAGame() {
	for _, game := range []*status.Game{nil, s.game} {
		m := s.wolf("pack_tactics")
		m.ReadStatusesIn(game)
		out, err := m.Initiative()
		s.Require().NoError(err)
		s.Equal(2, out.Total)
	}
}

// fedWolf is the wolf holding feasted, at hp hit points, read in the game.
func (s *MonsterStatusLimitsSuite) fedWolf(hp int, ids ...string) *monster.Monster {
	var held []status.Data
	for _, id := range ids {
		held = append(held, status.Data{ID: id, Link: "giving-" + id})
	}
	m, err := monster.Load(context.Background(), &monster.Data{
		ID: "wolf-1", Name: "Wolf", HitPoints: hp, MaxHitPoints: 11, ArmorClass: 13,
		AbilityScores: shared.AbilityScores{abilities.STR: 12, abilities.DEX: 15, abilities.CON: 12,
			abilities.INT: 3, abilities.WIS: 12, abilities.CHA: 6},
		Statuses: held,
	})
	s.Require().NoError(err)
	s.Equal(hp, m.GetHitPoints(), "a load never caps")
	return m
}

func (s *MonsterStatusLimitsSuite) TestAnEndedRaiseTakesTheHitPointsAboveIt() {
	m := s.fedWolf(13, "feasted", "warmed")
	m.ReadStatusesIn(s.game)
	m.SetStatuses([]status.Data{{ID: "feasted", Link: "giving-feasted"}})
	s.Equal(13, m.GetHitPoints(), "warmed does not touch the maximum")
	m.SetStatuses(nil)
	s.Equal(11, m.GetHitPoints(), "feasted ended: 13 becomes the base 11")
	s.True(m.IsDirty())
}

func (s *MonsterStatusLimitsSuite) TestWithNoGameASiteStatusIsNeverCappedAgainst() {
	m := s.fedWolf(13, "feasted", "warmed")
	m.SetStatuses([]status.Data{{ID: "feasted", Link: "giving-feasted"}})
	s.Equal(13, m.GetHitPoints())
}

func (s *MonsterStatusLimitsSuite) TestOneReadOfTheLimitsAnswersEveryAsk() {
	m := s.wolf("asleep")
	m.ReadStatusesIn(s.game)
	limits, err := m.StatusLimits()
	s.Require().NoError(err)

	move, err := m.CannotMove()
	s.Require().NoError(err)
	s.Equal(move, status.CannotMoveOf(limits))
	act, err := m.CannotAct()
	s.Require().NoError(err)
	s.Equal(act, status.CannotActOf(limits))
	notice, err := m.CannotNotice()
	s.Require().NoError(err)
	s.Equal(notice, status.CannotNoticeOf(limits))
	speak, err := m.CannotSpeak()
	s.Require().NoError(err)
	s.Equal(speak, status.CannotSpeakOf(limits))
	s.True(act.CannotAct)
}
