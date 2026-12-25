// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// OncePerSuite covers an effect that is once per any of several events, and
// once_per read and written as data.
type OncePerSuite struct{ suite.Suite }

func TestOncePerSuite(t *testing.T) { suite.Run(t, new(OncePerSuite)) }

// anyonesTurn is sneak attack, once per turn, anyone's turn.
func anyonesTurn() effects.Status[string] {
	return effects.Status[string]{Name: "sneak", Again: effects.Replace, Effects: []effects.Effect[string]{{
		Name: "sneak_attack", On: on("hit"), OncePer: on("turn_start", "other_turn_start"), Do: []string{"extra"},
	}}}
}

func (s *OncePerSuite) TestAnyNamedEventClearsTheMark() {
	h := effects.Held[string]{anyonesTurn()}
	s.Require().NoError(h[0].Check())

	steps := []struct {
		subject effects.Subject
		does    []string
	}{
		{"hit", []string{"extra"}},
		{"hit", nil},
		{"other_turn_start", nil},
		{"hit", []string{"extra"}},
		{"hit", nil},
		{"turn_start", nil},
		{"hit", []string{"extra"}},
	}
	for n, step := range steps {
		var do []string
		do, h = h.Fire(effects.Event{Subject: step.subject})
		s.Equal(step.does, do, "step %d %s", n, step.subject)
	}
	s.Equal("already done since the last turn_start or other_turn_start", h.Ask(effects.Event{Subject: "hit"})[0].Why)
}

func (s *OncePerSuite) TestCheckStillNeedsAName() {
	st := anyonesTurn()
	st.Effects[0].Name = ""
	s.EqualError(st.Check(), "effect 0 is once per turn_start or other_turn_start and has no name to keep its mark under")
}

func (s *OncePerSuite) TestOncePerReadsAStringOrAList() {
	var one effects.Effect[string]
	s.Require().NoError(json.Unmarshal([]byte(`{"name": "sneak_attack", "On": ["hit"], "once_per": "turn_start"}`), &one))
	s.Equal(effects.Subjects{"turn_start"}, one.OncePer)
	s.Equal("sneak_attack", one.Name)

	var two effects.Effect[string]
	s.Require().NoError(json.Unmarshal([]byte(`{"name": "x", "once_per": ["turn_start", "other_turn_start"]}`), &two))
	s.Equal(effects.Subjects{"turn_start", "other_turn_start"}, two.OncePer)

	var bad effects.Effect[string]
	s.EqualError(json.Unmarshal([]byte(`{"once_per": 3}`), &bad), "subjects are a string or a list of strings, not 3")
}

func (s *OncePerSuite) TestOncePerWritesOneAsAString() {
	write := func(e effects.Effect[string]) map[string]json.RawMessage {
		data, err := json.Marshal(e)
		s.Require().NoError(err)
		var fields map[string]json.RawMessage
		s.Require().NoError(json.Unmarshal(data, &fields))
		return fields
	}
	s.JSONEq(`"turn_start"`, string(write(effects.Effect[string]{Name: "a", OncePer: on("turn_start")})["once_per"]))
	s.JSONEq(`["turn_start","other_turn_start"]`,
		string(write(effects.Effect[string]{Name: "a", OncePer: on("turn_start", "other_turn_start")})["once_per"]))
	s.NotContains(write(effects.Effect[string]{Name: "a"}), "once_per", "none is left out")
}

// A status saved before once_per became a list, with its mark, loads and
// is still spent.
func (s *OncePerSuite) TestMarksWrittenBeforeStillLoad() {
	var st effects.Status[string]
	s.Require().NoError(json.Unmarshal([]byte(`{
		"Name": "sneak", "Again": "replace",
		"Effects": [{"name": "sneak_attack", "On": ["hit"], "once_per": "turn_start", "Do": ["extra"]}],
		"Marks": {"once sneak_attack": true}
	}`), &st))
	s.Require().NoError(st.Check())

	do, h := effects.Held[string]{st}.Fire(effects.Event{Subject: "hit"})
	s.Empty(do, "still spent")
	_, h = h.Fire(effects.Event{Subject: "turn_start"})
	do, _ = h.Fire(effects.Event{Subject: "hit"})
	s.Equal([]string{"extra"}, do)
}

// EmptiedSuite covers EndsWhenEmpty as a drain that empties a resource:
// a count may start empty, be filled later, and count down.
type EmptiedSuite struct{ suite.Suite }

func TestEmptiedSuite(t *testing.T) { suite.Run(t, new(EmptiedSuite)) }

