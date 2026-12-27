// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pools_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// PoolsSuite covers the pool: drain, fill, all, a named number, the typed
// short, and the declared-resource and range checks.
type PoolsSuite struct{ suite.Suite }

func TestPoolsSuite(t *testing.T) { suite.Run(t, new(PoolsSuite)) }

func drain(name string, a pools.Amount) pools.Change {
	return pools.Change{Drain: map[string]pools.Amount{name: a}}
}

func fill(name string, a pools.Amount) pools.Change {
	return pools.Change{Fill: map[string]pools.Amount{name: a}}
}

// The bench's waterskin of three sips, step by step.
func (s *PoolsSuite) TestWaterskin() {
	skin := pools.Pool{"water": {Max: 3, Have: 3}}
	sip := drain("water", pools.Amount{N: 1})
	spill := drain("water", pools.Amount{From: "spilled"})
	refill := fill("water", pools.Amount{All: true})
	empty := drain("water", pools.Amount{All: true})

	steps := []struct {
		what    string
		change  pools.Change
		numbers map[string]int
		short   bool
		water   int
	}{
		{"sip", sip, nil, false, 2},
		{"spill 2", spill, map[string]int{"spilled": 2}, false, 0},
		{"spill 5", spill, map[string]int{"spilled": 5}, false, 0},
		{"empty", empty, nil, false, 0},
		{"sip", sip, nil, true, 0},
		{"refill", refill, nil, false, 3},
		{"empty", empty, nil, false, 0},
	}
	for _, step := range steps {
		next, err := skin.Apply(step.change, step.numbers)
		if step.short {
			var short *pools.Short
			s.Require().ErrorAs(err, &short, step.what)
		} else {
			s.Require().NoError(err, step.what)
		}
		skin = next
		s.Equal(step.water, skin["water"].Have, step.what)
	}
}

func (s *PoolsSuite) TestDrainTakesExactly() {
	p := pools.Pool{"ki": {Max: 4, Have: 3}}
	after, err := p.Apply(drain("ki", pools.Amount{N: 2}), nil)
	s.Require().NoError(err)
	s.Equal(pools.Resource{Max: 4, Have: 1}, after["ki"])
	s.Equal(pools.Resource{Max: 4, Have: 3}, p["ki"], "the receiver is left alone")
}

func (s *PoolsSuite) TestFillStopsAtMax() {
	p := pools.Pool{"ki": {Max: 4, Have: 3}}
	after, err := p.Apply(fill("ki", pools.Amount{N: 5}), nil)
	s.Require().NoError(err)
	s.Equal(pools.Resource{Max: 4, Have: 4}, after["ki"])
}

func (s *PoolsSuite) TestAllDrainsAndFillsEverything() {
	p := pools.Pool{"hp": {Max: 10, Have: 6}}
	drained, err := p.Apply(drain("hp", pools.Amount{All: true}), nil)
	s.Require().NoError(err)
	s.Equal(0, drained["hp"].Have)

	filled, err := drained.Apply(fill("hp", pools.Amount{All: true}), nil)
	s.Require().NoError(err)
	s.Equal(10, filled["hp"].Have)
}

func (s *PoolsSuite) TestANamedNumberIsReadFromNumbers() {
	p := pools.Pool{"temp": {Max: 20, Have: 8}}
	after, err := p.Apply(drain("temp", pools.Amount{From: "damage"}), map[string]int{"damage": 5})
	s.Require().NoError(err)
	s.Equal(3, after["temp"].Have)

	s.Run("more than there is takes what is there", func() {
		after, err := p.Apply(drain("temp", pools.Amount{From: "damage"}), map[string]int{"damage": 50})
		s.Require().NoError(err)
		s.Equal(0, after["temp"].Have)
	})
	s.Run("a missing number is nothing", func() {
		after, err := p.Apply(drain("temp", pools.Amount{From: "damage"}), nil)
		s.Require().NoError(err)
		s.Equal(8, after["temp"].Have)
	})
}

