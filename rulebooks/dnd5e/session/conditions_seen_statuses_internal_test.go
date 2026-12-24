// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusSightingSuite holds the conditions seam's answer on the statuses
// path (session-plan P4): a sheet read from its statuses is seen holding
// them, each with what it was given with.
type StatusSightingSuite struct {
	suite.Suite
	data  *SessionData
	chars *equipmentCharacters
	seam  equipmentSeam
}

func TestStatusSightingSuite(t *testing.T) { suite.Run(t, new(StatusSightingSuite)) }

func (s *StatusSightingSuite) SetupTest() {
	s.data = &SessionData{}
	s.chars = &equipmentCharacters{byID: map[string]*character.Data{}}
	s.seam = equipmentBeside(standingSeam{
		ctx: context.Background(), sheets: storeOf(s.chars), data: s.data,
		kinds: map[string]encounter.MemberKind{"player": encounter.KindPlayer, "goblin": encounter.KindMonster},
		facts: newSheetFactsMemo(func(context.Context, *SessionData) (*status.Game, error) {
			return status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
		}),
	})
}

// givenKey is with as a sighting spells it.
func (s *StatusSightingSuite) givenKey(with map[string]any) string {
	key, err := status.GivenKey(with)
	s.Require().NoError(err)
	return key
}

// TestASightingCarriesWhatItsStatusWasGivenWith: each held status is seen as
// its ref, its link as the source, and what it was given with as
// [status.GivenKey] writes it, in sheet order, for a player and a monster.
func (s *StatusSightingSuite) TestASightingCarriesWhatItsStatusWasGivenWith() {
	s.chars.byID["player"] = &character.Data{ID: "player", Statuses: []status.Data{
		{ID: "blessed", Link: "bless-1"},
		{ID: "vulnerability", With: map[string]any{"type": "slashing"}},
	}}
	s.data.NPCs = []monster.Data{{ID: "goblin", Statuses: []status.Data{
		{ID: "helped", Link: "help-1", With: map[string]any{status.GiverHole: "player"}},
	}}}

	got, err := s.seam.Conditions([]encounter.MemberID{"player", "goblin"})
	s.Require().NoError(err)

	s.Equal(map[encounter.MemberID]*encounter.ConditionSet{
		"player": {Conditions: []encounter.SeenCondition{
			{ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:blessed", SourceID: "bless-1"}},
			{
				ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:vulnerability"},
				Given:        s.givenKey(map[string]any{"type": "slashing"}),
			},
		}},
		"goblin": {Conditions: []encounter.SeenCondition{{
			ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:helped", SourceID: "help-1"},
			Given:        s.givenKey(map[string]any{status.GiverHole: "player"}),
		}}},
	}, got)
	s.NotEmpty(got["player"].Conditions[1].Given, "a status given with something says what")
}

// TestASheetHoldingAConditionIsSeenHoldingItsConditionsOnly: until the flip a
// creature holds both, and one still holding a condition is read as today,
// so no sighting reports both systems ([readsStatuses]).
func (s *StatusSightingSuite) TestASheetHoldingAConditionIsSeenHoldingItsConditionsOnly() {
	prone, err := conditions.NewProneCondition("player").ToJSON()
	s.Require().NoError(err)
	s.chars.byID["player"] = &character.Data{ID: "player",
		Conditions: []json.RawMessage{prone}, Statuses: []status.Data{{ID: "blessed", Link: "bless-1"}}}

	got, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err)

	s.Equal([]encounter.SeenCondition{{ConditionKey: encounter.ConditionKey{
		ConditionRef: conditions.NewProneCondition("player").Ref().String()}}}, got["player"].Conditions)
}

// TestStatusesAreNotSeenWhileStatusesAreNotLive: with no game (the switch
// off) a sheet holding only statuses is seen holding nothing, as today.
func (s *StatusSightingSuite) TestStatusesAreNotSeenWhileStatusesAreNotLive() {
	s.seam.facts = nil
	s.chars.byID["player"] = &character.Data{ID: "player", Statuses: []status.Data{{ID: "blessed"}}}

	got, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err)

	s.Require().NotNil(got["player"])
	s.Empty(got["player"].Conditions)
}

// TestAChangedGivingIsAChangedSighting: the same status under the same link,
// given again with different values, fingerprints differently, so a watcher
// who saw the first giving is re-looked; the same giving fingerprints the
// same.
func (s *StatusSightingSuite) TestAChangedGivingIsAChangedSighting() {
	s.chars.byID["player"] = &character.Data{ID: "player", Statuses: []status.Data{
		{ID: "vulnerability", Link: "curse-1", With: map[string]any{"type": "fire"}},
	}}
	before, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err)
	again, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err)
	s.Equal(conditionFingerprint(before["player"]), conditionFingerprint(again["player"]))

	s.chars.byID["player"].Statuses[0].With = map[string]any{"type": "cold"}
	after, err := s.seam.Conditions([]encounter.MemberID{"player"})
	s.Require().NoError(err)

	s.Equal(before["player"].Conditions[0].ConditionKey, after["player"].Conditions[0].ConditionKey,
		"the same status under the same link")
	s.NotEqual(conditionFingerprint(before["player"]), conditionFingerprint(after["player"]),
		"given again with different values is a changed sighting")
}
