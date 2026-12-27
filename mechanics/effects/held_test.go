// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// HeldSuite covers hearing events: the bench's plant, once per an event,
// all-or-nothing pay, ends_when_empty, From, and endings and their reasons.
type HeldSuite struct{ suite.Suite }

func TestHeldSuite(t *testing.T) { suite.Run(t, new(HeldSuite)) }

// take is Held.Take with its error required to be nil.
func take(r *require.Assertions, h effects.Held[string], given effects.Status[string]) ([]string, effects.Held[string], []effects.Gone) {
	do, after, gone, err := h.Take(given)
	r.NoError(err)
	return do, after, gone
}

// give is Held.Give with its error required to be nil.
func give(r *require.Assertions, h effects.Held[string], given effects.Status[string]) ([]string, effects.Held[string]) {
	do, after, err := h.Give(given)
	r.NoError(err)
	return do, after
}

func on(subjects ...effects.Subject) []effects.Subject { return subjects }

func drainOf(name string, a pools.Amount) pools.Change {
	return pools.Change{Drain: map[string]pools.Amount{name: a}}
}

// The bench's leaf with made-up words: a plant that wilts on a day it has
// no water.
func (s *HeldSuite) TestPlant() {
	plant := effects.Held[string]{{
		Resources:     pools.Pool{"water": {Max: 1}, "life": {Max: 1, Have: 1}},
		EndsWhenEmpty: []string{"life"},
		Effects: []effects.Effect[string]{
			{On: on("picked"), When: []effects.When{{"color": {"red"}}}, Do: []string{"sweet"}},
			{On: on("rain", "hose"), Change: pools.Change{Fill: map[string]pools.Amount{"water": {N: 1}}}},
			{On: on("day_ends"), When: []effects.When{{"water": {effects.Some}}},
				Change: drainOf("water", pools.Amount{N: 1}), Do: []string{"grows"}},
			{On: on("day_ends"), When: []effects.When{{"water": {effects.Empty}}},
				Change: drainOf("life", pools.Amount{All: true})},
		},
	}}

	steps := []struct {
		subject effects.Subject
		facts   effects.Facts
		does    []string
		alive   bool
	}{
		{"picked", effects.Facts{"color": "red"}, []string{"sweet"}, true},
		{"picked", effects.Facts{"color": "green"}, nil, true},
		{"hose", nil, nil, true},
		{"day_ends", nil, []string{"grows"}, true},
		{"day_ends", nil, nil, false},
	}
	for _, step := range steps {
		var do []string
		do, plant = plant.Fire(effects.Event{Subject: step.subject, Facts: step.facts})
		s.Equal(step.does, do, step.subject)
		s.Equal(step.alive, len(plant) == 1, step.subject)
	}
}

func sneakAttack() effects.Status[string] {
	return effects.Status[string]{
		Name: "sneak", Again: effects.Replace,
		Effects: []effects.Effect[string]{{Name: "sneak_attack", On: on("hit"), OncePer: on("turn_start"), Do: []string{"extra"}}},
	}
}

func (s *HeldSuite) TestOncePerResetsOnItsNamedEvent() {
	h := effects.Held[string]{sneakAttack()}
	s.Require().NoError(h[0].Check())
	hit := effects.Event{Subject: "hit"}

	do, h := h.Fire(hit)
	s.Equal([]string{"extra"}, do)
	s.Equal(map[string]bool{"once sneak_attack": true}, h[0].Marks)

	do, h = h.Fire(hit)
	s.Empty(do)
	s.Equal([]effects.Answer[string]{{Status: "sneak", Effect: "sneak_attack", State: effects.DoesNotApply,
		Why: "already done since the last turn_start", Because: effects.CauseOncePer, Alternative: -1, Do: []string{"extra"}}}, h.Ask(hit))

	do, h = h.Fire(effects.Event{Subject: "turn_start"})
	s.Empty(do)
	s.Nil(h[0].Marks, "the mark is cleared")

	do, _ = h.Fire(hit)
	s.Equal([]string{"extra"}, do)
}

