// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// DecodeSuite is the bad data of the bench's conditions_test.go, and the
// refusals the leaf adds: again unwritten, a mark with no name.
type DecodeSuite struct{ suite.Suite }

func TestDecodeSuite(t *testing.T) { suite.Run(t, new(DecodeSuite)) }

// Data that does not say a known thing fails, and says where.
func (s *DecodeSuite) TestBadData() {
	for _, bad := range []struct{ data, err string }{
		{`{"again": "replace", "effects": [{"on": ["attack"], "do": [{"kind": "frightened"}]}]}`, `effect 0, do 0: unknown kind "frightened"`},
		// become had no reader (rpg-project#2045): written on the one
		// question it answered, it is an unknown kind like any other.
		{`{"again": "replace", "effects": [{"on": ["sheet"], "do": [{"kind": "become", "armor_class": 12}]}]}`, `effect 0, do 0: unknown kind "become"`},
		{`{"again": "replace", "effects": [{"on": ["speed"], "do": [{"kind": "bonus", "feet": -10}]}]}`, `effect 0, do 0 (bonus): json: unknown field "feet"`},
		{`{"again": "replace", "effects": [{"on": ["attack"], "do": [{"amount": 2}]}]}`, `effect 0, do 0: no kind`},
		{`{"again": "replace", "effects": [{"on": ["attack"], "then": []}]}`, `decode status: json: unknown field "then"`},
		{`{"again": "replace", "effects": [{"on": ["damage"], "drain": {"sneak_atack": 1}}]}`, `effect 0 drains "sneak_atack", which is not a declared resource`},
		{`{"again": "replace", "resources": {"uses": {"max": 1}}, "effects": [{"on": ["damage"], "drain": {"uses": 1}, "else": "explode"}]}`, `decode status: json: unknown field "else"`},
		{`{"again": "strongest"}`, `unknown again "strongest"`},
		{`{"again": "replace", "effects": [{"on": ["atack"]}]}`, `effect 0: unknown event "atack"`},
		{`{"again": "replace", "effects": [{"on": ["attack"], "when": [{"reech": ["melee"]}]}]}`, `effect 0: unknown fact "reech"`},
	} {
		_, err := status.Decode("decoded", []byte(bad.data))
		s.EqualError(err, bad.err, bad.data)
	}
}

// What the leaf forces on the data: again written, a name on a mark.
func (s *DecodeSuite) TestTheLeafsRefusals() {
	for _, bad := range []struct{ data, err string }{
		{`{"effects": [{"on": ["attack"]}]}`, `again is not set: write "replace", "stack", "overlap", "ignore" or "deepen"`},
		{`{"again": "stack", "effects": [{"on": ["damage"], "once_per": "turn_start"}]}`,
			`effect 0 is once per turn_start and has no name to keep its mark under`},
		{`{"again": "stack", "ends": [{"on": ["turn_end"], "unless": ["attack"]}]}`, `ending 0 has unless and no name to keep its mark under`},
		{`{"again": "stack", "effects": [{"name": "a", "on": ["attack"]}, {"name": "a", "on": ["save"]}]}`, `two effects are named "a"`},
		{`{"again": "stack", "ends": [{"on": []}]}`, `ending 0 is on no event`},
		{`{"again": "stack", "effects": [{"name": "a", "once_per": "tern_start", "on": ["attack"]}]}`, `effect 0: once per unknown event "tern_start"`},
	} {
		_, err := status.Decode("decoded", []byte(bad.data))
		s.EqualError(err, bad.err, bad.data)
	}
}

// A when may read the status's own pool by name, and refuses a typo of it.
func (s *DecodeSuite) TestOwnPoolIsAFact() {
	_, err := status.Decode("decoded", []byte(`{"again": "replace", "resources": {"dice": {"max": 1}}, "effects": [{"on": ["damage"], "when": [{"dise": ["some"]}]}]}`))
	s.EqualError(err, `effect 0: unknown fact "dise"`)
	_, err = status.Decode("decoded", []byte(`{"again": "replace", "resources": {"dice": {"max": 1}}, "effects": [{"on": ["damage"], "when": [{"dice": ["some"]}]}]}`))
	s.Require().NoError(err)
}

// A deepening status is written with "again": "deepen" and "deepens" (the
// resource it fills and by how much), and Encode writes both back, so a
// status written in Go keeps them through NewGame.
func (s *DecodeSuite) TestADeepeningReadsAndWritesBack() {
	st, err := status.Decode("worsening", []byte(`{"again": "deepen", "resources": {"level": {"max": 6, "start": 1}}, "deepens": {"resource": "level", "by": 1}}`))
	s.Require().NoError(err)
	s.Equal(effects.Deepen, st.Again)
	s.Equal(effects.Deepening{Resource: "level", By: pools.Amount{N: 1}}, st.Deepens)

	text, err := status.Encode(st)
	s.Require().NoError(err)
	again, err := status.Decode("worsening", text)
	s.Require().NoError(err)
	s.Equal(st.Deepens, again.Deepens, "the deepening survives Encode: %s", text)
}

// The leaf's refusals of a deepening reach the data in its own words.
func (s *DecodeSuite) TestADeepeningIsRefusedInTheLeafsWords() {
	for _, bad := range []struct{ data, err string }{
		{`{"again": "deepen", "resources": {"level": {"max": 6, "start": 1}}}`,
			`again is "deepen" and deepens nothing: name the resource it fills and by how much`},
		{`{"again": "deepen", "resources": {"level": {"max": 6, "start": 1}}, "deepens": {"resource": "level", "by": "all"}}`,
			`deepens "level" by all of it: a deepening fills by a fixed number`},
		{`{"again": "stack", "resources": {"level": {"max": 6, "start": 1}}, "deepens": {"resource": "level", "by": 1}}`,
			`deepens "level", which only again "deepen" does: a "stack" giving never deepens`},
	} {
		_, err := status.Decode("decoded", []byte(bad.data))
		s.EqualError(err, bad.err, bad.data)
	}
}
