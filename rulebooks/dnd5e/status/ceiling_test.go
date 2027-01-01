// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CeilingSuite holds the ceiling a heal may carry (rpg-project#1949): the
// fraction of the maximum a recipient may be brought to, worn by a cast's
// heal (the Life cleric's Preserve Life, "no higher than half") and by a
// status's heal step (an author's shrine that mends to half, heal_to).
type CeilingSuite struct{ suite.Suite }

func TestCeilingSuite(t *testing.T) { suite.Run(t, new(CeilingSuite)) }

// half is Preserve Life's ceiling, and the shrine's.
var half = status.Ceiling{Numerator: 1, Denominator: 2}

// Catches a ceiling that heals past half, or heals a creature already
// above it: a recipient may regain up to half its maximum, rounded down,
// less what it has, and nothing once it has that much.
func (s *CeilingSuite) TestRoomIsUpToTheFractionOfTheMaximum() {
	for _, tc := range []struct {
		current, maximum, room int
	}{
		{current: 0, maximum: 20, room: 10},
		{current: 4, maximum: 20, room: 6},
		{current: 10, maximum: 20, room: 0},
		{current: 15, maximum: 20, room: 0},
		{current: 0, maximum: 21, room: 10},
		{current: 3, maximum: 7, room: 0},
		{current: 2, maximum: 7, room: 1},
	} {
		s.Equal(tc.room, half.Room(tc.current, tc.maximum), "%d of %d", tc.current, tc.maximum)
	}
	s.Equal(12, status.Ceiling{Numerator: 3, Denominator: 4}.Room(3, 20), "three quarters of 20 is 15")
}

// Catches a ceiling that cannot be met: a numerator of at least one, below
// a positive denominator (a ceiling at the whole maximum is every heal's
// and is left out).
func (s *CeilingSuite) TestAValidCeilingIsAFractionBelowTheWhole() {
	s.Require().NoError(half.Validate())
	for _, bad := range []status.Ceiling{{Numerator: 0, Denominator: 2}, {Numerator: 2, Denominator: 2},
		{Numerator: 3, Denominator: 2}, {Numerator: 1, Denominator: 0}, {Numerator: -1, Denominator: 2}} {
		s.Error(bad.Validate(), "%+v", bad)
	}
}

// Catches a heal step that gives past its ceiling or its maximum, or that
// heals nothing when it names only a ceiling: Regains is the one answer
// whoever carries the step out gives.
func (s *CeilingSuite) TestAHealStepRegainsUnderItsCeiling() {
	ceiling := half
	for name, tc := range map[string]struct {
		heal                     status.Heal
		current, maximum, regain int
	}{
		"plain, under the maximum":      {status.Heal{Amount: 5}, 10, 20, 5},
		"plain, to the maximum":         {status.Heal{Amount: 15}, 10, 20, 10},
		"plain, at the maximum":         {status.Heal{Amount: 5}, 20, 20, 0},
		"ceiling alone heals up to it":  {status.Heal{Ceiling: &ceiling}, 3, 20, 7},
		"ceiling alone, above it":       {status.Heal{Ceiling: &ceiling}, 14, 20, 0},
		"amount under the ceiling":      {status.Heal{Amount: 4, Ceiling: &ceiling}, 3, 20, 4},
		"amount stopped at the ceiling": {status.Heal{Amount: 9, Ceiling: &ceiling}, 3, 20, 7},
		"amount, above the ceiling":     {status.Heal{Amount: 9, Ceiling: &ceiling}, 12, 20, 0},
		"above a lowered maximum":       {status.Heal{Amount: 5}, 25, 20, 0},
	} {
		s.Equal(tc.regain, tc.heal.Regains(tc.current, tc.maximum), name)
	}
}

// Catches a heal step whose ceiling is lost on the wire, or a bad one let
// through: it decodes and encodes back, and a ceiling at the whole is
// refused as the status is read.
func (s *CeilingSuite) TestAHealStepCarriesItsCeilingThroughDecode() {
	doc := `{"again":"ignore","effects":[{"name":"mends","on":["taken"],"do":[{"kind":"heal","ceiling":{"numerator":1,"denominator":2}}]}]}`
	st, err := status.Decode("shrine", []byte(doc))
	s.Require().NoError(err)
	s.Equal([]status.Do{status.Heal{Ceiling: &status.Ceiling{Numerator: 1, Denominator: 2}}}, st.Effects[0].Do)
	encoded, err := status.Encode(st)
	s.Require().NoError(err)
	back, err := status.Decode("shrine", encoded)
	s.Require().NoError(err)
	s.Equal(st.Effects, back.Effects)

	whole := `{"again":"ignore","effects":[{"name":"mends","on":["taken"],"do":[{"kind":"heal","ceiling":{"numerator":2,"denominator":2}}]}]}`
	_, err = status.Decode("shrine", []byte(whole))
	s.ErrorContains(err, "ceiling 2/2")
}