func (s *PoolsSuite) TestShortIsTypedAndLeavesThePoolUnchanged() {
	p := pools.Pool{"slots": {Max: 2, Have: 1}, "ki": {Max: 3, Have: 3}}
	both := pools.Change{Drain: map[string]pools.Amount{"ki": {N: 1}, "slots": {N: 2}}}

	after, err := p.Apply(both, nil)

	var short *pools.Short
	s.Require().ErrorAs(err, &short)
	s.Equal(pools.Short{Name: "slots", Want: 2, Have: 1}, *short)
	s.Equal(`"slots" has 1, and 2 was wanted`, short.Error())
	s.Equal(p, after, "nothing is taken, not even the ki drained first")
	s.Equal(3, p["ki"].Have)
}

func (s *PoolsSuite) TestAnUndeclaredPoolIsRefused() {
	p := pools.Pool{"ki": {Max: 3, Have: 3}}
	s.Require().NoError(p.Declares(drain("ki", pools.Amount{N: 1})))
	s.EqualError(p.Declares(drain("slots", pools.Amount{N: 1})), `drains "slots", which is not a declared resource`)
	s.EqualError(p.Declares(fill("rage", pools.Amount{N: 1})), `fills "rage", which is not a declared resource`)
}

func (s *PoolsSuite) TestCheckRefusesAResourceOutOfRange() {
	s.Require().NoError(pools.Pool{"ki": {Max: 3, Have: 0}}.Check())
	s.EqualError(pools.Pool{"ki": {Max: 3, Have: 4}}.Check(), `resource "ki" starts at 4, outside 0 to 3`)
	s.EqualError(pools.Pool{"ki": {Max: 3, Have: -1}}.Check(), `resource "ki" starts at -1, outside 0 to 3`)
}

func (s *PoolsSuite) TestCheckAcceptsASizeFromTheGiving() {
	s.Require().NoError(pools.Pool{"rounds": {From: "duration"}}.Check())
}

func (s *PoolsSuite) TestCheckRefusesFromWithASize() {
	s.EqualError(pools.Pool{"rounds": {From: "duration", Max: 10}}.Check(),
		`resource "rounds" is sized by "duration" and also sets max 10 and have 0; write one or the other`)
	s.EqualError(pools.Pool{"rounds": {From: "duration", Have: 1}}.Check(),
		`resource "rounds" is sized by "duration" and also sets max 0 and have 1; write one or the other`)
}

func (s *PoolsSuite) TestUnresolvedNamesTheResource() {
	s.Require().NoError(pools.Pool{"rounds": {Max: 10, Have: 10}}.Unresolved())
	s.EqualError(pools.Pool{"ki": {Max: 1}, "rounds": {From: "duration"}}.Unresolved(),
		`resource "rounds" is still sized by "duration": the giver fills its max and have before the status is held`)
}

func (s *PoolsSuite) TestApplyRefusesAnUndeclaredResource() {
	p := pools.Pool{"ki": {Max: 3, Have: 3}}
	for name, c := range map[string]pools.Change{
		"drain all":            drain("slots", pools.Amount{All: true}),
		"drain a named number": drain("slots", pools.Amount{From: "n"}),
		"drain 0":              drain("slots", pools.Amount{}),
		"fill":                 fill("slots", pools.Amount{N: 1}),
	} {
		s.Run(name, func() {
			after, err := p.Apply(c, nil)
			var undeclared *pools.Undeclared
			s.Require().ErrorAs(err, &undeclared)
			s.Equal("slots", undeclared.Name)
			s.Equal(p, after, "nothing is planted")
		})
	}
	s.Run("a nil pool refuses and does not panic", func() {
		var empty pools.Pool
		s.NotPanics(func() {
			after, err := empty.Apply(fill("x", pools.Amount{N: 1}), nil)
			s.EqualError(err, `fills "x", which is not a declared resource`)
			s.Nil(after)
		})
		after, err := empty.Apply(pools.Change{}, nil)
		s.Require().NoError(err)
		s.Nil(after)
	})
}
