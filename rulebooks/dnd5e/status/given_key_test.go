// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GivenKeySuite is a giving as one text: read back, given, saved and keyed
// again it is the same text.
type GivenKeySuite struct {
	suite.Suite
	game *status.Game
}

func TestGivenKeySuite(t *testing.T) { suite.Run(t, new(GivenKeySuite)) }

func (s *GivenKeySuite) SetupTest() {
	g, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{
		// passing-word applies blessed to its holder with a whole object
		// given at its giving: a nested value.
		"passing-word": json.RawMessage(`{"again":"stack","effects":[{"name":"pass","on":["taken"],` +
			`"do":[{"kind":"apply","status":"blessed","to":"holder","with":"$pass"}]}]}`),
	})
	s.Require().NoError(err)
	s.game = g
}

// roundTrip keys with, reads the key back with encoding/json, gives id
// with what it read, and keys the held status's saved With.
func (s *GivenKeySuite) roundTrip(id string, with map[string]any) (key, again string) {
	key, err := status.GivenKey(with)
	s.Require().NoError(err)
	var read map[string]any
	s.Require().NoError(json.Unmarshal([]byte(key), &read))
	out, err := s.game.Give(&status.GiveInput{ID: id, With: read})
	s.Require().NoError(err, id)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	again, err = status.GivenKey(data.With)
	s.Require().NoError(err)
	return key, again
}

func (s *GivenKeySuite) TestAStringHoleRoundTrips() {
	key, again := s.roundTrip("vulnerability", map[string]any{"type": "fire", status.GiverHole: "ogre-1"})
	s.Equal(`{"giver":"ogre-1","type":"fire"}`, key)
	s.Equal(key, again)
}

func (s *GivenKeySuite) TestANumberRoundTrips() {
	key, again := s.roundTrip("blade_ward", map[string]any{status.NumberTurnEnds: 2, status.GiverHole: "wizard-1"})
	s.Equal(`{"giver":"wizard-1","turn_ends":2}`, key, "an int and the float64 read back both write 2")
	s.Equal(key, again)
}

func (s *GivenKeySuite) TestANestedValueRoundTrips() {
	key, again := s.roundTrip("passing-word", map[string]any{
		"pass": map[string]any{"z": []any{2.5, "b"}, "a": map[string]any{"y": 1, "x": "<&>"}},
	})
	s.Equal(`{"pass":{"a":{"x":"<&>","y":1},"z":[2.5,"b"]}}`, key)
	s.Equal(key, again)
}

// Two withs equal up to key order, at every level, give one key; the link
// is left out, the giver kept.
func (s *GivenKeySuite) TestKeyOrderAndTheLinkDoNotChangeTheKey() {
	one, err := status.GivenKey(map[string]any{"b": 1, "a": map[string]any{"d": "x", "c": 2.0}, status.LinkHole: "bless#1"})
	s.Require().NoError(err)
	two, err := status.GivenKey(map[string]any{"a": map[string]any{"c": 2, "d": "x"}, "b": 1.0, status.LinkHole: "bless#2"})
	s.Require().NoError(err)
	s.Equal(`{"a":{"c":2,"d":"x"},"b":1}`, one)
	s.Equal(one, two)

	withGiver, err := status.GivenKey(map[string]any{"b": 1, status.GiverHole: "cleric-1"})
	s.Require().NoError(err)
	s.Equal(`{"b":1,"giver":"cleric-1"}`, withGiver)
}

func (s *GivenKeySuite) TestNothingGivenIsEmpty() {
	for name, with := range map[string]map[string]any{"nil": nil, "empty": {}, "only a link": {status.LinkHole: "bless#1"}} {
		key, err := status.GivenKey(with)
		s.Require().NoError(err, name)
		s.Empty(key, name)
	}
}

func (s *GivenKeySuite) TestAValueJSONCannotWriteFails() {
	_, err := status.GivenKey(map[string]any{"f": func() {}})
	s.Error(err)
}
