// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// PotencySuite covers Overlap ranked by PotentBy: every copy is held, the
// most potent held copy answers (the later on a tie), and when it ends the
// next most potent takes over, as Overlap's next copy does.
type PotencySuite struct{ suite.Suite }

func TestPotencySuite(t *testing.T) { suite.Run(t, new(PotencySuite)) }

// song is a ranked Overlap status given under link with die: it says
// "sung <link>" as it is taken, "heal <link>" on rest, and ends on "dawn".
func song(link string, die any) effects.Status[string] {
	return effects.Status[string]{
		Name: "song", Link: link, Again: effects.Overlap, PotentBy: "die",
		Given: map[string]any{"die": die, "giver": "giver " + link},
		Ends:  []effects.Ending{{Name: "dawn", On: on("dawn")}},
		Effects: []effects.Effect[string]{
			{Name: "taken", On: on(effects.Taken), Do: []string{"sung " + link}},
			{Name: "heal", On: on("rest"), Do: []string{"heal " + link}},
		},
	}
}

var songRest = effects.Event{Subject: "rest"}

// holding is what one creature holds after taking each song in order,
// with what each taking did.
func (s *PotencySuite) holding(songs ...effects.Status[string]) (effects.Held[string], [][]string) {
	var h effects.Held[string]
	dos := make([][]string, 0, len(songs))
	for _, st := range songs {
		var do []string
		do, h, _ = take(s.Require(), h, st)
		dos = append(dos, do)
	}
	return h, dos
}

// endLink is h with the copy under link ended.
func endLink(h effects.Held[string], link string) effects.Held[string] {
	_, after := h.End(func(st effects.Status[string]) bool { return st.Link == link })
	return after
}

// 1d8 then 1d6: both are held, the 1d8 answers; the 1d6 waits and hears
// nothing of its Taken. End the 1d8 and the 1d6 answers, firing nothing
// as it takes over.
func (s *PotencySuite) TestAWeakerCopyWaitsAndTakesOver() {
	h, dos := s.holding(song("a", "1d8"), song("b", "1d6"))
	s.Equal([][]string{{"sung a"}, nil}, dos, "the waiting copy's Taken does nothing, as Overlap's")
	s.Equal([]string{"a", "b"}, links(h), "every copy is held")
	do, _ := h.Fire(songRest)
	s.Equal([]string{"heal a"}, do)
	s.Equal("a more potent song already counts", h.Ask(songRest)[1].Why)
	s.Equal(effects.CauseOverlap, h.Ask(songRest)[1].Because)

	h = endLink(h, "a")
	s.Equal([]string{"b"}, links(h))
	do, _ = h.Fire(songRest)
	s.Equal([]string{"heal b"}, do, "the next most potent takes over")
}

// 1d6 then 1d8: the 1d8 answers at once, and hears its Taken.
func (s *PotencySuite) TestAStrongerCopyAnswersAtOnce() {
	h, dos := s.holding(song("a", "1d6"), song("b", "1d8"))
	s.Equal([][]string{{"sung a"}, {"sung b"}}, dos)
	do, _ := h.Fire(songRest)
	s.Equal([]string{"heal b"}, do)
	h = endLink(h, "b")
	do, _ = h.Fire(songRest)
	s.Equal([]string{"heal a"}, do)
}

// Two equal: the later answers.
func (s *PotencySuite) TestATieGoesToTheLater() {
	h, _ := s.holding(song("a", "1d6"), song("b", "1d6"))
	do, _ := h.Fire(songRest)
	s.Equal([]string{"heal b"}, do)
	wins, err := effects.Held[string]{song("a", "1d6")}.Outranks(song("b", "1d6"))
	s.Require().NoError(err)
	s.True(wins, "the later giving would answer")
}

