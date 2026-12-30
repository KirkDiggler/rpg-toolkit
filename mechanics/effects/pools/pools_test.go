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

// RefillSuite covers refill lines: a resource that listens for an event by
// name, and Pool.Raised filling each resource that listens for it.
type RefillSuite struct{ suite.Suite }

func TestRefillSuite(t *testing.T) { suite.Run(t, new(RefillSuite)) }

func on(event string, a pools.Amount) pools.Refill {
	return pools.Refill{On: event, Fill: a}
}

func (s *RefillSuite) TestAllFillsOnItsEventAndNoOther() {
	p := pools.Pool{"slots": {Max: 3, Have: 1, Refills: []pools.Refill{on("long_rest", pools.Amount{All: true})}}}

	s.Equal(3, p.Raised("long_rest", nil)["slots"].Have)
	s.Equal(1, p.Raised("short_rest", nil)["slots"].Have)
}

func (s *RefillSuite) TestEachLineFillsOnItsOwnEvent() {
	both := pools.Pool{"ki": {Max: 4, Have: 0, Refills: []pools.Refill{
		on("short_rest", pools.Amount{All: true}),
		on("long_rest", pools.Amount{All: true}),
	}}}
	s.Equal(4, both.Raised("short_rest", nil)["ki"].Have)
	s.Equal(4, both.Raised("long_rest", nil)["ki"].Have)

	s.Run("one event never stands for another", func() {
		short := pools.Pool{"ki": {Max: 4, Have: 0, Refills: []pools.Refill{on("short_rest", pools.Amount{All: true})}}}
		s.Equal(short, short.Raised("long_rest", nil))
	})
	s.Run("on a pool Check refuses, the first of two lines on one event fills", func() {
		two := pools.Pool{"r": {Max: 9, Have: 0, Refills: []pools.Refill{
			on("dawn", pools.Amount{N: 2}),
			on("dawn", pools.Amount{N: 7}),
		}}}
		s.Equal(2, two.Raised("dawn", nil)["r"].Have)
	})
}

func (s *RefillSuite) TestANamedNumberFillsUpToMax() {
	line := []pools.Refill{on("dawn", pools.Amount{From: "half"})}
	half := map[string]int{"half": 2}

	s.Equal(2, pools.Pool{"r": {Max: 5, Have: 0, Refills: line}}.Raised("dawn", half)["r"].Have)
	s.Equal(5, pools.Pool{"r": {Max: 5, Have: 4, Refills: line}}.Raised("dawn", half)["r"].Have)
	s.Equal(0, pools.Pool{"r": {Max: 5, Have: 0, Refills: line}}.Raised("dawn", map[string]int{"other": 2})["r"].Have,
		"a name missing from numbers fills nothing")
	s.Equal(0, pools.Pool{"r": {Max: 5, Have: 0, Refills: line}}.Raised("dawn", map[string]int{"half": -3})["r"].Have,
		"a negative number fills nothing")
}

func (s *RefillSuite) TestAResourceStillSizedByFromFillsNothing() {
	p := pools.Pool{"r": {From: "size", Refills: []pools.Refill{on("dawn", pools.Amount{All: true})}}}
	after := p.Raised("dawn", nil)
	s.Equal(p, after)
	s.EqualError(after.Unresolved(),
		`resource "r" is still sized by "size": the giver fills its max and have before the status is held`)
}

func (s *RefillSuite) TestAFullResourceStaysFull() {
	p := pools.Pool{"r": {Max: 3, Have: 3, Refills: []pools.Refill{on("dawn", pools.Amount{N: 1})}}}
	s.Equal(3, p.Raised("dawn", nil)["r"].Have)
}

func (s *RefillSuite) TestOnlyAListeningResourceChanges() {
	p := pools.Pool{
		"listens": {Max: 3, Have: 0, Refills: []pools.Refill{on("dawn", pools.Amount{N: 2})}},
		"deaf":    {Max: 3, Have: 0},
	}
	after := p.Raised("dawn", nil)
	s.Equal(2, after["listens"].Have)
	s.Equal(pools.Resource{Max: 3, Have: 0}, after["deaf"])
}

