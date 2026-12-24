// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusesTestSuite pins that a sheet carries its held statuses from load to
// save unchanged, and reads none of them for rules.
type StatusesTestSuite struct {
	suite.Suite
	ctx context.Context
}

func TestStatusesTestSuite(t *testing.T) { suite.Run(t, new(StatusesTestSuite)) }

func (s *StatusesTestSuite) SetupTest() { s.ctx = context.Background() }

// held is one status with every field filled and one bare.
func (s *StatusesTestSuite) held() []status.Data {
	return []status.Data{
		{
			ID:    "raging",
			Link:  "rage-1",
			With:  map[string]any{"bonus": 2, "against": []any{"slashing", map[string]any{"type": "piercing"}}},
			Have:  map[string]int{"rounds": 7},
			Marks: []string{"kept end-of-turn", "once strike"},
		},
		{ID: "prone"},
	}
}

func (s *StatusesTestSuite) sheet(statuses []status.Data) *Data {
	return &Data{
		ID:               "char-statuses",
		PlayerID:         "player-1",
		Name:             "Holder",
		Level:            1,
		ProficiencyBonus: 2,
		RaceID:           races.Human,
		ClassID:          classes.Fighter,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 12, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 10, abilities.CHA: 10,
		},
		HitPoints:      12,
		MaxHitPoints:   12,
		EquipmentSlots: EquipmentSlots{},
		Statuses:       statuses,
	}
}

// stored is d as storage hands it back: marshalled and read again.
func (s *StatusesTestSuite) stored(d *Data) *Data {
	raw, err := json.Marshal(d)
	s.Require().NoError(err)
	var out Data
	s.Require().NoError(json.Unmarshal(raw, &out))
	return &out
}

func (s *StatusesTestSuite) marshal(v any) string {
	raw, err := json.Marshal(v)
	s.Require().NoError(err)
	return string(raw)
}

func (s *StatusesTestSuite) TestStrictLoadCarriesStatusesToSave() {
	want := s.marshal(s.held())

	char, err := Load(s.ctx, s.stored(s.sheet(s.held())))
	s.Require().NoError(err)
	data, err := char.ToData()
	s.Require().NoError(err)

	s.Equal(want, s.marshal(data.Statuses))
	s.Equal(want, s.marshal(s.stored(data).Statuses), "and they survive the next save and read")
}

func (s *StatusesTestSuite) TestLenientLoadCarriesStatusesToSave() {
	want := s.marshal(s.held())

	char, err := LoadFromData(s.ctx, s.stored(s.sheet(s.held())), events.NewEventBus())
	s.Require().NoError(err)
	data, err := char.ToData()
	s.Require().NoError(err)

	s.Equal(want, s.marshal(data.Statuses))
	s.False(char.IsDirty(), "carrying statuses through a load is not a change")
}

func (s *StatusesTestSuite) TestASheetWithNoStatusesLeavesTheKeyOut() {
	char, err := Load(s.ctx, s.sheet(nil))
	s.Require().NoError(err)
	data, err := char.ToData()
	s.Require().NoError(err)

	s.Nil(char.Statuses())
	s.NotContains(s.marshal(data), `"statuses"`)
}

func (s *StatusesTestSuite) TestStatusesReturnsACopy() {
	char, err := Load(s.ctx, s.stored(s.sheet(s.held())))
	s.Require().NoError(err)
	want := s.marshal(char.Statuses())

	got := char.Statuses()
	got[0].ID = "changed"
	got[0].With["bonus"] = 99
	got[0].With["against"].([]any)[1].(map[string]any)["type"] = "fire"
	got[0].Have["rounds"] = 0
	got[0].Marks[0] = "changed"
	got[1].Marks = append(got[1].Marks, "new")

	s.Equal(want, s.marshal(char.Statuses()))
}

func (s *StatusesTestSuite) TestSetStatusesReplacesACopyAndMarksDirty() {
	char, err := Load(s.ctx, s.sheet(nil))
	s.Require().NoError(err)
	s.Require().False(char.IsDirty())

	in := s.held()
	char.SetStatuses(in)
	s.True(char.IsDirty())

	in[0].Have["rounds"] = 0
	data, err := char.ToData()
	s.Require().NoError(err)
	s.Equal(s.marshal(s.held()), s.marshal(data.Statuses), "the caller's list is not the sheet's")
}

func (s *StatusesTestSuite) TestSetStatusesWithTheSameListIsNotAChange() {
	char, err := Load(s.ctx, s.sheet(s.held()))
	s.Require().NoError(err)

	char.SetStatuses(char.Statuses())
	s.False(char.IsDirty())

	empty, err := Load(s.ctx, s.sheet(nil))
	s.Require().NoError(err)
	empty.SetStatuses([]status.Data{})
	s.False(empty.IsDirty(), "nil and empty are the same list")
}