// sobering is an author's ends_after_given: {status: coffee, turns: 4}.
func sobering() effects.Status[string] {
	return effects.Status[string]{
		Name: "drunk", Link: "tavern", Again: effects.Replace,
		Resources:     pools.Pool{"sobering": {Max: 4, Have: 0}},
		EndsWhenEmpty: []string{"sobering"},
		Effects: []effects.Effect[string]{
			{On: on("given"), When: []effects.When{{"status": {"coffee"}}},
				Change: pools.Change{Fill: map[string]pools.Amount{"sobering": {N: 4}}}},
			{On: on("turn_start"), When: []effects.When{{"sobering": {effects.Some}}},
				Change: drainOf("sobering", pools.Amount{N: 1})},
			{On: on(effects.Ends), When: []effects.When{{effects.Reason: {effects.Emptied}}}, Do: []string{"sober"}},
		},
	}
}

func (s *EmptiedSuite) TestACountThatStartsLater() {
	h := effects.Held[string]{sobering()}
	s.Require().NoError(h[0].Check(), "a resource it ends without may start empty")
	turn := effects.Event{Subject: "turn_start"}

	do, h, gone := h.Hear(turn)
	s.Empty(do)
	s.Empty(gone, "empty from the start does not end it")
	s.Require().Len(h, 1)

	_, h, gone = h.Hear(effects.Event{Subject: "given", Facts: effects.Facts{"status": "tea"}})
	s.Empty(gone)
	s.Equal(0, h[0].Resources["sobering"].Have)

	_, h, _ = h.Hear(effects.Event{Subject: "given", Facts: effects.Facts{"status": "coffee"}})
	s.Equal(4, h[0].Resources["sobering"].Have)

	for left := 3; left >= 1; left-- {
		do, h, gone = h.Hear(turn)
		s.Empty(do)
		s.Empty(gone)
		s.Require().Len(h, 1)
		s.Equal(left, h[0].Resources["sobering"].Have)
	}
	do, h, gone = h.Hear(turn)
	s.Equal([]string{"sober"}, do)
	s.Empty(h)
	s.Equal([]effects.Gone{{Status: "drunk", Link: "tavern", Why: effects.Emptied}}, gone)
}

func (s *EmptiedSuite) TestACountDownFromTheStart() {
	st := sobering()
	st.Resources = pools.Pool{"sobering": {Max: 3, Have: 3}}
	h := effects.Held[string]{st}
	turn := effects.Event{Subject: "turn_start"}

	_, h, gone := h.Hear(turn)
	s.Empty(gone)
	_, h, gone = h.Hear(turn)
	s.Empty(gone)
	do, h, gone := h.Hear(turn)
	s.Equal([]string{"sober"}, do)
	s.Empty(h)
	s.Equal([]effects.Gone{{Status: "drunk", Link: "tavern", Why: effects.Emptied}}, gone)
}

func (s *EmptiedSuite) TestFullThenDrainAll() {
	st := effects.Status[string]{Name: "ward", Again: effects.Replace,
		Resources: pools.Pool{"hp": {Max: 10, Have: 10}}, EndsWhenEmpty: []string{"hp"},
		Effects: []effects.Effect[string]{{On: on("dispelled"), Change: drainOf("hp", pools.Amount{All: true})}}}

	_, h, gone := effects.Held[string]{st}.Hear(effects.Event{Subject: "dispelled"})
	s.Empty(h)
	s.Equal([]effects.Gone{{Status: "ward", Why: effects.Emptied}}, gone)

	s.Run("draining all of an empty resource does not end it", func() {
		empty := st
		empty.Resources = pools.Pool{"hp": {Max: 10}}
		_, h, gone := effects.Held[string]{empty}.Hear(effects.Event{Subject: "dispelled"})
		s.Empty(gone)
		s.Len(h, 1)
	})
}

func (s *EmptiedSuite) TestPayThatEmptiesEndsItThere() {
	h := effects.Held[string]{sobering(), {Name: "monk", Again: effects.Replace, Resources: pools.Pool{"ki": {Max: 3, Have: 3}}}}
	h[0].Resources = pools.Pool{"sobering": {Max: 4, Have: 2}}

	do, after, gone, err := h.Pay(effects.Cost{"drunk": {"sobering": 2}, "monk": {"ki": 1}})
	s.Require().NoError(err)
	s.Equal([]string{"sober"}, do, "Pay returns what it did on Ends")
	s.Equal([]effects.Gone{{Status: "drunk", Link: "tavern", Why: effects.Emptied}}, gone)
	s.Require().Len(after, 1)
	s.Equal("monk", after[0].Name)
	s.Equal(2, after[0].Resources["ki"].Have)
}