func (s *RefillSuite) TestRaisedLeavesThePoolHandedInAlone() {
	p := pools.Pool{"r": {Max: 3, Have: 1, Refills: []pools.Refill{on("dawn", pools.Amount{All: true})}}}
	before := pools.Pool{"r": {Max: 3, Have: 1, Refills: []pools.Refill{on("dawn", pools.Amount{All: true})}}}

	for name, after := range map[string]pools.Pool{
		"an event it listens for":      p.Raised("dawn", nil),
		"an event nothing listens for": p.Raised("dusk", nil),
	} {
		s.Run(name, func() {
			s.Equal(before, p, "Raised changed the pool handed in")
			after["r"].Refills[0] = on("dusk", pools.Amount{N: 9})
			s.Equal(before, p, "writing the returned pool's lines wrote through to the pool handed in")
		})
	}
	s.Run("a nil pool raises to nil", func() {
		var empty pools.Pool
		s.Nil(empty.Raised("dawn", nil))
	})
}

func (s *RefillSuite) TestApplySharesNoLinesWithThePoolHandedIn() {
	p := pools.Pool{"r": {Max: 3, Have: 2, Refills: []pools.Refill{on("dawn", pools.Amount{All: true})}}}
	want := pools.Resource{Max: 3, Have: 2, Refills: []pools.Refill{on("dawn", pools.Amount{All: true})}}

	for name, c := range map[string]pools.Change{
		"a change that fills":    fill("r", pools.Amount{N: 1}),
		"a change that takes":    drain("r", pools.Amount{N: 1}),
		"a change that is short": drain("r", pools.Amount{N: 9}),
		"a change undeclared":    fill("x", pools.Amount{N: 1}),
	} {
		s.Run(name, func() {
			after, _ := p.Apply(c, nil)
			after["r"].Refills[0] = on("dusk", pools.Amount{N: 9})
			s.Equal(want, p["r"])
		})
	}
}

func (s *RefillSuite) TestCheckRefusesABadLine() {
	cases := map[string]struct {
		lines []pools.Refill
		err   string
	}{
		"no event": {
			[]pools.Refill{on("", pools.Amount{All: true})},
			`resource "ki" has a refill line that names no event`,
		},
		"n and all": {
			[]pools.Refill{on("dawn", pools.Amount{N: 1, All: true})},
			`resource "ki" refills on "dawn" by an amount that sets more than one of n, all and from`,
		},
		"all and from": {
			[]pools.Refill{on("dawn", pools.Amount{All: true, From: "half"})},
			`resource "ki" refills on "dawn" by an amount that sets more than one of n, all and from`,
		},
		"n and from": {
			[]pools.Refill{on("dawn", pools.Amount{N: 1, From: "half"})},
			`resource "ki" refills on "dawn" by an amount that sets more than one of n, all and from`,
		},
		"negative n": {
			[]pools.Refill{on("dawn", pools.Amount{N: -1})},
			`resource "ki" refills on "dawn" by -1, a negative number`,
		},
		"two lines on one event": {
			[]pools.Refill{on("dawn", pools.Amount{N: 1}), on("dusk", pools.Amount{N: 1}), on("dawn", pools.Amount{All: true})},
			`resource "ki" has two refill lines on "dawn"`,
		},
	}
	for name, c := range cases {
		s.Run(name, func() {
			s.EqualError(pools.Pool{"ki": {Max: 3, Have: 3, Refills: c.lines}}.Check(), c.err)
			s.EqualError(pools.Pool{"ki": {From: "size", Refills: c.lines}}.Check(), c.err, "a resource sized by From")
		})
	}
	s.Run("the size is checked before the lines", func() {
		s.EqualError(pools.Pool{"ki": {Max: 3, Have: 4, Refills: []pools.Refill{on("", pools.Amount{})}}}.Check(),
			`resource "ki" starts at 4, outside 0 to 3`)
	})
	s.Run("sound lines pass", func() {
		s.Require().NoError(pools.Pool{"ki": {Max: 3, Have: 3, Refills: []pools.Refill{
			on("short_rest", pools.Amount{N: 1}),
			on("long_rest", pools.Amount{All: true}),
			on("dawn", pools.Amount{From: "half"}),
		}}}.Check())
	})
}
