// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// siteAsleep is a site's asleep: it takes moving, acting, noticing and
// speaking away, as the castle writes it.
const siteAsleep = `{"name":"Asleep","changes":[{"cannot":["move","act","notice","speak"]}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"}],"again":"refused"}`

// siteFeasted is a site's status that raises maximum hit points by two.
const siteFeasted = `{"name":"Feasted","changes":[{"max_hit_points":2}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// siteWarmed is the castle kitchen's warmth: one more on initiative.
const siteWarmed = `{"name":"Warmed by the kitchen","changes":[{"initiative":1}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// StatusLimitsSuite is a live character's own limits read from its
// statuses over the game its host gives it (ReadStatusesIn): its slots,
// what it may use, its maximum hit points; failing closed with no game
// for a site's status; and read by its conditions when it holds any.
type StatusLimitsSuite struct {
	suite.Suite
	ctx  context.Context
	bus  events.EventBus
	game *status.Game
}

func TestStatusLimitsSuite(t *testing.T) { suite.Run(t, new(StatusLimitsSuite)) }

func (s *StatusLimitsSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	words := map[string]json.RawMessage{}
	for id, doc := range map[string]string{"asleep": siteAsleep, "feasted": siteFeasted, "warmed": siteWarmed} {
		s.Require().Empty(status.CheckWorld(map[string]json.RawMessage{id: json.RawMessage(doc)}, id), id)
		words[id] = json.RawMessage(doc)
	}
	g, err := status.RulebookGame().WithWorld(words)
	s.Require().NoError(err)
	s.game = g
}

// holding is the loaded monk holding the statuses ids, as the game gives them.
func (s *StatusLimitsSuite) holding(ids ...string) *Character {
	monk := &SheetLedgerTestSuite{}
	char, err := LoadFromData(s.ctx, monk.monk(), s.bus)
	s.Require().NoError(err)
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	var held []status.Data
	for _, id := range ids {
		given, err := s.game.Give(&status.GiveInput{ID: id, With: map[string]any{status.GiverHole: "someone"}})
		s.Require().NoError(err, id)
		given.Status.Link = "giving-" + id
		data, err := status.ToData(given.Status)
		s.Require().NoError(err)
		held = append(held, data)
	}
	char.SetStatuses(held)
	markSaved(char)
	return char
}

// slots is what the character has left of each slot.
func slots(char *Character) []int {
	return []int{char.SlotsLeft(coreCombat.ActionStandard), char.SlotsLeft(coreCombat.ActionBonus), char.SlotsLeft(coreCombat.ActionReaction)}
}

func (s *StatusLimitsSuite) TestAsleepThroughASiteStatusHasNoSlotsAndNoUsableRow() {
	char := s.holding("asleep")
	char.ReadStatusesIn(s.game)
	cannot, err := char.CannotAct()
	s.Require().NoError(err)
	s.True(cannot.CannotAct)
	s.Equal([]string{"Asleep"}, cannot.Sources)
	s.Equal([]int{0, 0, 0}, slots(char))
	s.False(combat.CanPay(char, &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}))
	rows := char.AvailableAbilities()
	s.NotEmpty(rows)
	for _, row := range rows {
		if row.ActionType == coreCombat.ActionFree {
			continue
		}
		s.False(row.CanUse, "%s is not usable asleep", row.Name)
		s.Contains(row.Reason, "Asleep", "%s says why", row.Name)
	}
	for name, ask := range map[string]func() (bool, []string, error){
		"move":   func() (bool, []string, error) { o, err := char.CannotMove(); return o.CannotMove, o.Sources, err },
		"notice": func() (bool, []string, error) { o, err := char.CannotNotice(); return o.CannotNotice, o.Sources, err },
		"speak":  func() (bool, []string, error) { o, err := char.CannotSpeak(); return o.CannotSpeak, o.Sources, err },
	} {
		taken, by, err := ask()
		s.Require().NoError(err, name)
		s.True(taken, name)
		s.Equal([]string{"Asleep"}, by, name)
	}
	s.Equal(1, char.GetActionEconomy().ActionsRemaining, "asking spends nothing")
	s.False(char.IsDirty())
}

func (s *StatusLimitsSuite) TestWithNoGameASiteStatusFailsClosedAndSaysWhy() {
	char := s.holding("asleep")
	_, err := char.CannotAct()
	s.Require().Error(err)
	s.ErrorIs(err, status.ErrNotInGame, "cannot read, not cannot act")
	s.Equal([]int{0, 0, 0}, slots(char), "an unreadable status fails closed")
	_, err = char.CannotMove()
	s.ErrorIs(err, status.ErrNotInGame)
}

func (s *StatusLimitsSuite) TestRulebookStatusesAloneAreTheSameWithOrWithoutAGame() {
	for _, game := range []*status.Game{nil, s.game} {
		char := s.holding("dodging")
		char.ReadStatusesIn(game)
		cannot, err := char.CannotAct()
		s.Require().NoError(err)
		s.False(cannot.CannotAct)
		s.Equal([]int{1, 1, 1}, slots(char))
		s.Equal(32, char.GetMaxHitPoints())
	}
}

func (s *StatusLimitsSuite) TestAStatusRaisesTheMaximumInItsGame() {
	char := s.holding("feasted")
	s.Equal(32, char.GetMaxHitPoints(), "with no game the site's status cannot be read: the base")
	char.ReadStatusesIn(s.game)
	s.Equal(34, char.GetMaxHitPoints())
}

func (s *StatusLimitsSuite) TestACopyCarriesTheGameAndALoadDoesNot() {
	char := s.holding("asleep")
	char.ReadStatusesIn(s.game)
	copied := *char
	s.Equal([]int{0, 0, 0}, slots(&copied))
	data, err := char.ToData()
	s.Require().NoError(err)
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	s.NotContains(string(raw), "status_game", "the game is never saved")
	reloaded, err := LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)
	_, err = reloaded.CannotAct()
	s.ErrorIs(err, status.ErrNotInGame, "after a load the host sets the game again")
}

