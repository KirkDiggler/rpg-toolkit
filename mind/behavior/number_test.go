// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package behavior_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// NumberSuite is the `number` condition (rpg-project#1569, ruling 19): a row
// compares a number the asker handed this pick. The module knows no name's
// meaning; every name and value here is a fixture.
type NumberSuite struct {
	suite.Suite
}

func TestNumberSuite(t *testing.T) { suite.Run(t, new(NumberSuite)) }

const pot = "pot"

func ptr(n int) *int { return &n }

func between(name string, atLeast, atMost *int) behavior.When {
	return behavior.When{Number: &behavior.NumberWhen{Name: name, AtLeast: atLeast, AtMost: atMost}}
}

func (s *NumberSuite) pick(table behavior.Table, facts behavior.Facts, face int) *behavior.PickOutput {
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: behavior.KeyTime, Table: table, Facts: facts, Die: &facedDie{face: face}})
	s.Require().NoError(err)
	s.Require().NotNil(out)

	return out
}

func (s *NumberSuite) onlyRow(w ...behavior.When) behavior.Table {
	return behavior.Table{behavior.KeyTime: {{Weight: 1, When: w, Hold: true}}}
}

func (s *NumberSuite) candidate(table behavior.Table, facts behavior.Facts) bool {
	return s.pick(table, facts, 1).Entry == 0
}

func handed(n int) behavior.Facts { return behavior.Facts{Numbers: map[string]int{pot: n}} }

func (s *NumberSuite) TestAtLeastHoldsAtTheBoundAndAbove() {
	table := s.onlyRow(between(pot, ptr(200), nil))
	s.True(s.candidate(table, handed(200)), "at the bound: inclusive")
	s.True(s.candidate(table, handed(500)), "above it")
	s.False(s.candidate(table, handed(199)), "below it")
}

func (s *NumberSuite) TestAtMostHoldsAtTheBoundAndBelow() {
	table := s.onlyRow(between(pot, nil, ptr(50)))
	s.True(s.candidate(table, handed(50)), "at the bound: inclusive")
	s.True(s.candidate(table, handed(0)), "a handed zero is a number")
	s.False(s.candidate(table, handed(51)), "above it")
}

func (s *NumberSuite) TestBothBoundsMeanBetween() {
	table := s.onlyRow(between(pot, ptr(100), ptr(200)))
	s.True(s.candidate(table, handed(100)), "the low bound")
	s.True(s.candidate(table, handed(200)), "the high bound")
	s.True(s.candidate(table, handed(150)), "between")
	s.False(s.candidate(table, handed(99)), "under")
	s.False(s.candidate(table, handed(201)), "over")
	one := s.onlyRow(between(pot, ptr(7), ptr(7)))
	s.True(s.candidate(one, handed(7)), "equal bounds are exactly that number")
	s.False(s.candidate(one, handed(8)))
}

func (s *NumberSuite) TestANumberNotHandedHoldsNothing() {
	table := s.onlyRow(between(pot, nil, ptr(1000)))
	s.True(s.candidate(table, handed(0)), "the control: handed, it holds")
	s.False(s.candidate(table, behavior.Facts{}), "nothing handed: never zero")
	s.False(s.candidate(table, behavior.Facts{Numbers: map[string]int{"stake": 5}}), "another number handed, not this one")
	s.False(s.candidate(table, behavior.Facts{Numbers: map[string]int{}}), "an empty hand")
}

func (s *NumberSuite) TestTheNameIsMatchedWholeAndCaseExactly() {
	table := s.onlyRow(between(pot, ptr(1), nil))
	s.True(s.candidate(table, handed(5)), "pot holds pot")
	s.False(s.candidate(table, behavior.Facts{Numbers: map[string]int{"Pot": 5}}), "Pot is not pot")
	s.False(s.candidate(table, behavior.Facts{Numbers: map[string]int{"pots": 5}}), "nor pots")
}

func (s *NumberSuite) TestNotIsPlainNegation() {
	inner := between(pot, ptr(200), nil)
	table := s.onlyRow(behavior.When{Not: &inner})
	s.False(s.candidate(table, handed(300)), "a big pot: the `not` does not hold")
	s.True(s.candidate(table, handed(100)), "a small pot: it holds")
	s.True(s.candidate(table, behavior.Facts{}), "not handed: the condition is false, so the `not` holds")
}

func (s *NumberSuite) TestTwoEntriesAreAnd() {
	table := s.onlyRow(between(pot, ptr(200), nil), between("stake", nil, ptr(10)))
	both := behavior.Facts{Numbers: map[string]int{pot: 300, "stake": 5}}
	s.True(s.candidate(table, both), "both hold")
	s.False(s.candidate(table, behavior.Facts{Numbers: map[string]int{pot: 100, "stake": 5}}), "only the stake holds")
	s.False(s.candidate(table, behavior.Facts{Numbers: map[string]int{pot: 300, "stake": 50}}), "only the pot holds")
	s.False(s.candidate(table, handed(300)), "the stake was not handed")
}

