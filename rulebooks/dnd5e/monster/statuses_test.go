// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusesTestSuite pins that a monster carries its held statuses from load to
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
		ID:   "skel-statuses",
		Name: "Skeleton",
		Ref:  refs.Monsters.Skeleton(),
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 14, abilities.CON: 15,
			abilities.INT: 6, abilities.WIS: 8, abilities.CHA: 5,
		},
		HitPoints:        13,
		MaxHitPoints:     13,
		ArmorClass:       13,
		ProficiencyBonus: 2,
		Speed:            SpeedData{Walk: 30},
		Statuses:         statuses,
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

	m, err := Load(s.ctx, s.stored(s.sheet(s.held())))
	s.Require().NoError(err)
	data := m.ToData()

	s.Equal(want, s.marshal(data.Statuses))
	s.Equal(want, s.marshal(s.stored(data).Statuses), "and they survive the next save and read")
}

func (s *StatusesTestSuite) TestLenientLoadCarriesStatusesToSave() {
	want := s.marshal(s.held())

	m, err := LoadFromData(s.ctx, s.stored(s.sheet(s.held())), events.NewEventBus())
	s.Require().NoError(err)
	data := m.ToData()

	s.Equal(want, s.marshal(data.Statuses))
	s.False(m.IsDirty(), "carrying statuses through a load is not a change")
}

func (s *StatusesTestSuite) TestASheetWithNoStatusesLeavesTheKeyOut() {
	m, err := Load(s.ctx, s.sheet(nil))
	s.Require().NoError(err)
	data := m.ToData()

	s.Nil(m.Statuses())
	s.NotContains(s.marshal(data), `"statuses"`)
}

func (s *StatusesTestSuite) TestStatusesReturnsACopy() {
	m, err := Load(s.ctx, s.stored(s.sheet(s.held())))
	s.Require().NoError(err)
	want := s.marshal(m.Statuses())

	got := m.Statuses()
	got[0].ID = "changed"
	got[0].With["bonus"] = 99
	got[0].With["against"].([]any)[1].(map[string]any)["type"] = "fire"
	got[0].Have["rounds"] = 0
	got[0].Marks[0] = "changed"
	got[1].Marks = append(got[1].Marks, "new")

	s.Equal(want, s.marshal(m.Statuses()))
}

func (s *StatusesTestSuite) TestSetStatusesReplacesACopyAndMarksDirty() {
	m, err := Load(s.ctx, s.sheet(nil))
	s.Require().NoError(err)
	s.Require().False(m.IsDirty())

	in := s.held()
	m.SetStatuses(in)
	s.True(m.IsDirty())

	in[0].Have["rounds"] = 0
	data := m.ToData()
	s.Equal(s.marshal(s.held()), s.marshal(data.Statuses), "the caller's list is not the sheet's")
}

func (s *StatusesTestSuite) TestSetStatusesWithTheSameListIsNotAChange() {
	m, err := Load(s.ctx, s.sheet(s.held()))
	s.Require().NoError(err)

	m.SetStatuses(m.Statuses())
	s.False(m.IsDirty())

	empty, err := Load(s.ctx, s.sheet(nil))
	s.Require().NoError(err)
	empty.SetStatuses([]status.Data{})
	s.False(empty.IsDirty(), "nil and empty are the same list")
}