// Three copies: the most potent answers wherever it sits, and each end
// hands over to the next most potent. Each copy keeps its own link and
// giver, and ends by its own rules.
func (s *PotencySuite) TestThreeCopies() {
	h, _ := s.holding(song("a", "1d6"), song("b", "1d10"), song("c", "1d8"))
	s.Equal([]string{"a", "b", "c"}, links(h))
	do, _ := h.Fire(songRest)
	s.Equal([]string{"heal b"}, do)
	s.Equal("giver c", h[2].Given["giver"])

	h = endLink(h, "b")
	do, _ = h.Fire(songRest)
	s.Equal([]string{"heal c"}, do)
	h = endLink(h, "c")
	do, _ = h.Fire(songRest)
	s.Equal([]string{"heal a"}, do)

	h, _ = s.holding(song("a", "1d6"), song("b", "1d10"), song("c", "1d8"))
	_, after, gone := h.Hear(effects.Event{Subject: "dawn"})
	s.Empty(after, "every copy ends by its own rules, waiting or not")
	s.Len(gone, 3)
}

// Outranks says whether a giving would answer once taken: nothing held,
// or at least as potent as every copy held.
func (s *PotencySuite) TestOutranks() {
	for _, c := range []struct {
		held []any
		give any
		wins bool
	}{
		{nil, "1d6", true},
		{[]any{"1d6"}, "1d8", true},
		{[]any{"1d8"}, "1d6", false},
		{[]any{"1d6", "1d10"}, "1d8", false},
		{[]any{"1d6", "1d8"}, "1d8", true},
	} {
		h := make(effects.Held[string], 0, len(c.held))
		for i, d := range c.held {
			h = append(h, song(string(rune('a'+i)), d))
		}
		wins, err := h.Outranks(song("z", c.give))
		s.Require().NoError(err)
		s.Equal(c.wins, wins, "%v then %v", c.held, c.give)
	}
	wins, err := effects.Held[string]{bless("a", effects.Overlap)}.Outranks(bless("b", effects.Overlap))
	s.Require().NoError(err)
	s.False(wins, "an unranked status outranks nothing")
}

// Dice compare by their average; whole numbers by value, however they
// were read back ("3.0" is 3).
func (s *PotencySuite) TestHowValuesCompare() {
	for _, c := range []struct {
		held, given any
		wins        bool
	}{
		{"1d6", "1d8", true},
		{"1d8", "2d4", true},
		{"2d4", "1d8", false},
		{"d6", "1d6", false},
		{"1d10", "1d12", true},
		{1, 2, true},
		{3, 2, false},
		{2, 2, false},
		{2, float64(3), true},
		{json.Number("4"), 3, false},
		{int64(1), json.Number("2"), true},
		{json.Number("3.0"), float64(3), false},
		{float64(3), json.Number("3.0"), false},
		{json.Number("2.0"), 3, true},
		{-1000000, 1000000, true},
	} {
		wins, err := effects.Potency(c.held, c.given)
		s.Require().NoError(err, "%v then %v", c.held, c.given)
		s.Equal(c.wins, wins, "%v then %v", c.held, c.given)
	}
}

// What cannot be compared is refused, in words: a number against dice, a
// fraction, a non-finite number, a value past a million, dice of no sides
// or no dice, dice past a million, anything else.
func (s *PotencySuite) TestWhatCannotBeComparedIsRefused() {
	for _, c := range []struct {
		held, given any
		says        string
	}{
		{3, "1d4", `3 is a number and "1d4" is dice`},
		{"1d4", 3, `"1d4" is dice and 3 is a number`},
		{"1d6", "1d6+1", `"1d6+1" is neither a whole number nor dice like "1d6" within a million`},
		{"1d6", 2.5, `2.5 is neither a whole number nor dice like "1d6" within a million`},
		{"0d6", "1d6", `"0d6" is neither a whole number nor dice like "1d6" within a million`},
		{"1d6", "1d0", `"1d0" is neither a whole number nor dice like "1d6" within a million`},
		{1, math.Inf(1), `+Inf is neither a whole number nor dice like "1d6" within a million`},
		{1, math.NaN(), `NaN is neither a whole number nor dice like "1d6" within a million`},
		{1, 1000001, `1000001 is neither a whole number nor dice like "1d6" within a million`},
		{json.Number("3.5"), 1, `3.5 is neither a whole number nor dice like "1d6" within a million`},
		{"1d6", "9999999999d9999999999", `"9999999999d9999999999" is neither a whole number nor dice like "1d6" within a million`},
		{"1d6", "1000001d6", `"1000001d6" is neither a whole number nor dice like "1d6" within a million`},
		{"1d6", "+1d6", `"+1d6" is neither a whole number nor dice like "1d6" within a million`},
		{"1d6", true, `true is neither a whole number nor dice like "1d6" within a million`},
	} {
		_, err := effects.Potency(c.held, c.given)
		s.Require().EqualError(err, c.says, "%v then %v", c.held, c.given)
	}
}

