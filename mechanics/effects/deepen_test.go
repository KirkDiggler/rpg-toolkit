// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// DeepenSuite covers the fifth Again, Deepen: a second giving fills the held
// copy's named resource up to its Max, adds no copy and fires nothing. Every
// count here is reached through the leaf's own door, Held.Take (or Give),
// and read through Held.Deepens, the report Take acts on.
type DeepenSuite struct{ suite.Suite }

func TestDeepenSuite(t *testing.T) { suite.Run(t, new(DeepenSuite)) }

// weariness is a deepening status with a count from 1 to max, given under
// link: it says "weary" when taken, and "worn" on an attack from a count of 3.
func weariness(link string, max int) effects.Status[string] {
	return effects.Status[string]{
		Name: "weariness", Link: link, Again: effects.Deepen,
		Deepens:   effects.Deepening{Resource: "level", By: pools.Amount{N: 1}},
		Resources: pools.Pool{"level": {Max: max, Have: 1}},
		Effects: []effects.Effect[string]{
			{Name: "taken", On: on(effects.Taken), Do: []string{"weary"}},
			{Name: "worn", On: on("attack"), When: []effects.When{{"level": {"3+"}}}, Do: []string{"worn"}},
		},
	}
}

// givenTimes is a creature given weariness n times through Take, each
// giving under its own link.
func (s *DeepenSuite) givenTimes(n, max int) effects.Held[string] {
	var h effects.Held[string]
	for i := range n {
		_, h, _ = take(s.Require(), h, weariness(string(rune('a'+i)), max))
	}
	return h
}

func level(h effects.Held[string]) int { return h[0].Resources["level"].Have }

func (s *DeepenSuite) TestADeepeningGivingFillsTheHeldCopy() {
	h := s.givenTimes(1, 6)
	report, deepens, err := h.Deepens(weariness("b", 6))
	s.Require().NoError(err)
	s.True(deepens)
	s.Equal(effects.Deepened{Status: "weariness", Link: "a", Resource: "level", Before: 1, After: 2, Max: 6}, report,
		"the report names the held copy, by its link, not the giving's")
	s.False(report.Unchanged())
	s.False(report.Reached())

	_, h, _ = take(s.Require(), h, weariness("b", 6))
	s.Len(h, 1, "one copy is held")
	s.Equal(2, level(h))
}

func (s *DeepenSuite) TestDeepeningStopsAtMax() {
	h := s.givenTimes(3, 3)
	s.Equal(3, level(h))
	report, deepens, err := h.Deepens(weariness("d", 3))
	s.Require().NoError(err)
	s.True(deepens, "a giving at Max still deepens: it is not refused, it changes nothing")
	s.Equal(effects.Deepened{Status: "weariness", Link: "a", Resource: "level", Before: 3, After: 3, Max: 3}, report)
	s.True(report.Unchanged(), "the report says it was already at Max, so nothing changed")
	s.False(report.Reached(), "this giving did not reach Max: it was there before")

	_, h, gone := take(s.Require(), h, weariness("d", 3))
	s.Empty(gone)
	s.Len(h, 1)
	s.Equal(3, level(h))
}

func (s *DeepenSuite) TestAFirstDeepeningGivingAddsTheStatus() {
	var h effects.Held[string]
	_, deepens, err := h.Deepens(weariness("a", 6))
	s.Require().NoError(err)
	s.False(deepens, "with none held there is nothing to deepen")

	do, h, gone := take(s.Require(), h, weariness("a", 6))
	s.Equal([]string{"weary"}, do, "a first giving is added and hears Taken")
	s.Empty(gone)
	s.Equal([]string{"a"}, links(h))
	s.Equal(1, level(h))
}

func (s *DeepenSuite) TestADeepeningGivingFiresNothing() {
	h := s.givenTimes(1, 6)
	do, after, gone := take(s.Require(), h, weariness("b", 6))
	s.Nil(do, "no status was taken, so nothing hears Taken")
	s.Nil(gone)
	s.Equal(2, level(after))
}