// TestTheDieDecidesAmongTheEligibleRows: same facts, two faces, two picks. This
// is what lets a creature with weighted rows vary on one and the same pot.
func (s *NumberSuite) TestTheDieDecidesAmongTheEligibleRows() {
	table := behavior.Table{behavior.KeyTime: {
		{Weight: 1, Hold: true, When: []behavior.When{between(pot, ptr(200), nil)}},
		{Weight: 1, Hold: true, When: []behavior.When{between(pot, ptr(200), nil)}},
		{Weight: 5, Hold: true, When: []behavior.When{between(pot, nil, ptr(10))}},
	}}
	facts := handed(500)
	s.Equal(0, s.pick(table, facts, 50).Entry, "a low face: the first eligible row")
	s.Equal(1, s.pick(table, facts, 150).Entry, "a high face, the same facts: the second")
	s.Equal(s.pick(table, facts, 150).Entry, s.pick(table, facts, 150).Entry, "same facts, same die, same answer")
}

func (s *NumberSuite) TestARowIsOnTheTableOnlyAtTheRightPot() {
	table := behavior.Table{behavior.KeyTime: {
		{Weight: 1, Hold: true},
		{Weight: 1, Hold: true, When: []behavior.When{between(pot, ptr(200), nil)}},
	}}
	s.Equal(1, s.pick(table, handed(500), 150).Entry, "a big pot: the die reaches the second row")
	s.Equal(0, s.pick(table, handed(100), 150).Entry, "a small pot: only the first row is on the table")
}

func (s *NumberSuite) TestTheWordIsOneConditionAndOmittedWhenEmpty() {
	w := between(pot, ptr(200), nil)
	s.NoError(w.Validate())
	b, err := json.Marshal(w)
	s.Require().NoError(err)
	s.Contains(string(b), `"Number":{"Name":"pot","AtLeast":200}`)
	s.NotContains(string(b), "AtMost", "an absent bound is not written")
	var back behavior.When
	s.Require().NoError(json.Unmarshal(b, &back))
	s.Equal(w, back)

	plain, err := json.Marshal(behavior.When{Enemy: behavior.EnemySeen})
	s.Require().NoError(err)
	s.NotContains(string(plain), "Number", "a condition that names no number marshals as it always did")

	both := behavior.When{Enemy: behavior.EnemySeen, Number: w.Number}
	err = both.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadWhen)
	s.Contains(err.Error(), "names `enemy` and `number`")
}

func (s *NumberSuite) TestRefusals() {
	for name, tc := range map[string]struct {
		when behavior.When
		says string
	}{
		"blank name":    {between("", ptr(1), nil), "`number` needs a `name`"},
		"no bound":      {between(pot, nil, nil), "`number: pot` has no bound; give it `at_least`, `at_most` or both"},
		"crossed bound": {between(pot, ptr(9), ptr(3)), "`number: pot` at least 9 is more than at most 3"},
	} {
		s.Run(name, func() {
			s.Require().NoError((&behavior.When{Number: &behavior.NumberWhen{Name: pot, AtLeast: ptr(1)}}).Validate(),
				"the control: a well formed number is accepted")
			err := tc.when.Validate()
			s.Require().ErrorIs(err, behavior.ErrBadWhen)
			s.Contains(err.Error(), tc.says)
			inner := tc.when
			nested := behavior.When{Not: &inner}
			s.Require().Error(nested.Validate(), "inside a not too")
		})
	}
}

// TestAnAnswerWithABadNumberIsRefusedWhenTheRowIsValidated: the refusal reaches
// the row, so a table is refused as it is built.
func (s *NumberSuite) TestAnAnswerWithABadNumberIsRefusedWhenTheRowIsValidated() {
	good := behavior.Answer{Weight: 1, Hold: true, When: []behavior.When{between(pot, ptr(1), ptr(2))}}
	s.Require().NoError(good.Validate(), "the control")
	bad := behavior.Answer{Weight: 1, Hold: true, When: []behavior.When{between(pot, ptr(9), ptr(3))}}
	err := bad.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadWhen)
	s.Contains(err.Error(), "more than at most")
}

// TestAnAtMostOfZeroIsARealBound: zero is a bound, not "no bound" (rpg-project#1569).
func (s *NumberSuite) TestAnAtMostOfZeroIsARealBound() {
	table := s.onlyRow(between(pot, nil, ptr(0)))
	s.True(s.candidate(table, handed(0)), "at the bound: inclusive")
	s.True(s.candidate(table, handed(-1)), "below it")
	s.False(s.candidate(table, handed(1)), "above it: a bound of zero is not read as no bound")
}

// TestTheRowsOwnNameIsMatchedWholeAndCaseExactly: the name a row writes is
// compared as written, so `Pot`, ` pot` and `pot ` are other numbers than
// `pot` (the mirror of the handed side's test above).
func (s *NumberSuite) TestTheRowsOwnNameIsMatchedWholeAndCaseExactly() {
	s.True(s.candidate(s.onlyRow(between(pot, ptr(1), nil)), handed(5)), "the control: a row naming pot holds when pot is handed")
	for _, name := range []string{"Pot", "POT", " pot", "pot ", "po"} {
		table := s.onlyRow(between(name, ptr(1), nil))
		s.False(s.candidate(table, handed(5)), "a row naming %q does not hold when pot is handed", name)
	}
}
