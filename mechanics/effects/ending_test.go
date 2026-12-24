// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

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

// WhySuite covers an ending that says its own reason.
type WhySuite struct{ suite.Suite }

func TestWhySuite(t *testing.T) { suite.Run(t, new(WhySuite)) }

// hidden ends "rested" on a rest and "fight_ended" when the fight ends,
// and says something only on rested.
func hidden() effects.Status[string] {
	return effects.Status[string]{Name: "hidden", Link: "l", Again: effects.Replace,
		Ends: []effects.Ending{
			{On: on("rest"), Why: "rested"},
			{On: on("combat_end"), Why: "fight_ended"},
			{On: on("turn_end")},
		},
		Effects: []effects.Effect[string]{
			{On: on(effects.Ends), When: []effects.When{{effects.Reason: {"rested"}}}, Do: []string{"you wake"}},
			{On: on(effects.Ends), When: []effects.When{{effects.Reason: {effects.ByRule}}}, Do: []string{"by rule"}},
		}}
}

func (s *WhySuite) TestEachEndingReportsItsOwnReason() {
	s.Require().NoError(hidden().Check())
	cases := []struct {
		subject effects.Subject
		why     effects.Value
		does    []string
	}{
		{"rest", "rested", []string{"you wake"}},
		{"combat_end", "fight_ended", nil},
		{"turn_end", effects.ByRule, []string{"by rule"}},
	}
	for _, c := range cases {
		s.Run(string(c.subject), func() {
			do, after, gone := effects.Held[string]{hidden()}.Hear(effects.Event{Subject: c.subject})
			s.Equal(c.does, do)
			s.Empty(after)
			s.Equal([]effects.Gone{{Status: "hidden", Link: "l", Why: c.why}}, gone)
		})
	}
}

func (s *WhySuite) TestCheckRefusesAReasonTheLeafKeeps() {
	for _, why := range []effects.Value{effects.Emptied, effects.Ended, effects.Replaced, effects.Done} {
		st := hidden()
		st.Ends[1].Why = why
		s.EqualError(st.Check(), fmt.Sprintf("ending 1 gives the reason %q, which the leaf keeps for something else", why))
	}
	st := hidden()
	st.Ends[1].Why = effects.ByRule
	s.Require().NoError(st.Check(), "rule may be written out")
}

func (s *WhySuite) TestWhyRoundTrips() {
	data, err := json.Marshal(effects.Ending{Name: "e", On: on("rest"), Why: "rested"})
	s.Require().NoError(err)
	s.Contains(string(data), `"why":"rested"`)
	var back effects.Ending
	s.Require().NoError(json.Unmarshal(data, &back))
	s.Equal(effects.Ending{Name: "e", On: on("rest"), Why: "rested"}, back)

	data, err = json.Marshal(effects.Ending{On: on("rest")})
	s.Require().NoError(err)
	s.NotContains(string(data), "why", "empty is left out")
}