// Take refuses a giving that cannot be ranked with what is held, and
// nothing changes: a value missing from the giving or from a held copy,
// or one that cannot be compared.
func (s *PotencySuite) TestTakeRefusesWhatCannotBeRanked() {
	missing := song("b", "1d6")
	delete(missing.Given, "die")
	heldMissing := song("a", "1d6")
	delete(heldMissing.Given, "die")
	for _, c := range []struct {
		held  effects.Held[string]
		given effects.Status[string]
		says  string
	}{
		{effects.Held[string]{song("a", 3)}, song("b", "1d4"), `song's "die" cannot be compared: 3 is a number and "1d4" is dice`},
		{nil, missing, `song's "die" cannot be compared: the giving has no "die"`},
		{effects.Held[string]{heldMissing}, song("b", "1d6"), `song's "die" cannot be compared: a held copy has no "die"`},
	} {
		_, err := c.held.Outranks(c.given)
		s.Require().EqualError(err, c.says)
		do, after, gone, err := c.held.Take(c.given)
		s.Require().EqualError(err, c.says)
		s.Nil(do)
		s.Nil(gone)
		s.Equal(c.held, after)
	}
}

// A Held built by hand with copies that cannot be ranked fails closed: no
// copy answers, each saying why.
func (s *PotencySuite) TestCopiesThatCannotBeRankedAnswerNothing() {
	noValue := song("b", "1d6")
	delete(noValue.Given, "die")
	for _, c := range []struct {
		h    effects.Held[string]
		says string
	}{
		{effects.Held[string]{song("a", 3), song("b", "1d4")}, `song's "die" cannot be compared: 3 is a number and "1d4" is dice`},
		{effects.Held[string]{song("a", "1d6"), noValue}, `song's "die" cannot be compared: a held copy has no "die"`},
		{effects.Held[string]{noValue, song("a", "1d6")}, `song's "die" cannot be compared: a held copy has no "die"`},
	} {
		do, _ := c.h.Fire(songRest)
		s.Empty(do)
		for _, a := range c.h.Ask(songRest) {
			s.Equal(effects.DoesNotApply, a.State)
			s.Equal(effects.CauseOverlap, a.Because)
			s.Equal(c.says, a.Why)
		}
	}
}

// Overlap without PotentBy is as it was: the first given answers, a tie
// or a later more potent value notwithstanding.
func (s *PotencySuite) TestOverlapWithoutPotentByKeepsTheFirst() {
	plain := func(link string, die any) effects.Status[string] {
		st := song(link, die)
		st.PotentBy = ""
		return st
	}
	h, dos := s.holding(plain("a", "1d6"), plain("b", "1d8"))
	s.Equal([][]string{{"sung a"}, nil}, dos)
	do, _ := h.Fire(songRest)
	s.Equal([]string{"heal a"}, do)
	s.Equal("an earlier song already counts", h.Ask(songRest)[1].Why)
}

// Check holds PotentBy to Overlap.
func (s *PotencySuite) TestCheck() {
	s.Require().NoError(song("a", "1d6").Check())
	for _, again := range []effects.Again{effects.Replace, effects.Stack, effects.Ignore} {
		st := song("a", "1d6")
		st.Again = again
		s.Require().EqualError(st.Check(), `ranks its copies by "die", which only again "overlap" does: a "`+string(again)+`" giving holds no copies to rank`)
	}
	deep := song("a", "1d6")
	deep.Again, deep.Deepens, deep.Resources = effects.Deepen, effects.Deepening{Resource: "n", By: pools.Amount{N: 1}}, pools.Pool{"n": {Max: 2, Have: 1}}
	s.Require().Error(deep.Check())
}