func (s *DeepenSuite) TestTheHeldCopyKeepsItsLinkAndWith() {
	first := weariness("a", 6)
	first.Given = map[string]any{"giver": "the road"}
	first.Effects = append(first.Effects, effects.Effect[string]{Name: "once", On: on("attack"), OncePer: on("rest")})
	_, h, _ := take(s.Require(), nil, first)
	_, h = h.Fire(effects.Event{Subject: "attack"})
	s.Require().True(h[0].Marks["once once"], "the held copy has a mark to keep")

	second := weariness("b", 6)
	second.Given = map[string]any{"giver": "the river"}
	second.Resources = pools.Pool{"level": {Max: 10, Have: 5}}
	report, _, err := h.Deepens(second)
	s.Require().NoError(err)
	s.Equal(6, report.Max, "the reported Max is the held copy's, not the giving's")
	_, h, _ = take(s.Require(), h, second)

	s.Len(h, 1)
	s.Equal("a", h[0].Link, "the giving's link is dropped")
	s.Equal(map[string]any{"giver": "the road"}, h[0].Given, "the giving's With is dropped")
	s.True(h[0].Marks["once once"], "the held copy keeps its marks")
	s.Equal(2, level(h), "the held count fills by the amount; the giving's own Have is dropped")
}

func (s *DeepenSuite) TestTheCountGatesAfterDeepening() {
	attack := effects.Event{Subject: "attack"}
	do, _ := s.givenTimes(2, 6).Fire(attack)
	s.Empty(do, "not at two")
	do, _ = s.givenTimes(3, 6).Fire(attack)
	s.Equal([]string{"worn"}, do, "at three")
}

func (s *DeepenSuite) TestGiveDeepensAsTakeDoes() {
	_, h := give(s.Require(), nil, weariness("a", 6))
	last, h := give(s.Require(), h, weariness("b", 6))
	s.Nil(last)
	s.Len(h, 1)
	s.Equal(2, level(h))
}

// A held copy that does not declare the resource cannot be deepened: Take
// fails and leaves what is held alone.
func (s *DeepenSuite) TestDeepeningACopyWithoutTheResourceFails() {
	held := weariness("a", 6)
	held.Resources = pools.Pool{"count": {Max: 6, Have: 1}}
	h := effects.Held[string]{held}

	_, _, err := h.Deepens(weariness("b", 6))
	s.EqualError(err, `weariness deepens "level", which the held copy does not declare`)
	_, after, gone, err := h.Take(weariness("b", 6))
	s.EqualError(err, `weariness deepens "level", which the held copy does not declare`)
	s.Equal(h, after)
	s.Nil(gone)
}

// Two held copies of a deepening status never come from Take; if a caller
// holds two anyway, the first is the one deepened.
func (s *DeepenSuite) TestTheFirstOfTwoHeldCopiesIsDeepened() {
	h := effects.Held[string]{weariness("a", 6), weariness("b", 6)}
	_, h, _ = take(s.Require(), h, weariness("c", 6))
	s.Equal([]string{"a", "b"}, links(h))
	s.Equal(2, h[0].Resources["level"].Have)
	s.Equal(1, h[1].Resources["level"].Have)
}

func (s *DeepenSuite) TestCheckRefusesABadDeepen() {
	s.Require().NoError(weariness("a", 6).Check())

	cases := []struct {
		name   string
		change func(*effects.Status[string])
		err    string
	}{
		{"deepen with nothing to deepen", func(c *effects.Status[string]) { c.Deepens = effects.Deepening{} },
			`again is "deepen" and deepens nothing: name the resource it fills and by how much`},
		{"a deepening without deepen", func(c *effects.Status[string]) { c.Again = effects.Stack },
			`deepens "level", which only again "deepen" does: a "stack" giving never deepens`},
		{"an undeclared resource", func(c *effects.Status[string]) { c.Deepens.Resource = "rage" },
			`deepens "rage", which is not a declared resource`},
		{"all of it", func(c *effects.Status[string]) { c.Deepens.By = pools.Amount{All: true} },
			`deepens "level" by all of it: a deepening fills by a fixed number`},
		{"a number from the giving", func(c *effects.Status[string]) { c.Deepens.By = pools.Amount{From: "d4"} },
			`deepens "level" by the number "d4": a deepening fills by a fixed number`},
		{"nothing", func(c *effects.Status[string]) { c.Deepens.By = pools.Amount{} },
			`deepens "level" by 0: a deepening fills by at least 1`},
		{"less than nothing", func(c *effects.Status[string]) { c.Deepens.By = pools.Amount{N: -1} },
			`deepens "level" by -1: a deepening fills by at least 1`},
		{"a fleeting deepen", func(c *effects.Status[string]) {
			c.Fleeting, c.Resources, c.Effects = true, nil, nil
		}, "a fleeting status is never held, so again says nothing"},
		{"a fleeting deepening", func(c *effects.Status[string]) {
			c.Fleeting, c.Again, c.Resources, c.Effects = true, "", nil, nil
		}, `deepens "level", which only again "deepen" does: a fleeting status is never held`},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			st := weariness("a", 6)
			c.change(&st)
			s.EqualError(st.Check(), c.err)
		})
	}
}

