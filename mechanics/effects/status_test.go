// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// AgainSuite covers a second giving: replace, stack, overlap and ignore.
type AgainSuite struct{ suite.Suite }

func TestAgainSuite(t *testing.T) { suite.Run(t, new(AgainSuite)) }

func bless(link string, again effects.Again) effects.Status[string] {
	return effects.Status[string]{Name: "bless", Link: link, Again: again,
		Effects: append([]effects.Effect[string]{{On: on("attack"), Do: []string{"+d4 " + link}}}, endsSay()...)}
}

func links(h effects.Held[string]) []string {
	out := make([]string, 0, len(h))
	for _, st := range h {
		out = append(out, st.Link)
	}
	return out
}

func (s *AgainSuite) TestReplace() {
	_, h := give(s.Require(), effects.Held[string]{}, bless("a", effects.Replace))
	last, h, gone := take(s.Require(), h, bless("b", effects.Replace))

	s.Equal([]string{"ends replaced"}, last, "being replaced is an ending")
	s.Equal([]effects.Gone{{Status: "bless", Link: "a", Why: effects.Replaced}}, gone)
	s.Equal([]string{"b"}, links(h))
}

func (s *AgainSuite) TestStack() {
	_, h := give(s.Require(), effects.Held[string]{}, bless("a", effects.Stack))
	last, h, gone := take(s.Require(), h, bless("b", effects.Stack))
	s.Empty(last)
	s.Empty(gone)
	s.Equal([]string{"a", "b"}, links(h))

	do, _ := h.Fire(effects.Event{Subject: "attack"})
	s.Equal([]string{"+d4 a", "+d4 b"}, do, "both answer")
}

func (s *AgainSuite) TestOverlapTheOldestAnswers() {
	_, h := give(s.Require(), effects.Held[string]{}, bless("a", effects.Overlap))
	_, h = give(s.Require(), h, bless("b", effects.Overlap))
	s.Equal([]string{"a", "b"}, links(h), "each giving is held")
	attack := effects.Event{Subject: "attack"}

	do, _ := h.Fire(attack)
	s.Equal([]string{"+d4 a"}, do)
	s.Equal([]effects.Answer[string]{
		{Status: "bless", State: effects.Applies, Link: "a", Alternative: -1, Do: []string{"+d4 a"}},
		{Status: "bless", State: effects.DoesNotApply, Why: "an earlier bless already counts", Because: effects.CauseOverlap, Link: "b", At: 1, Alternative: -1, Do: []string{"+d4 b"}},
	}, h.Ask(attack))

	last, h := h.End(func(st effects.Status[string]) bool { return st.Link == "a" })
	s.Equal([]string{"ends ended"}, last)
	do, _ = h.Fire(attack)
	s.Equal([]string{"+d4 b"}, do, "the next takes over")
}

func (s *AgainSuite) TestIgnore() {
	_, h := give(s.Require(), effects.Held[string]{}, bless("a", effects.Ignore))
	s.Equal([]string{"a"}, links(h), "a first giving is held")

	last, after, gone := take(s.Require(), h, bless("b", effects.Ignore))
	s.Nil(last)
	s.Nil(gone)
	s.Equal(h, after, "nothing changes")
}

// NamesSuite covers effects and endings by name: marks keyed by name
// survive a status's definition moving them, and Check refuses a missing
// or repeated name.
type NamesSuite struct{ suite.Suite }

func TestNamesSuite(t *testing.T) { suite.Run(t, new(NamesSuite)) }

func (s *NamesSuite) TestMarksSurviveAnEffectMoving() {
	h := effects.Held[string]{sneakAttack()}
	_, h = h.Fire(effects.Event{Subject: "hit"})
	s.Equal(map[string]bool{"once sneak_attack": true}, h[0].Marks)

	// The definition changes under the running game: a new effect goes in
	// front, the saved marks stay.
	moved := sneakAttack()
	moved.Effects = append([]effects.Effect[string]{{Name: "cunning", On: on("hit"), OncePer: on("turn_start"), Do: []string{"dash"}}}, moved.Effects...)
	moved.Marks = h[0].Marks
	s.Require().NoError(moved.Check())

	do, _ := effects.Held[string]{moved}.Fire(effects.Event{Subject: "hit"})
	s.Equal([]string{"dash"}, do, "sneak attack is still spent; the new effect is not")
}

func (s *NamesSuite) TestKeptMarksSurviveAnEndingMoving() {
	fury := effects.Status[string]{Name: "fury", Again: effects.Replace,
		Ends: []effects.Ending{{Name: "calm", On: on("turn_end"), Unless: on("attack")}}}
	_, h := effects.Held[string]{fury}.Fire(effects.Event{Subject: "attack"})

	moved := fury
	moved.Ends = []effects.Ending{{Name: "dropped", On: on("unconscious")}, fury.Ends[0]}
	moved.Marks = h[0].Marks
	s.Require().NoError(moved.Check())

	_, after, gone := effects.Held[string]{moved}.Hear(effects.Event{Subject: "turn_end"})
	s.Empty(gone, "calm is still put off")
	s.Require().Len(after, 1)
}

