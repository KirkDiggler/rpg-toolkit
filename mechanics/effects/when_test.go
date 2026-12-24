// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// WhenSuite covers what a when accepts: counts read as some, empty, an
// exact number and at-least; alternatives; and a missing fact.
type WhenSuite struct{ suite.Suite }

func TestWhenSuite(t *testing.T) { suite.Run(t, new(WhenSuite)) }

// ask is the one answer an effect named "e", on "go" with whens, gives to
// facts, held by a status with charges at have.
func (s *WhenSuite) ask(have int, facts effects.Facts, whens ...effects.When) effects.Answer[string] {
	h := effects.Held[string]{{
		Name: "s", Again: effects.Stack,
		Resources: pools.Pool{"charges": {Max: 5, Have: have}},
		Effects:   []effects.Effect[string]{{Name: "e", On: []effects.Subject{"go"}, When: whens, Do: []string{"done"}}},
	}}
	answers := h.Ask(effects.Event{Subject: "go", Facts: facts})
	s.Require().Len(answers, 1)
	return answers[0]
}

func (s *WhenSuite) TestCounts() {
	cases := []struct {
		name  string
		have  int
		value effects.Value
		state effects.State
		why   string
	}{
		{"some with some", 1, effects.Some, effects.Applies, ""},
		{"some with none", 0, effects.Some, effects.DoesNotApply, "charges is 0, not some"},
		{"empty with none", 0, effects.Empty, effects.Applies, ""},
		{"empty with some", 2, effects.Empty, effects.DoesNotApply, "charges is 2, not empty"},
		{"exactly 3", 3, "3", effects.Applies, ""},
		{"exactly 3 with 2", 2, "3", effects.DoesNotApply, "charges is 2, not 3"},
		{"3+ with 4", 4, "3+", effects.Applies, ""},
		{"3+ with 3", 3, "3+", effects.Applies, ""},
		{"3+ with 2", 2, "3+", effects.DoesNotApply, "charges is 2, not 3+"},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			got := s.ask(c.have, nil, effects.When{"charges": {c.value}})
			s.Equal(c.state, got.State)
			s.Equal(c.why, got.Why)
		})
	}
}

func (s *WhenSuite) TestAlternativesAreOrs() {
	str := effects.When{"ability": {"str"}}
	dex := effects.When{"ability": {"dex"}}

	s.Equal(effects.Applies, s.ask(0, effects.Facts{"ability": "dex"}, str, dex).State)

	refused := s.ask(0, effects.Facts{"ability": "con"}, str, dex)
	s.Equal(effects.DoesNotApply, refused.State)
	s.Equal(`ability is "con", not str`, refused.Why, "the first alternative's reason")

	s.Run("one value list is also an or", func() {
		got := s.ask(0, effects.Facts{"ability": "con"}, effects.When{"ability": {"str", "dex"}})
		s.Equal(`ability is "con", not str or dex`, got.Why)
	})
	s.Run("no when always applies", func() {
		s.Equal(effects.Applies, s.ask(0, nil).State)
	})
}

func (s *WhenSuite) TestAMissingFactDependsAndNamesTheFact() {
	melee := effects.When{"reach": {"melee"}}

	got := s.ask(0, nil, melee)
	s.Equal(effects.Depends, got.State)
	s.Equal("reach is missing", got.Why)

	s.Run("a refused alternative does not hide one that depends", func() {
		got := s.ask(0, effects.Facts{"ability": "con"}, effects.When{"ability": {"str"}}, melee)
		s.Equal(effects.Depends, got.State)
		s.Equal("reach is missing", got.Why)
	})
	s.Run("a refused fact in the same when wins over a missing one", func() {
		got := s.ask(0, effects.Facts{"ability": "con"}, effects.When{"ability": {"str"}, "reach": {"melee"}})
		s.Equal(effects.DoesNotApply, got.State)
		s.Equal(`ability is "con", not str`, got.Why)
	})
	s.Run("hearing never fires it", func() {
		h := effects.Held[string]{{Name: "s", Again: effects.Stack,
			Effects: []effects.Effect[string]{{On: []effects.Subject{"go"}, When: []effects.When{melee}, Do: []string{"done"}}}}}
		do, after, gone := h.Hear(effects.Event{Subject: "go"})
		s.Empty(do)
		s.Equal(h, after)
		s.Empty(gone)
	})
}

// A when sees the pool as the event arrived: an earlier effect emptying it
// does not stop a later one that asks for some.
func (s *WhenSuite) TestCountsAreReadAsTheEventArrived() {
	h := effects.Held[string]{{
		Name: "s", Again: effects.Stack,
		Resources: pools.Pool{"charges": {Max: 1, Have: 1}},
		Effects: []effects.Effect[string]{
			{On: []effects.Subject{"go"}, When: []effects.When{{"charges": {effects.Some}}},
				Change: pools.Change{Drain: map[string]pools.Amount{"charges": {All: true}}}, Do: []string{"spent"}},
			{On: []effects.Subject{"go"}, When: []effects.When{{"charges": {effects.Some}}}, Do: []string{"glows"}},
		},
	}}
	do, after := h.Fire(effects.Event{Subject: "go"})
	s.Equal([]string{"spent", "glows"}, do)
	s.Equal(0, after[0].Resources["charges"].Have)
}

func (s *WhenSuite) TestCoversReadsOnlyFacts() {
	w := effects.When{"ability": {"str", "dex"}, "reach": {"melee"}}
	s.True(w.Covers(effects.Facts{"ability": "dex", "reach": "melee", "extra": "x"}))
	s.False(w.Covers(effects.Facts{"ability": "con", "reach": "melee"}))
	s.False(w.Covers(effects.Facts{"ability": "str"}), "a missing fact is not covered")
	s.True(effects.When{}.Covers(nil))
	s.False(effects.When{"reach": {}}.Covers(effects.Facts{"reach": "melee"}), "a facet with no values accepts none")
}
