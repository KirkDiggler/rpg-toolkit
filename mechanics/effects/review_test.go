// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"go/parser"
	"go/token"
	"strconv"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// SoundSuite covers the leaf failing closed: an ending that waits on a
// missing fact says so, a resource nobody declared is never planted, and a
// cost is never negative.
type SoundSuite struct{ suite.Suite }

func TestSoundSuite(t *testing.T) { suite.Run(t, new(SoundSuite)) }

func (s *SoundSuite) TestAnEndingThatDependsSaysSo() {
	h := effects.Held[string]{sanctuary()}
	attack := effects.Event{Subject: "attack"} // nobody said whether it was hostile

	answers, do, gone := h.Preview(attack)
	s.Equal([]effects.Answer[string]{{Status: "sanctuary", Ending: true, State: effects.Depends,
		Why: "hostile is missing", Facet: "hostile", Link: "cast-9", Alternative: -1}}, answers)
	s.Empty(do)
	s.Empty(gone)
	s.Equal(answers, h.Ask(attack))

	do, after, gone := h.Hear(attack)
	s.Empty(do, "it neither ends")
	s.Empty(gone)
	s.Equal(h, after, "nor changes")
}

func (s *SoundSuite) TestAnEndingThatDependsIsNamed() {
	dodge := effects.Status[string]{Name: "dodge", Again: effects.Replace,
		Ends: []effects.Ending{{Name: "my_turn", On: on("turn_start"), When: []effects.When{{"whose": {"mine"}}}}}}
	got := effects.Held[string]{dodge}.Ask(effects.Event{Subject: "turn_start"})
	s.Equal([]effects.Answer[string]{{Status: "dodge", Effect: "my_turn", Ending: true, State: effects.Depends,
		Why: "whose is missing", Facet: "whose", Alternative: -1}}, got)

	s.Run("a refused ending is not reported", func() {
		s.Empty(effects.Held[string]{dodge}.Ask(effects.Event{Subject: "turn_start", Facts: effects.Facts{"whose": "theirs"}}))
	})
	s.Run("an Unless mark is not used up by a depending ending", func() {
		dodge := dodge
		dodge.Ends = []effects.Ending{{Name: "my_turn", On: on("turn_start"), When: []effects.When{{"whose": {"mine"}}}, Unless: on("attack")}}
		dodge.Marks = map[string]bool{"kept my_turn": true}
		_, after, _ := effects.Held[string]{dodge}.Hear(effects.Event{Subject: "turn_start"})
		s.Equal(map[string]bool{"kept my_turn": true}, after[0].Marks)
	})
}

// focusAndFlurry is two statuses that both pass Check: flurry drains all of
// a resource focus does not declare.
func focusAndFlurry(focusPool pools.Pool) effects.Held[string] {
	return effects.Held[string]{
		{Name: "focus", Again: effects.Replace, Resources: focusPool},
		{Name: "flurry", Again: effects.Replace, Effects: []effects.Effect[string]{{Name: "f",
			On: on("strike"), From: "focus", Change: drainOf("uses", pools.Amount{All: true}), Do: []string{"flurry"}}}},
	}
}

func (s *SoundSuite) TestAFromDrainOfAnUndeclaredResourceIsShortAndPlantsNothing() {
	for name, pool := range map[string]pools.Pool{"no pool": nil, "a pool without it": {"ki": {Max: 1, Have: 1}}} {
		s.Run(name, func() {
			h := focusAndFlurry(pool)
			for _, st := range h {
				s.Require().NoError(st.Check())
			}
			s.NotPanics(func() {
				do, after, gone := h.Hear(effects.Event{Subject: "strike"})
				s.Empty(do)
				s.Empty(gone)
				s.Equal(pool, after[0].Resources, "nothing is planted")
			})
			got := h.Ask(effects.Event{Subject: "strike"})
			s.Equal(effects.CauseShort, got[0].Because)
			s.Equal(`drains "uses", which is not a declared resource`, got[0].Why)
		})
	}
}

func (s *SoundSuite) TestPayRefusesAnUndeclaredResource() {
	monk := effects.Held[string]{{Name: "monk", Again: effects.Replace, Resources: pools.Pool{"ki": {Max: 3, Have: 3}}}}
	for _, n := range []int{0, 1} {
		_, after, _, err := monk.Pay(effects.Cost{"monk": {"uses": n}})
		var undeclared *pools.Undeclared
		s.Require().ErrorAs(err, &undeclared, "cost %d", n)
		s.Equal(pools.Undeclared{Verb: "drains", Name: "uses"}, *undeclared)
		s.Equal(monk, after)
	}
	bare := effects.Held[string]{{Name: "monk", Again: effects.Replace}}
	s.NotPanics(func() {
		_, _, _, err := bare.Pay(effects.Cost{"monk": {"uses": 0}})
		s.EqualError(err, `monk: drains "uses", which is not a declared resource`)
	})
}

func (s *SoundSuite) TestPayRefusesANegativeCost() {
	monk := effects.Held[string]{{Name: "monk", Again: effects.Replace, Resources: pools.Pool{"ki": {Max: 3, Have: 1}}}}
	_, after, _, err := monk.Pay(effects.Cost{"monk": {"ki": -2}})
	s.EqualError(err, `monk: "ki" costs -2, and a cost is never negative`)
	s.Equal(monk, after)
}

func (s *SoundSuite) TestAFleetingEffectWithAWhenIsRefused() {
	m := marched("l")
	m.Effects[0].When = []effects.When{{"forced": {"yes"}}}
	s.EqualError(m.Check(), `effect 0 has a when, which a fleeting status can never meet: "taken" carries no facts and it holds no resources`)
}

// A status that does not hear the event still ends when a From effect of
// the one that does drains it empty.
func (s *SoundSuite) TestHearAtAFromDrainEndsTheOtherStatus() {
	focus := effects.Status[string]{Name: "focus", Link: "f", Again: effects.Replace,
		Resources: pools.Pool{"points": {Max: 1, Have: 1}}, EndsWhenEmpty: []string{"points"}}
	flurry := effects.Status[string]{Name: "flurry", Again: effects.Replace, Effects: []effects.Effect[string]{{Name: "f",
		On: on("strike"), From: "focus", Change: drainOf("points", pools.Amount{N: 1}), Do: []string{"flurry"}}}}

	do, after, gone := effects.Held[string]{focus, flurry}.HearAt(1, effects.Event{Subject: "strike"})
	s.Equal([]string{"flurry"}, do)
	s.Equal([]effects.Gone{{Status: "focus", Link: "f", Why: effects.Emptied}}, gone)
	s.Equal([]string{"flurry"}, []string{after[0].Name})
}

// The leaf's files import no context and nothing from the composer's seam.
func (s *SoundSuite) TestTheLeafStaysALeaf() {
	allowed := map[string]bool{"cmp": true, "fmt": true, "maps": true, "slices": true, "strconv": true, "strings": true,
		"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools": true}
	fset := token.NewFileSet()
	for _, name := range []string{"status.go", "when.go", "held.go", "ending.go"} {
		f, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		s.Require().NoError(err)
		for _, imp := range f.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			s.Require().NoError(err)
			s.True(allowed[path], "%s imports %s", name, path)
		}
	}
}