// Catches a ceiling the words leave out: a player reads how far it heals.
func (s *CeilingSuite) TestTheWordsSayTheCeiling() {
	ceiling := half
	s.Equal("heals up to half its hit point maximum", status.SayDo(status.Heal{Ceiling: &ceiling}))
	s.Equal("heals 4, no higher than half its hit point maximum", status.SayDo(status.Heal{Amount: 4, Ceiling: &ceiling}))
	s.Equal("heals, no higher than 3/4 of its hit point maximum",
		status.SayDo(status.Heal{AmountFrom: "hp", Ceiling: &status.Ceiling{Numerator: 3, Denominator: 4}}))
	s.Equal("heals 4", status.SayDo(status.Heal{Amount: 4}))
}

// shrine is an author's status that heals its holder up to half when given.
const shrine = `{"name":"Mended","when_given":[{"heal_to":"half"}]}`

// Catches the author's heal_to compiled to anything but a heal up to half,
// or released before the heal step's carrier gives Regains: below the line
// it compiles to Heal{Ceiling: 1/2} and says so; a site is refused it.
func (s *CeilingSuite) TestAnAuthorsShrineHealsUpToHalf() {
	out, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "mended", Status: json.RawMessage(shrine)})
	s.Require().NoError(err)
	st, err := status.Decode("mended", out.Status)
	s.Require().NoError(err)
	var heals []status.Do
	for _, e := range st.Effects {
		for _, d := range e.Do {
			if h, ok := d.(status.Heal); ok {
				heals = append(heals, h)
			}
		}
	}
	s.Equal([]status.Do{status.Heal{Ceiling: &status.Ceiling{Numerator: 1, Denominator: 2}}}, heals)

	said, err := status.Say(&status.SayInput{ID: "mended", Status: json.RawMessage(shrine), AllowUnreleased: true})
	s.Require().NoError(err)
	s.Contains(said.Sentence, "half its hit point maximum")

	_, err = status.CompileStatus(&status.CompileInput{ID: "mended", Status: json.RawMessage(shrine)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Contains(err.Error(), `when_given[0].heal_to: "heal_to" is built in the rules and not yet released to sites`)

	_, err = status.CompileStatus(&status.CompileInput{ID: "mended",
		Status: json.RawMessage(`{"name":"Mended","when_given":["heal_to"]}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Contains(err.Error(), `when_given[0].heal_to: "heal_to" is built in the rules and not yet released to sites`,
		"written alone, a site is told it is held back, not how to write it")

	_, err = status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "mended",
		Status: json.RawMessage(`{"name":"Mended","when_given":[{"heal_to":"all"}]}`)})
	s.ErrorContains(err, `"all" is not one of: "half"`)
}

// cannotReact is an author's status that takes its holder's reactions.
const cannotReact = `{"name":"Staggered","changes":[{"cannot":["react"]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`

// Catches the author's cannot without react, or react compiled to anything
// but the Can word, or released before the reaction offers ask it: below
// the line it compiles to Cannot react and says "cannot take reactions"; a
// site is refused it.
func (s *CeilingSuite) TestAnAuthorCanSayCannotReact() {
	out, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "staggered", Status: json.RawMessage(cannotReact)})
	s.Require().NoError(err)
	st, err := status.Decode("staggered", out.Status)
	s.Require().NoError(err)
	var cannots []status.Do
	for _, e := range st.Effects {
		for _, d := range e.Do {
			if c, ok := d.(status.Cannot); ok {
				cannots = append(cannots, c)
			}
		}
	}
	s.Equal([]status.Do{status.Cannot{What: []effects.Value{status.CanReact}}}, cannots)

	var label string
	for _, w := range status.AllWords(&status.WordsInput{}).Words {
		if w.Word != "cannot" {
			continue
		}
		for _, v := range w.Values {
			if v.Word == "react" {
				label = v.Label
			}
		}
	}
	s.Equal("cannot take reactions", label)

	_, err = status.CompileStatus(&status.CompileInput{ID: "staggered", Status: json.RawMessage(cannotReact)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Contains(err.Error(), `changes[0].cannot[0]: "react" is built in the rules and not yet released to sites`)
}