func (s *EmptiedSuite) TestAFromDrainEndsTheOtherStatus() {
	focus := effects.Status[string]{Name: "focus", Again: effects.Replace,
		Resources: pools.Pool{"points": {Max: 1, Have: 1}}, EndsWhenEmpty: []string{"points"}}
	flurry := effects.Status[string]{Name: "flurry", Again: effects.Replace, Effects: []effects.Effect[string]{{
		On: on("strike"), From: "focus", Change: drainOf("points", pools.Amount{N: 1}), Do: []string{"flurry"},
	}}}

	do, h, gone := effects.Held[string]{focus, flurry}.Hear(effects.Event{Subject: "strike"})
	s.Equal([]string{"flurry"}, do)
	s.Equal([]effects.Gone{{Status: "focus", Why: effects.Emptied}}, gone)
	s.Require().Len(h, 1)
	s.Equal("flurry", h[0].Name)
}

// TakenSuite covers what a status does as it is given, and a fleeting
// status that is given, acts, and is not held.
type TakenSuite struct{ suite.Suite }

func TestTakenSuite(t *testing.T) { suite.Run(t, new(TakenSuite)) }

// marched is the castle's "Marched to the cells".
func marched(link string) effects.Status[string] {
	return effects.Status[string]{
		Name: "marched_to_the_cells", Link: link, Fleeting: true,
		Effects: []effects.Effect[string]{{On: on(effects.Taken), Do: []string{"fade", "words", "rounds pass", "relocate"}}},
	}
}

func (s *TakenSuite) TestAFleetingStatusActsAndIsNotHeld() {
	m := marched("guard-1")
	s.Require().NoError(m.Check())
	others := effects.Held[string]{{Name: "prone", Again: effects.Replace}}

	do, h, gone := take(s.Require(), others, m)
	s.Equal([]string{"fade", "words", "rounds pass", "relocate"}, do)
	s.Equal(others, h)
	s.Equal([]effects.Gone{{Status: "marched_to_the_cells", Link: "guard-1", Why: effects.Done}}, gone)

	s.Run("every giving acts, whatever its again", func() {
		for _, again := range []effects.Again{effects.Replace, effects.Stack, effects.Overlap, effects.Ignore} {
			m := marched("guard-2")
			m.Again = again
			do, _, gone := take(s.Require(), h, m)
			s.Equal([]string{"fade", "words", "rounds pass", "relocate"}, do, again)
			s.Equal([]effects.Gone{{Status: "marched_to_the_cells", Link: "guard-2", Why: effects.Done}}, gone, again)
		}
	})
}

func (s *TakenSuite) TestCheckRefusesAFleetingStatusThatCouldHearMore() {
	cases := []struct {
		name   string
		change func(*effects.Status[string])
		err    string
	}{
		{"resources", func(c *effects.Status[string]) { c.Resources = pools.Pool{"x": {Max: 1}} },
			"a fleeting status is never held, so it cannot have resources"},
		{"endings", func(c *effects.Status[string]) { c.Ends = []effects.Ending{{On: on("turn_end")}} },
			"a fleeting status is never held, so it cannot have endings"},
		{"ends when empty", func(c *effects.Status[string]) { c.EndsWhenEmpty = []string{"x"} },
			`ends when "x" is empty, which is not a declared resource`},
		{"an effect on another subject", func(c *effects.Status[string]) {
			c.Effects = append(c.Effects, effects.Effect[string]{On: on(effects.Taken, effects.Ends), Do: []string{"x"}})
		}, `effect 1 is on "ends", which a fleeting status never hears; it hears only "taken"`},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			st := marched("l")
			c.change(&st)
			s.EqualError(st.Check(), c.err)
		})
	}
	s.Run("ends when empty with its resource declared is refused for the resource", func() {
		st := marched("l")
		st.Resources = pools.Pool{"x": {Max: 1, Have: 1}}
		st.EndsWhenEmpty = []string{"x"}
		s.EqualError(st.Check(), "a fleeting status is never held, so it cannot have resources")
	})
}

func (s *TakenSuite) TestAFleetingStatusNeedsNoAgain() {
	st := marched("l")
	s.Require().NoError(st.Check(), "no again is needed")
	st.Again = effects.Stack
	s.EqualError(st.Check(), "a fleeting status is never held, so again says nothing")
}