func (s *HeldSuite) TestPayIsAllOrNothing() {
	// Pay walks the cost in name order: aaa_monk pays first, then zzz_caster
	// is short, so the ki already taken must be handed back.
	h := effects.Held[string]{
		{Name: "aaa_monk", Again: effects.Replace, Resources: pools.Pool{"ki": {Max: 3, Have: 3}}},
		{Name: "zzz_caster", Again: effects.Replace, Resources: pools.Pool{"slots": {Max: 2, Have: 1}}},
	}

	do, after, gone, err := h.Pay(effects.Cost{"aaa_monk": {"ki": 1}, "zzz_caster": {"slots": 2}})
	s.Empty(do)
	s.Empty(gone)
	var short *pools.Short
	s.Require().ErrorAs(err, &short)
	s.Equal(pools.Short{Name: "slots", Want: 2, Have: 1}, *short)
	s.EqualError(err, `zzz_caster: "slots" has 1, and 2 was wanted`)
	s.Equal(3, after[0].Resources["ki"].Have, "the ki paid first is not taken")
	s.Equal(h, after)

	_, _, _, err = h.Pay(effects.Cost{"rage": {"uses": 1}})
	s.EqualError(err, `"rage" is not held`)

	do, after, gone, err = h.Pay(effects.Cost{"aaa_monk": {"ki": 2}, "zzz_caster": {"slots": 1}})
	s.Require().NoError(err)
	s.Empty(do)
	s.Empty(gone, "neither ends without its resource")
	s.Equal(1, after[0].Resources["ki"].Have)
	s.Equal(0, after[1].Resources["slots"].Have)
	s.Equal(3, h[0].Resources["ki"].Have, "h is left alone")
}

func (s *HeldSuite) TestEndsWhenEmpty() {
	shield := effects.Status[string]{
		Name: "shield", Link: "cast-1", Again: effects.Replace,
		Resources:     pools.Pool{"temp": {Max: 5, Have: 5}},
		EndsWhenEmpty: []string{"temp"},
		Effects: []effects.Effect[string]{
			{On: on("damaged"), Change: drainOf("temp", pools.Amount{From: "damage"}), Do: []string{"absorbs"}},
			{On: on(effects.Ends), When: []effects.When{{effects.Reason: {effects.Emptied}}}, Do: []string{"shatters"}},
			{On: on(effects.Ends), When: []effects.When{{effects.Reason: {effects.ByRule}}}, Do: []string{"fades"}},
		},
	}
	s.Require().NoError(shield.Check())
	h := effects.Held[string]{shield}

	do, h, gone := h.Hear(effects.Event{Subject: "damaged", Numbers: map[string]int{"damage": 3}})
	s.Equal([]string{"absorbs"}, do)
	s.Empty(gone)
	s.Equal(2, h[0].Resources["temp"].Have)

	do, h, gone = h.Hear(effects.Event{Subject: "damaged", Numbers: map[string]int{"damage": 4}})
	s.Equal([]string{"absorbs", "shatters"}, do, "the reason reaches the status's own ends effect")
	s.Empty(h)
	s.Equal([]effects.Gone{{Status: "shield", Link: "cast-1", Why: effects.Emptied}}, gone)
}

