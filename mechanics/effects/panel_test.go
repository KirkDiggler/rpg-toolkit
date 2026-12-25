// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// PanelSuite covers what a row needs from an Answer: which copy answered,
// why an applying answer applies, and a preview of what an event would do.
type PanelSuite struct{ suite.Suite }

func TestPanelSuite(t *testing.T) { suite.Run(t, new(PanelSuite)) }

func trueStrike(link string) effects.Status[string] {
	return effects.Status[string]{Name: "true_strike", Link: link, Again: effects.Stack,
		Effects: []effects.Effect[string]{{Name: "advantage", On: on("attack"), Do: []string{"advantage"}}}}
}

func (s *PanelSuite) TestCopiesAreToldApartByLinkAndAt() {
	h := effects.Held[string]{trueStrike("cast-1"), trueStrike("cast-2")}
	got := h.Ask(effects.Event{Subject: "attack"})
	s.Equal([]string{"cast-1", "cast-2"}, []string{got[0].Link, got[1].Link})
	s.Equal([]int{0, 1}, []int{got[0].At, got[1].At})
}

func (s *PanelSuite) TestTwoCopiesWithAnEmptyLinkAreToldApartByAt() {
	h := effects.Held[string]{{Name: "s", Again: effects.Replace}, trueStrike(""), trueStrike("")}
	got := h.Ask(effects.Event{Subject: "attack"})
	s.Equal([]string{"", ""}, []string{got[0].Link, got[1].Link})
	s.Equal([]int{1, 2}, []int{got[0].At, got[1].At})

	s.Run("AskAt reports the index in the whole held", func() {
		s.Equal(2, h.AskAt(2, effects.Event{Subject: "attack"})[0].At)
	})
}

// sneak applies with advantage or when an ally is adjacent, and only with a
// finesse weapon.
func sneakWhens() []effects.When {
	return []effects.When{
		{"advantage": {"yes"}, "weapon": {"finesse", "ranged"}},
		{"ally_adjacent": {"yes"}, "weapon": {"finesse", "ranged"}},
	}
}

func (s *PanelSuite) TestMetSaysWhichAlternativeApplied() {
	h := effects.Held[string]{{Name: "rogue", Again: effects.Replace, Effects: []effects.Effect[string]{
		{Name: "sneak", On: on("hit"), When: sneakWhens(), Do: []string{"2d6"}}}}}

	got := h.Ask(effects.Event{Subject: "hit", Facts: effects.Facts{"ally_adjacent": "yes", "weapon": "finesse"}})[0]
	s.Equal(effects.Applies, got.State)
	s.Equal(1, got.Alternative)
	s.Equal(effects.Facts{"ally_adjacent": "yes", "weapon": "finesse"}, got.Met)

	s.Run("the first alternative that applies is reported", func() {
		both := h.Ask(effects.Event{Subject: "hit", Facts: effects.Facts{"advantage": "yes", "ally_adjacent": "yes", "weapon": "ranged"}})[0]
		s.Equal(0, both.Alternative)
		s.Equal(effects.Facts{"advantage": "yes", "weapon": "ranged"}, both.Met)
	})
	s.Run("a refusal has neither", func() {
		refused := h.Ask(effects.Event{Subject: "hit", Facts: effects.Facts{"advantage": "no", "ally_adjacent": "no", "weapon": "heavy"}})[0]
		s.Equal(-1, refused.Alternative)
		s.Nil(refused.Met)
	})
}

func (s *PanelSuite) TestMetReadsACountAsANumber() {
	got := askOne(s.Require(), 3, effects.Facts{"reach": "melee"}, effects.When{"charges": {"2+"}, "reach": {"melee"}})
	s.Equal(effects.Facts{"charges": "3", "reach": "melee"}, got.Met)
	s.Equal(0, got.Alternative)
}

func (s *PanelSuite) TestNoWhenHasNoMet() {
	got := askOne(s.Require(), 0, nil)
	s.Equal(effects.Applies, got.State)
	s.Equal(-1, got.Alternative)
	s.Nil(got.Met)
}