func (s *TakenSuite) TestTakenComesAfterWhatTheReplacedOneDid() {
	given := func(link string) effects.Status[string] {
		return effects.Status[string]{Name: "hex", Link: link, Again: effects.Replace, Effects: append(endsSay(),
			effects.Effect[string]{On: on(effects.Taken), Do: []string{"arrives " + link}})}
	}
	do, h, gone := take(s.Require(), effects.Held[string]{}, given("a"))
	s.Equal([]string{"arrives a"}, do)
	s.Empty(gone)

	do, h, gone = take(s.Require(), h, given("b"))
	s.Equal([]string{"ends replaced", "arrives b"}, do)
	s.Equal([]effects.Gone{{Status: "hex", Link: "a", Why: effects.Replaced}}, gone)
	s.Equal([]string{"b"}, links(h))
}

func (s *TakenSuite) TestTakenIsHeardByTheNewStatusAlone() {
	listener := effects.Status[string]{Name: "ear", Again: effects.Stack,
		Effects: []effects.Effect[string]{{On: on(effects.Taken), Do: []string{"heard"}}}}
	_, h, _ := take(s.Require(), effects.Held[string]{}, listener)

	do, h, _ := take(s.Require(), h, effects.Status[string]{Name: "quiet", Again: effects.Stack})
	s.Empty(do, "the status already held does not hear Taken")
	s.Equal([]string{"ear", "quiet"}, []string{h[0].Name, h[1].Name})
}

func (s *TakenSuite) TestTakenCanFillItsOwnPool() {
	st := sobering()
	st.Effects = append(st.Effects, effects.Effect[string]{On: on(effects.Taken),
		Change: pools.Change{Fill: map[string]pools.Amount{"sobering": {All: true}}}})

	do, h, gone := take(s.Require(), effects.Held[string]{}, st)
	s.Empty(do)
	s.Empty(gone)
	s.Equal(4, h[0].Resources["sobering"].Have)
}

func (s *TakenSuite) TestIgnoreGivesNoTaken() {
	st := effects.Status[string]{Name: "mark", Again: effects.Ignore,
		Effects: []effects.Effect[string]{{On: on(effects.Taken), Do: []string{"marked"}}}}

	do, h, _ := take(s.Require(), effects.Held[string]{}, st)
	s.Equal([]string{"marked"}, do)

	do, after, gone := take(s.Require(), h, st)
	s.Nil(do)
	s.Nil(gone)
	s.Equal(h, after)
}

func (s *TakenSuite) TestUnderOverlapTheOlderAnswersTaken() {
	st := effects.Status[string]{Name: "bless", Again: effects.Overlap,
		Effects: []effects.Effect[string]{{On: on(effects.Taken), Do: []string{"glow"}}}}

	do, h, _ := take(s.Require(), effects.Held[string]{}, st)
	s.Equal([]string{"glow"}, do)
	do, h, _ = take(s.Require(), h, st)
	s.Empty(do, "an earlier bless already counts")
	s.Len(h, 2)
}

func (s *TakenSuite) TestFleetingLoadsFromData() {
	var st effects.Status[string]
	s.Require().NoError(json.Unmarshal([]byte(`{"Name": "m", "fleeting": true,
		"Effects": [{"On": ["taken"], "Do": ["relocate"]}]}`), &st))
	s.True(st.Fleeting)
	s.Require().NoError(st.Check())
}

// GraceSuite covers an Unless ending that starts put off, and the words a
// status carries for players.
type GraceSuite struct{ suite.Suite }

func TestGraceSuite(t *testing.T) { suite.Run(t, new(GraceSuite)) }

// raging ends at the end of a turn in which the holder neither attacked nor
// was damaged, but not at the end of the turn it was entered on.
func raging() effects.Status[string] {
	return effects.Status[string]{Name: "raging", Title: "Raging", Detail: "You fight with primal ferocity.",
		Again: effects.Replace, Effects: endsSay(),
		Ends: []effects.Ending{{Name: "calm", On: on("turn_end"), Unless: on("attack", "damaged"), Grace: true}}}
}

func (s *GraceSuite) TestTheFirstTurnEndIsPutOff() {
	st := raging()
	s.Require().NoError(st.Check())
	s.Nil(st.Marks, "the definition carries no mark")

	_, h, gone := take(s.Require(), effects.Held[string]{}, st)
	s.Empty(gone)
	s.Equal(map[string]bool{"kept calm": true}, h[0].Marks)
	s.Nil(st.Marks, "the given status is left alone")

	_, h, gone = h.Hear(effects.Event{Subject: "turn_end"})
	s.Empty(gone, "the turn it was entered on")
	s.Require().Len(h, 1)

	_, h, _ = h.Hear(effects.Event{Subject: "attack"})
	_, h, gone = h.Hear(effects.Event{Subject: "turn_end"})
	s.Empty(gone, "it attacked")

	do, h, gone := h.Hear(effects.Event{Subject: "turn_end"})
	s.Equal([]string{"ends rule"}, do)
	s.Empty(h)
	s.Equal([]effects.Gone{{Status: "raging", Why: effects.ByRule}}, gone)
}