func (s *HeldSuite) TestFromWorksOnAnotherStatusPool() {
	focus := effects.Status[string]{Name: "focus", Again: effects.Replace, Resources: pools.Pool{"points": {Max: 2, Have: 1}}}
	flurry := effects.Status[string]{Name: "flurry", Again: effects.Replace, Effects: []effects.Effect[string]{{
		On: on("strike"), From: "focus", When: []effects.When{{"points": {effects.Some}}},
		Change: drainOf("points", pools.Amount{N: 1}), Do: []string{"flurry"},
	}}}
	s.Require().NoError(flurry.Check(), "a From effect's resources are not checked against its own pool")
	strike := effects.Event{Subject: "strike"}

	s.Equal([]effects.Answer[string]{{Status: "flurry", State: effects.DoesNotApply, Why: `"focus" is not held`, Because: effects.CauseFromNotHeld, Alternative: -1, Do: []string{"flurry"}}},
		effects.Held[string]{flurry}.Ask(strike))

	do, h := effects.Held[string]{focus, flurry}.Fire(strike)
	s.Equal([]string{"flurry"}, do)
	s.Equal(0, h[0].Resources["points"].Have, "focus paid")

	do, _ = h.Fire(strike)
	s.Empty(do, "the other pool's count is read too")
}

func (s *HeldSuite) TestAShortPoolDoesNothing() {
	h := effects.Held[string]{{Name: "s", Again: effects.Replace, Resources: pools.Pool{"ki": {Max: 3, Have: 0}},
		Effects: []effects.Effect[string]{{Name: "step", On: on("move"), Change: drainOf("ki", pools.Amount{N: 1}), Do: []string{"dash"}}}}}

	s.Equal([]effects.Answer[string]{{Status: "s", Effect: "step", State: effects.DoesNotApply,
		Why: `"ki" has 0, and 1 was wanted`, Because: effects.CauseShort, Alternative: -1, Do: []string{"dash"}}}, h.Ask(effects.Event{Subject: "move"}))
	do, after := h.Fire(effects.Event{Subject: "move"})
	s.Empty(do)
	s.Equal(h, after)
}

func (s *HeldSuite) TestStatusFireIsOneStatusAlone() {
	do, after, ended := sneakAttack().Fire(effects.Event{Subject: "hit"})
	s.Equal([]string{"extra"}, do)
	s.Equal(map[string]bool{"once sneak_attack": true}, after.Marks)
	s.False(ended)
}

// AskSuite covers asking: it changes nothing, and it agrees with hearing.
type AskSuite struct{ suite.Suite }

func TestAskSuite(t *testing.T) { suite.Run(t, new(AskSuite)) }

// rage is built fresh each time so a test can compare against an untouched
// copy.
func rage() effects.Held[string] {
	return effects.Held[string]{{
		Name: "rage", Again: effects.Replace,
		Resources:     pools.Pool{"rounds": {Max: 10, Have: 2}},
		EndsWhenEmpty: []string{"rounds"},
		Marks:         map[string]bool{"once reckless": true},
		Effects: []effects.Effect[string]{
			{Name: "damage", On: on("attack"), When: []effects.When{{"ability": {"str"}, "reach": {"melee"}}}, Do: []string{"+2"}},
			{Name: "reckless", On: on("attack"), OncePer: on("turn_start"), Do: []string{"advantage"}},
			{Name: "tick", On: on("turn_end"), Change: drainOf("rounds", pools.Amount{N: 1})},
			{Name: "gone", On: on(effects.Ends), Do: []string{"tired"}},
		},
	}}
}

func (s *AskSuite) TestAskChangesNothing() {
	h := rage()
	for _, e := range []effects.Event{
		{Subject: "attack", Facts: effects.Facts{"ability": "str", "reach": "melee"}},
		{Subject: "turn_end"},
		{Subject: "turn_start"},
	} {
		h.Ask(e)
		h.Ask(e)
	}
	s.Equal(rage(), h, "pools and marks are as they were")
}

func (s *AskSuite) TestAskAndHearAgree() {
	events := []effects.Event{
		{Subject: "attack", Facts: effects.Facts{"ability": "str", "reach": "melee"}},
		{Subject: "attack", Facts: effects.Facts{"ability": "dex", "reach": "melee"}},
		{Subject: "attack", Facts: effects.Facts{"ability": "str"}},
		{Subject: "turn_start"},
		{Subject: "attack", Facts: effects.Facts{"ability": "str", "reach": "melee"}},
		{Subject: "turn_end"},
	}
	h := rage()
	for _, e := range events {
		var applies []string
		for _, a := range h.Ask(e) {
			if a.State == effects.Applies {
				applies = append(applies, a.Do...)
			}
		}
		do, after := h.Fire(e)
		s.Equal(applies, do, "%s %v", e.Subject, e.Facts)
		h = after
	}
}