// The cap is the held copy's Max, never the giving's: a held copy at its
// Max of 3, given by one whose Max is 10, stays at 3.
func (s *DeepenSuite) TestTheCapIsTheHeldCopysMax() {
	h := s.givenTimes(3, 3)
	report, deepens, err := h.Deepens(weariness("d", 10))
	s.Require().NoError(err)
	s.True(deepens)
	s.Equal(effects.Deepened{Status: "weariness", Link: "a", Resource: "level", Before: 3, After: 3, Max: 3}, report)
	_, h, _ = take(s.Require(), h, weariness("d", 10))
	s.Equal(3, level(h))
}

// A giving that reaches Max says so; one that was already there does not.
func (s *DeepenSuite) TestTheReportSaysWhenAGivingReachesMax() {
	report, _, err := s.givenTimes(2, 3).Deepens(weariness("c", 3))
	s.Require().NoError(err)
	s.Equal(3, report.After)
	s.True(report.Reached(), "2 to 3 of 3 reaches Max")
	s.False(report.Unchanged())
}

// The zero report claims nothing: it is what Deepens returns with false.
func (s *DeepenSuite) TestTheZeroReportClaimsNothing() {
	var d effects.Deepened
	s.False(d.Unchanged())
	s.False(d.Reached())
}

// A giving whose resource is still sized by From is refused alike by the
// report and by the taking, so the two cannot disagree.
func (s *DeepenSuite) TestDeepensAndTakeRefuseAnUnresolvedGivingAlike() {
	h := s.givenTimes(1, 6)
	unresolved := weariness("b", 6)
	unresolved.Resources = pools.Pool{"level": {From: "n"}}
	_, deepens, deepensErr := h.Deepens(unresolved)
	_, after, _, takeErr := h.Take(unresolved)
	s.Require().Error(takeErr)
	s.Require().Error(deepensErr, "the report refuses what the taking refuses")
	s.False(deepens)
	s.Equal(takeErr.Error(), deepensErr.Error())
	s.Equal(h, after)
}

// What ending by link does to a deepened copy today: the copy keeps the
// first giving's link, so ending that link ends the whole status, whoever
// deepened it, and a later giving's link takes nothing back. Each link's
// share of a deepened count is not recorded; that is a later opt-in
// (rpg-project#1997), not this word.
func (s *DeepenSuite) TestEndingByLinkTakesBackNoShareOfADeepenedCount() {
	byLink := func(link string) func(effects.Status[string]) bool {
		return func(st effects.Status[string]) bool { return st.Link == link }
	}

	_, roadFirst, _ := take(s.Require(), nil, weariness("road", 6))
	_, roadFirst, _ = take(s.Require(), roadFirst, weariness("spell", 6))
	_, roadFirst, _ = take(s.Require(), roadFirst, weariness("spell", 6))
	_, after, gone := roadFirst.Leave(byLink("spell"), effects.Ended)
	s.Empty(gone, "nothing is held under the later giving's link")
	s.Equal(3, level(after), "the spell's two levels stay")

	_, spellFirst, _ := take(s.Require(), nil, weariness("spell", 6))
	_, spellFirst, _ = take(s.Require(), spellFirst, weariness("road", 6))
	_, after, gone = spellFirst.Leave(byLink("spell"), effects.Ended)
	s.Equal([]effects.Gone{{Status: "weariness", Link: "spell", Why: effects.Ended}}, gone)
	s.Empty(after, "the whole count ends, the road's level with it")
}