// An attack in the first turn does not carry into the second: the grace and
// the attack are one put-off, as the old condition cleared its flags at the
// first turn end.
func (s *GraceSuite) TestAnAttackInTheFirstTurnDoesNotCarryOver() {
	_, h, _ := take(s.Require(), effects.Held[string]{}, raging())
	_, h, _ = h.Hear(effects.Event{Subject: "attack"})
	_, h, gone := h.Hear(effects.Event{Subject: "turn_end"})
	s.Empty(gone)
	_, _, gone = h.Hear(effects.Event{Subject: "turn_end"})
	s.Equal([]effects.Gone{{Status: "raging", Why: effects.ByRule}}, gone)
}

func (s *GraceSuite) TestWithoutGraceTheFirstTurnEndEndsIt() {
	st := raging()
	st.Ends[0].Grace = false
	_, h, _ := take(s.Require(), effects.Held[string]{}, st)
	_, _, gone := h.Hear(effects.Event{Subject: "turn_end"})
	s.Equal([]effects.Gone{{Status: "raging", Why: effects.ByRule}}, gone)
}

func (s *GraceSuite) TestCheckRefusesGraceWithoutUnless() {
	st := raging()
	st.Ends = []effects.Ending{{Name: "calm", On: on("turn_end"), Grace: true}}
	s.EqualError(st.Check(), "ending 0 has grace and no unless; grace puts off an unless ending once")
}

func (s *GraceSuite) TestGraceAndWordsLoadFromData() {
	var st effects.Status[string]
	s.Require().NoError(json.Unmarshal([]byte(`{"Name": "raging", "title": "Raging", "detail": "Primal ferocity.",
		"Again": "replace", "Ends": [{"name": "calm", "On": ["turn_end"], "Unless": ["attack"], "grace": true}]}`), &st))
	s.Require().NoError(st.Check())
	s.True(st.Ends[0].Grace)
	s.Equal("Raging", st.Title)
	s.Equal("Primal ferocity.", st.Detail)
}

func (s *GraceSuite) TestTitleIsCarriedAndNameIsReported() {
	st := raging()
	st.Effects = append(st.Effects, effects.Effect[string]{Name: "roar", On: on("attack"), Do: []string{"roar"}})
	_, h, _ := take(s.Require(), effects.Held[string]{}, st)

	s.Equal("raging", h.Ask(effects.Event{Subject: "attack"})[0].Status)
	s.Equal("Raging", h[0].Title)
	s.Equal("You fight with primal ferocity.", h[0].Detail)
	_, _, gone := h.Leave(func(effects.Status[string]) bool { return true }, effects.Ended)
	s.Equal([]effects.Gone{{Status: "raging", Why: effects.Ended}}, gone)
}

// SizedSuite covers a resource sized by the giving.
type SizedSuite struct{ suite.Suite }

func TestSizedSuite(t *testing.T) { suite.Run(t, new(SizedSuite)) }

func sized() effects.Status[string] {
	return effects.Status[string]{Name: "bless", Again: effects.Ignore,
		Resources: pools.Pool{"rounds": {From: "duration"}}, EndsWhenEmpty: []string{"rounds"},
		Effects: []effects.Effect[string]{{On: on(effects.Taken), Do: []string{"glow"}}}}
}

func (s *SizedSuite) TestCheckAcceptsTheDefinition() {
	s.Require().NoError(sized().Check())
}

func (s *SizedSuite) TestTakeRefusesAnUnresolvedSize() {
	h := effects.Held[string]{sized()}
	h[0].Resources = pools.Pool{"rounds": {Max: 10, Have: 10}}

	do, after, gone, err := h.Take(sized())
	s.EqualError(err, `bless: resource "rounds" is still sized by "duration": the giver fills its max and have before the status is held`)
	s.Nil(do, "nothing fires, not even Taken")
	s.Nil(gone)
	s.Equal(h, after)

	_, _, err = effects.Held[string]{}.Give(sized())
	s.Require().Error(err, "Give refuses it too")
}

func (s *SizedSuite) TestTakeHoldsAResolvedSize() {
	st := sized()
	st.Resources = pools.Pool{"rounds": {Max: 10, Have: 10}}
	do, h, _ := take(s.Require(), effects.Held[string]{}, st)
	s.Equal([]string{"glow"}, do)
	s.Equal(10, h[0].Resources["rounds"].Have)
}
