// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// MostPotentSuite covers the sixth Again, MostPotent: same-named effects do
// not stack, the most potent one applies. A second giving is compared with
// the held copy by the value its PotentBy names in Given; the greater is
// kept, the lesser goes, a tie keeps the first.
type MostPotentSuite struct{ suite.Suite }

func TestMostPotentSuite(t *testing.T) { suite.Run(t, new(MostPotentSuite)) }

// song is a most-potent status given by giver under link with die; it says
// "sung" as it is taken and "heal <die>" on rest.
func song(giver, link string, die any) effects.Status[string] {
	return effects.Status[string]{
		Name: "song", Link: link, Again: effects.MostPotent, PotentBy: "die",
		Given: map[string]any{"die": die, "giver": giver},
		Effects: []effects.Effect[string]{
			{Name: "taken", On: on(effects.Taken), Do: []string{"sung"}},
		},
	}
}

// A greater giving takes the held copy's place: the held one ends,
// Replaced, and the new one is held with its own giver and link and hears
// Taken.
func (s *MostPotentSuite) TestAGreaterGivingTakesThePlace() {
	_, h, _ := take(s.Require(), nil, song("bard-1", "a", "1d6"))
	wins, err := h.Outranks(song("bard-2", "b", "1d8"))
	s.Require().NoError(err)
	s.True(wins)

	do, h, gone := take(s.Require(), h, song("bard-2", "b", "1d8"))
	s.Equal([]string{"sung"}, do, "the new one hears Taken")
	s.Equal([]effects.Gone{{Status: "song", Link: "a", Why: effects.Replaced}}, gone)
	s.Require().Len(h, 1)
	s.Equal("b", h[0].Link)
	s.Equal("bard-2", h[0].Given["giver"])
}

// A lesser or equal giving changes nothing and fires nothing: the held
// copy keeps its giver and link. A tie keeps the first.
func (s *MostPotentSuite) TestALesserOrEqualGivingChangesNothing() {
	for _, die := range []any{"1d6", "1d4", "2d2"} {
		_, h, _ := take(s.Require(), nil, song("bard-1", "a", "1d6"))
		wins, err := h.Outranks(song("bard-2", "b", die))
		s.Require().NoError(err)
		s.False(wins, "%v", die)

		do, after, gone := take(s.Require(), h, song("bard-2", "b", die))
		s.Empty(do, "%v", die)
		s.Empty(gone, "%v", die)
		s.Equal(h, after, "%v: the first is kept", die)
	}
}

// Dice compare by their average, so a d8 beats a d6 and 2d4 (5) beats
// 1d8 (4.5); whole numbers compare by value, however they were read back.
func (s *MostPotentSuite) TestHowValuesCompare() {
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
	} {
		_, h, _ := take(s.Require(), nil, song("x", "a", c.held))
		wins, err := h.Outranks(song("y", "b", c.given))
		s.Require().NoError(err, "%v then %v", c.held, c.given)
		s.Equal(c.wins, wins, "%v then %v", c.held, c.given)
	}
}

// What cannot be compared is refused, in words, and nothing changes: a
// flat number against dice, a value missing, one that is neither a whole
// number nor dice such as "1d6+1".
func (s *MostPotentSuite) TestWhatCannotBeComparedIsRefused() {
	for _, c := range []struct {
		held, given any
		says        string
	}{
		{3, "1d4", `song's "die" cannot be compared: 3 is a number and "1d4" is dice`},
		{"1d4", 3, `song's "die" cannot be compared: "1d4" is dice and 3 is a number`},
		{"1d6", nil, `song's "die" cannot be compared: the giving has no "die"`},
		{"1d6", "1d6+1", `song's "die" cannot be compared: "1d6+1" is neither a whole number nor dice like "1d6"`},
		{"1d6", 2.5, `song's "die" cannot be compared: 2.5 is neither a whole number nor dice like "1d6"`},
		{"0d6", "1d6", `song's "die" cannot be compared: "0d6" is neither a whole number nor dice like "1d6"`},
	} {
		_, h, _ := take(s.Require(), nil, song("x", "a", c.held))
		given := song("y", "b", c.given)
		if c.given == nil {
			delete(given.Given, "die")
		}
		_, err := h.Outranks(given)
		s.Require().EqualError(err, c.says)
		do, after, gone, err := h.Take(given)
		s.Require().EqualError(err, c.says)
		s.Nil(do)
		s.Nil(gone)
		s.Equal(h, after)
	}
}

// With none of its name held, a most-potent status is simply added; an
// unrelated status held is left alone.
func (s *MostPotentSuite) TestWithNoneHeldItIsAdded() {
	other := effects.Status[string]{Name: "other", Again: effects.Stack}
	h := effects.Held[string]{other}
	wins, err := h.Outranks(song("x", "a", 3))
	s.Require().NoError(err)
	s.True(wins, "nothing of its name to outrank")
	do, h, gone := take(s.Require(), h, song("x", "a", 3))
	s.Equal([]string{"sung"}, do)
	s.Empty(gone)
	s.Len(h, 2)
}

// Outranks is false, with no error, for a status whose Again is not
// MostPotent.
func (s *MostPotentSuite) TestOutranksIsForMostPotentOnly() {
	h := effects.Held[string]{{Name: "other", Again: effects.Replace}}
	wins, err := h.Outranks(effects.Status[string]{Name: "other", Again: effects.Replace})
	s.Require().NoError(err)
	s.False(wins)
}

// Check holds MostPotent and PotentBy together.
func (s *MostPotentSuite) TestCheck() {
	s.Require().NoError(song("x", "a", "1d6").Check())
	noKey := song("x", "a", "1d6")
	noKey.PotentBy = ""
	s.Require().EqualError(noKey.Check(), `again is "most_potent" and compares nothing: name the given value it compares in potent_by`)
	stray := effects.Status[string]{Name: "s", Again: effects.Ignore, PotentBy: "die"}
	s.Require().EqualError(stray.Check(), `compares "die", which only again "most_potent" does: a "ignore" giving compares nothing`)
}