func (s *AskSuite) TestAskSaysWhatEachEffectWould() {
	got := rage().Ask(effects.Event{Subject: "attack", Facts: effects.Facts{"ability": "str"}})
	s.Equal([]effects.Answer[string]{
		{Status: "rage", Effect: "damage", State: effects.Depends, Why: "reach is missing", Facet: "reach", Alternative: -1, Do: []string{"+2"}},
		{Status: "rage", Effect: "reckless", State: effects.DoesNotApply, Why: "already done since the last turn_start", Because: effects.CauseOncePer, Alternative: -1, Do: []string{"advantage"}},
	}, got)
}

// AtSuite covers firing at one held status by its index.
type AtSuite struct{ suite.Suite }

func TestAtSuite(t *testing.T) { suite.Run(t, new(AtSuite)) }

// warded is two statuses that both listen for save_result: index 0 counts
// its own, index 1 ends on a success.
func warded() effects.Held[string] {
	return effects.Held[string]{
		{Name: "ward", Link: "w", Again: effects.Stack, Resources: pools.Pool{"charges": {Max: 3, Have: 3}},
			Effects: []effects.Effect[string]{{Name: "count", On: on("save_result"), OncePer: on("turn_start"),
				Change: drainOf("charges", pools.Amount{N: 1}), Do: []string{"ward counts"}}}},
		{Name: "hold_person", Link: "spell-1", Again: effects.Stack,
			Ends:    []effects.Ending{{On: on("save_result"), When: []effects.When{{"outcome": {"success"}}}}},
			Effects: append(endsSay(), effects.Effect[string]{On: on("save_result"), Do: []string{"held"}})},
	}
}

func (s *AtSuite) TestHearAtLeavesTheOthersAlone() {
	h := warded()
	do, after, gone := h.HearAt(1, effects.Event{Subject: "save_result", Facts: effects.Facts{"outcome": "failure"}})
	s.Equal([]string{"held"}, do)
	s.Empty(gone)
	s.Equal(h[0], after[0], "index 0's pools and marks are untouched")
	s.Equal(warded(), h, "h is left alone")

	_, everyone := h.Fire(effects.Event{Subject: "save_result", Facts: effects.Facts{"outcome": "failure"}})
	s.NotEqual(h[0], everyone[0], "heard by everyone, index 0 would have counted")
}

func (s *AtSuite) TestAnEndingAtTheIndexReportsItsReason() {
	do, after, gone := warded().HearAt(1, effects.Event{Subject: "save_result", Facts: effects.Facts{"outcome": "success"}})
	s.Equal([]string{"held", "ends rule"}, do)
	s.Equal([]effects.Gone{{Status: "hold_person", Link: "spell-1", Why: effects.ByRule}}, gone)
	s.Equal([]string{"w"}, links(after))
}

func (s *AtSuite) TestAskAtAnswersForOneAndChangesNothing() {
	h := warded()
	got := h.AskAt(0, effects.Event{Subject: "save_result"})
	s.Equal([]effects.Answer[string]{{Status: "ward", Effect: "count", State: effects.Applies, Link: "w", Alternative: -1, Do: []string{"ward counts"}}}, got)
	s.Equal(warded(), h)
}

func (s *AtSuite) TestOutOfRange() {
	h := warded()
	for _, i := range []int{-1, 2} {
		do, after, gone := h.HearAt(i, effects.Event{Subject: "save_result"})
		s.Nil(do)
		s.Nil(gone)
		s.Equal(h, after)
		s.Nil(h.AskAt(i, effects.Event{Subject: "save_result"}))
	}
}