// sanctuary ends if its holder attacks, and says so on its way out.
func sanctuary() effects.Status[string] {
	return effects.Status[string]{Name: "sanctuary", Link: "cast-9", Again: effects.Replace,
		Resources:     pools.Pool{"rounds": {Max: 10, Have: 10}},
		EndsWhenEmpty: []string{"rounds"},
		Ends:          []effects.Ending{{On: on("attack"), When: []effects.When{{"hostile": {"yes"}}}, Why: "attacked"}},
		Effects: []effects.Effect[string]{
			{Name: "tick", On: on("turn_end"), Change: drainOf("rounds", pools.Amount{N: 1})},
			{On: on(effects.Ends), Do: []string{"the ward fades"}},
		}}
}

func (s *PanelSuite) TestPreviewSaysWhatWouldEnd() {
	h := effects.Held[string]{sanctuary()}

	answers, do, gone := h.Preview(effects.Event{Subject: "attack", Facts: effects.Facts{"hostile": "yes"}})
	s.Empty(answers, "no effect listens for attack")
	s.Equal([]string{"the ward fades"}, do)
	s.Equal([]effects.Gone{{Status: "sanctuary", Link: "cast-9", Why: "attacked"}}, gone)

	_, _, gone = h.Preview(effects.Event{Subject: "attack", Facts: effects.Facts{"hostile": "no"}})
	s.Empty(gone)
	s.Equal(effects.Held[string]{sanctuary()}, h, "Preview changes nothing")
}

func (s *PanelSuite) TestPreviewAgreesWithHear() {
	h := effects.Held[string]{sanctuary()}
	h[0].Resources = pools.Pool{"rounds": {Max: 10, Have: 1}}
	e := effects.Event{Subject: "turn_end"}

	answers, pdo, pgone := h.Preview(e)
	do, _, gone := h.Hear(e)
	s.Equal(do, pdo)
	s.Equal(gone, pgone)
	s.Equal([]effects.Gone{{Status: "sanctuary", Link: "cast-9", Why: effects.Emptied}}, pgone)
	s.Equal(h.Ask(e), answers, "Ask is Preview's answers")
	s.Equal(10, h[0].Resources["rounds"].Max)
	s.Equal(1, h[0].Resources["rounds"].Have, "the pool is unchanged")
}

func (s *PanelSuite) TestAPutOffUnlessEndingPreviewsAsNotEnding() {
	fury := effects.Status[string]{Name: "fury", Again: effects.Replace, Effects: endsSay(),
		Ends: []effects.Ending{{Name: "calm", On: on("turn_end"), Unless: on("attack")}}}
	_, h := effects.Held[string]{fury}.Fire(effects.Event{Subject: "attack"})
	s.Require().Equal(map[string]bool{"kept calm": true}, h[0].Marks)

	_, do, gone := h.Preview(effects.Event{Subject: "turn_end"})
	s.Empty(do)
	s.Empty(gone, "put off: it would not end")
	s.Equal(map[string]bool{"kept calm": true}, h[0].Marks, "the kept mark is not used up")

	s.Run("previewing twice says the same", func() {
		_, _, again := h.Preview(effects.Event{Subject: "turn_end"})
		s.Empty(again)
	})
	s.Run("hearing it uses the mark; then it would end", func() {
		_, after, _ := h.Hear(effects.Event{Subject: "turn_end"})
		_, _, gone := after.Preview(effects.Event{Subject: "turn_end"})
		s.Equal([]effects.Gone{{Status: "fury", Why: effects.ByRule}}, gone)
	})
}

func (s *PanelSuite) TestPreviewChangesNothing() {
	h := rage()
	for _, e := range []effects.Event{
		{Subject: "attack", Facts: effects.Facts{"ability": "str", "reach": "melee"}},
		{Subject: "turn_start"},
		{Subject: "turn_end"},
	} {
		h.Preview(e)
		h.PreviewAt(0, e)
	}
	s.Equal(rage(), h, "pools and marks as they were")
}

func (s *PanelSuite) TestPreviewAtOneStatusAndOutOfRange() {
	h := effects.Held[string]{sanctuary(), sanctuary()}
	h[1].Link = "cast-10"

	_, _, gone := h.PreviewAt(1, effects.Event{Subject: "attack", Facts: effects.Facts{"hostile": "yes"}})
	s.Equal([]effects.Gone{{Status: "sanctuary", Link: "cast-10", Why: "attacked"}}, gone, "only index 1 hears it")

	for _, i := range []int{-1, 2} {
		answers, do, gone := h.PreviewAt(i, effects.Event{Subject: "attack"})
		s.Nil(answers)
		s.Nil(do)
		s.Nil(gone)
	}
}