func (s *NamesSuite) TestAnswerNamesTheEffect() {
	h := effects.Held[string]{{Name: "s", Again: effects.Stack, Effects: []effects.Effect[string]{
		{Name: "named", On: on("go"), Do: []string{"a"}},
		{On: on("go"), Do: []string{"b"}},
	}}}
	s.Equal([]effects.Answer[string]{
		{Status: "s", Effect: "named", State: effects.Applies, Alternative: -1, Do: []string{"a"}},
		{Status: "s", Effect: "", State: effects.Applies, Alternative: -1, Do: []string{"b"}},
	}, h.Ask(effects.Event{Subject: "go"}))
}

func (s *NamesSuite) TestCheckRefusesAMissingOrRepeatedName() {
	base := func(effs []effects.Effect[string], ends ...effects.Ending) effects.Status[string] {
		return effects.Status[string]{Name: "s", Again: effects.Replace, Effects: effs, Ends: ends}
	}
	cases := []struct {
		name   string
		status effects.Status[string]
		err    string
	}{
		{"once per with no name", base([]effects.Effect[string]{{On: on("hit"), OncePer: on("turn_start")}}),
			`effect 0 is once per turn_start and has no name to keep its mark under`},
		{"two effects with one name", base([]effects.Effect[string]{{Name: "x", On: on("a")}, {Name: "x", On: on("b")}}),
			`two effects are named "x"`},
		{"unless with no name", base(nil, effects.Ending{On: on("turn_end"), Unless: on("attack")}),
			`ending 0 has unless and no name to keep its mark under`},
		{"two endings with one name", base(nil, effects.Ending{Name: "e", On: on("a")}, effects.Ending{Name: "e", On: on("b")}),
			`two endings are named "e"`},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			s.EqualError(c.status.Check(), c.err)
		})
	}
	s.Run("effects and endings that store no mark may stay unnamed", func() {
		s.Require().NoError(base([]effects.Effect[string]{{On: on("a")}, {On: on("b")}},
			effects.Ending{On: on("a")}, effects.Ending{On: on("b")}).Check())
	})
}

// CheckSuite covers the rest of what Status.Check refuses, as on the bench,
// and the Again that must be written.
type CheckSuite struct{ suite.Suite }

func TestCheckSuite(t *testing.T) { suite.Run(t, new(CheckSuite)) }

func (s *CheckSuite) TestRefusals() {
	ok := func() effects.Status[string] {
		return effects.Status[string]{Name: "s", Again: effects.Replace,
			Resources: pools.Pool{"ki": {Max: 3, Have: 3}}, EndsWhenEmpty: []string{"ki"}}
	}
	s.Require().NoError(ok().Check())

	cases := []struct {
		name   string
		change func(*effects.Status[string])
		err    string
	}{
		{"no name", func(c *effects.Status[string]) { c.Name = "" },
			"a status has no name: Again, From, Pay, Gone and Answer all tell statuses apart by it"},
		{"an effect on no event", func(c *effects.Status[string]) {
			c.Effects = []effects.Effect[string]{{Do: []string{"x"}}}
		}, "effect 0 is on no event, so it never does anything"},
		{"a resource out of range", func(c *effects.Status[string]) { c.Resources = pools.Pool{"ki": {Max: 3, Have: 4}} },
			`resource "ki" starts at 4, outside 0 to 3`},
		{"ends when an undeclared resource is empty", func(c *effects.Status[string]) { c.EndsWhenEmpty = []string{"rage"} },
			`ends when "rage" is empty, which is not a declared resource`},
		{"again not set", func(c *effects.Status[string]) { c.Again = "" },
			`again is not set: write "replace", "stack", "overlap", "ignore", "deepen" or "most_potent"`},
		{"an unknown again", func(c *effects.Status[string]) { c.Again = "merge" }, `unknown again "merge"`},
		{"an effect drains an undeclared resource", func(c *effects.Status[string]) {
			c.Effects = []effects.Effect[string]{{On: on("a"), Change: drainOf("slots", pools.Amount{N: 1})}}
		}, `effect 0 drains "slots", which is not a declared resource`},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			st := ok()
			c.change(&st)
			s.EqualError(st.Check(), c.err)
		})
	}
	for _, again := range []effects.Again{effects.Replace, effects.Stack, effects.Overlap, effects.Ignore} {
		st := ok()
		st.Again = again
		s.Require().NoError(st.Check(), again)
	}
}