func (s *StatusLimitsSuite) TestAStatusAddsToInitiativeInItsGame() {
	char := s.holding("warmed")
	_, err := char.Initiative()
	s.ErrorIs(err, status.ErrNotInGame, "with no game the site's status cannot be read")
	char.ReadStatusesIn(s.game)
	out, err := char.Initiative()
	s.Require().NoError(err)
	s.Equal(4, out.Total, "Dexterity's 3 and the kitchen's 1")
	s.Len(out.Contributions, 2)
	s.Equal("Dexterity", out.Contributions[0].Source)
	s.Equal(status.RefOf("warmed"), out.Contributions[1].Ref)
	s.Equal("Warmed by the kitchen", out.Contributions[1].Source)
	s.Equal(1, out.Contributions[1].Amount)
}

func (s *StatusLimitsSuite) TestRulebookStatusesAddNothingToInitiativeWithOrWithoutAGame() {
	for _, game := range []*status.Game{nil, s.game} {
		char := s.holding("dodging")
		char.ReadStatusesIn(game)
		out, err := char.Initiative()
		s.Require().NoError(err)
		s.Equal(3, out.Total)
	}
}

// A held status gone from the world's list is read as nothing in the
// game: the rest of what she holds still reads, her slots are whole, and
// a long rest (which reads her maximum) goes ahead.
func (s *StatusLimitsSuite) TestAStatusGoneFromTheListReadsAsNothingInItsGame() {
	char := s.holding("asleep", "feasted")
	without, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"feasted": json.RawMessage(siteFeasted)})
	s.Require().NoError(err)
	char.ReadStatusesIn(without)
	cannot, err := char.CannotAct()
	s.Require().NoError(err)
	s.False(cannot.CannotAct, "asleep is gone: it takes nothing")
	s.Equal([]int{1, 1, 1}, slots(char))
	s.Equal(34, char.GetMaxHitPoints(), "feasted still reads")
	_, err = char.LongRest(s.ctx)
	s.Require().NoError(err)
}

func (s *StatusLimitsSuite) TestOneReadOfTheLimitsAnswersEveryAsk() {
	char := s.holding("asleep", "feasted")
	char.ReadStatusesIn(s.game)
	limits, err := char.StatusLimits()
	s.Require().NoError(err)

	move, err := char.CannotMove()
	s.Require().NoError(err)
	s.Equal(move, status.CannotMoveOf(limits))
	act, err := char.CannotAct()
	s.Require().NoError(err)
	s.Equal(act, status.CannotActOf(limits))
	notice, err := char.CannotNotice()
	s.Require().NoError(err)
	s.Equal(notice, status.CannotNoticeOf(limits))
	speak, err := char.CannotSpeak()
	s.Require().NoError(err)
	s.Equal(speak, status.CannotSpeakOf(limits))
	s.True(act.CannotAct)
	s.NotEmpty(limits.MaxHitPoints)
}
