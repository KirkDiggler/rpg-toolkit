// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// endsSay is one Ends effect per reason, doing "ends <reason>".
func endsSay() []effects.Effect[string] {
	reasons := []effects.Value{effects.Emptied, effects.ByRule, effects.Ended, effects.Replaced}
	out := make([]effects.Effect[string], 0, len(reasons))
	for _, why := range reasons {
		out = append(out, effects.Effect[string]{On: on(effects.Ends),
			When: []effects.When{{effects.Reason: {why}}}, Do: []string{"ends " + string(why)}})
	}
	return out
}

func (s *HeldSuite) TestAnEndingByRuleSaysSo() {
	dodge := effects.Status[string]{Name: "dodge", Link: "l", Again: effects.Replace,
		Ends: []effects.Ending{{On: on("turn_start"), When: []effects.When{{"whose": {"mine"}}}}}, Effects: endsSay()}
	s.Require().NoError(dodge.Check())
	h := effects.Held[string]{dodge}

	do, after, gone := h.Hear(effects.Event{Subject: "turn_start", Facts: effects.Facts{"whose": "theirs"}})
	s.Empty(do)
	s.Equal(h, after)
	s.Empty(gone)

	do, after, gone = h.Hear(effects.Event{Subject: "turn_start", Facts: effects.Facts{"whose": "mine"}})
	s.Equal([]string{"ends rule"}, do)
	s.Empty(after)
	s.Equal([]effects.Gone{{Status: "dodge", Link: "l", Why: effects.ByRule}}, gone)
}

func (s *HeldSuite) TestAnUnlessEndingIsPutOffOnce() {
	fury := effects.Status[string]{Name: "fury", Again: effects.Replace, Effects: endsSay(),
		Ends: []effects.Ending{{Name: "calm", On: on("turn_end"), Unless: on("attack", "damaged")}}}
	s.Require().NoError(fury.Check())
	h := effects.Held[string]{fury}

	_, h = h.Fire(effects.Event{Subject: "attack"})
	s.Equal(map[string]bool{"kept calm": true}, h[0].Marks)

	do, h, gone := h.Hear(effects.Event{Subject: "turn_end"})
	s.Empty(do)
	s.Empty(gone)
	s.Require().Len(h, 1)
	s.Nil(h[0].Marks, "put off this once")

	do, h, gone = h.Hear(effects.Event{Subject: "turn_end"})
	s.Equal([]string{"ends rule"}, do)
	s.Empty(h)
	s.Equal([]effects.Gone{{Status: "fury", Why: effects.ByRule}}, gone)
}

func (s *HeldSuite) TestEndAndLeaveCarryTheirReason() {
	h := effects.Held[string]{
		{Name: "a", Link: "x", Again: effects.Stack, Effects: endsSay()},
		{Name: "b", Link: "y", Again: effects.Stack, Effects: endsSay()},
	}
	byLink := func(link string) func(effects.Status[string]) bool {
		return func(st effects.Status[string]) bool { return st.Link == link }
	}

	do, after := h.End(byLink("x"))
	s.Equal([]string{"ends ended"}, do)
	s.Equal(effects.Held[string]{h[1]}, after)

	do, after, gone := h.Leave(byLink("y"), effects.Emptied)
	s.Equal([]string{"ends emptied"}, do)
	s.Equal(effects.Held[string]{h[0]}, after)
	s.Equal([]effects.Gone{{Status: "b", Link: "y", Why: effects.Emptied}}, gone)
	s.Len(h, 2, "h is left alone")
}
