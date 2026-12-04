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

// StatusSuite is the `status` condition (rpg-project#1561, story #1458): a row
// asks whether its creature itself holds a status, in the spelling the caller
// puts in [behavior.Facts.Statuses]. The module reads it and decides nothing
// about any creature; every status here is a fixture.
type StatusSuite struct {
	suite.Suite
}

func TestStatusSuite(t *testing.T) { suite.Run(t, new(StatusSuite)) }

const sick = "sick"

func inStatus() behavior.When { return behavior.When{Status: sick} }

func (s *StatusSuite) pick(table behavior.Table, facts behavior.Facts, face int) *behavior.PickOutput {
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: behavior.KeyTime, Table: table, Facts: facts, Die: &facedDie{face: face}})
	s.Require().NoError(err)
	s.Require().NotNil(out)

	return out
}

// candidate reports whether row 0 of a one-row table is on the table.
func (s *StatusSuite) candidate(table behavior.Table, facts behavior.Facts) bool {
	return s.pick(table, facts, 1).Entry == 0
}

func (s *StatusSuite) onlyRow(w ...behavior.When) behavior.Table {
	return behavior.Table{behavior.KeyTime: {{Weight: 1, When: w, Hold: true}}}
}

func (s *StatusSuite) TestAStatusConditionHoldsWhenTheCreatureHoldsIt() {
	table := s.onlyRow(inStatus())
	s.True(s.candidate(table, behavior.Facts{Statuses: []string{sick}}), "a sick creature")
	s.True(s.candidate(table, behavior.Facts{Statuses: []string{"drunk", sick}}), "sick among others")
}

func (s *StatusSuite) TestAStatusConditionDoesNotHoldWithoutIt() {
	table := s.onlyRow(inStatus())
	s.True(s.candidate(table, behavior.Facts{Statuses: []string{sick}}), "the control: holding it holds")
	s.False(s.candidate(table, behavior.Facts{}), "nothing told")
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{}}), "holds nothing")
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{"drunk"}}), "another status")
}

func (s *StatusSuite) TestTheWordIsExactNotAPrefix() {
	table := s.onlyRow(inStatus())
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{"sickly"}}))
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{"sic"}}))
}

func (s *StatusSuite) TestNotIsPlainNegation() {
	inner := inStatus()
	table := s.onlyRow(behavior.When{Not: &inner})
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{sick}}), "sick: the `not` does not hold")
	s.True(s.candidate(table, behavior.Facts{}), "not sick: it holds")
}

// TestAnotherCreaturesStatusIsNotMine: the module reads the one creature's own
// facts, so a status in somebody else's facts says nothing about this one.
func (s *StatusSuite) TestAnotherCreaturesStatusIsNotMine() {
	table := s.onlyRow(inStatus())
	mine := behavior.Facts{Statuses: []string{sick}}
	theirs := behavior.Facts{}
	s.True(s.candidate(table, mine), "my own status holds")
	s.False(s.candidate(table, theirs), "the creature beside me, holding none, does not")
}

func (s *StatusSuite) TestWithAnotherEntryBothMustHold() {
	table := s.onlyRow(inStatus(), behavior.When{Enemy: behavior.EnemyReach})
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{sick}}), "sick, no foe in reach")
	s.True(s.candidate(table, behavior.Facts{Statuses: []string{sick}, EnemyInReach: true}), "sick and a foe in reach")
	s.False(s.candidate(table, behavior.Facts{EnemyInReach: true}), "a foe in reach but not sick")
}

// TestARowIsOnTheTableOnlyWhileTheStatusIsHeld: weights decide among the rows
// that are on the table, so the sick row wins the die only while sick.
func (s *StatusSuite) TestARowIsOnTheTableOnlyWhileTheStatusIsHeld() {
	table := behavior.Table{behavior.KeyTime: {
		{Weight: 1, Hold: true},
		{Weight: 1, When: []behavior.When{inStatus()}, Hold: true},
	}}
	// The die is 100 per unit of weight: two rows of weight 1 make 200, and
	// face 150 lands on the second.
	s.Equal(1, s.pick(table, behavior.Facts{Statuses: []string{sick}}, 150).Entry, "sick: the die reaches the sick row")
	// With the status gone only the first row is on the table, so any face lands on it.
	s.Equal(0, s.pick(table, behavior.Facts{}, 150).Entry, "not sick: the sick row is off the table")
	s.Equal(0, s.pick(table, behavior.Facts{Statuses: []string{sick}}, 50).Entry, "and a low face is the first row either way")
}

func (s *StatusSuite) TestTheWordIsOneConditionAndOmittedWhenEmpty() {
	w := inStatus()
	s.NoError(w.Validate())
	b, err := json.Marshal(w)
	s.Require().NoError(err)
	s.Contains(string(b), `"Status":"sick"`)
	var back behavior.When
	s.Require().NoError(json.Unmarshal(b, &back))
	s.Equal(w, back)

	plain, err := json.Marshal(behavior.When{Enemy: behavior.EnemySeen})
	s.Require().NoError(err)
	s.NotContains(string(plain), "Status", "a condition that names no status marshals as it always did")

	both := behavior.When{Enemy: behavior.EnemySeen, Status: sick}
	err = both.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadWhen)
	s.Contains(err.Error(), "names `enemy` and `status`")

	within := behavior.When{Status: sick, Within: 2}
	s.Require().ErrorIs(within.Validate(), behavior.ErrBadWhen, "a deed's span does not belong beside a status")
}

// TestTheWordIsMatchedCaseExactly: ids are spelled one way, so `Sick` is not
// `sick`.
func (s *StatusSuite) TestTheWordIsMatchedCaseExactly() {
	table := s.onlyRow(inStatus())
	s.True(s.candidate(table, behavior.Facts{Statuses: []string{"sick"}}), "holding sick satisfies status: sick")
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{"Sick"}}), "holding Sick does not")
	s.False(s.candidate(table, behavior.Facts{Statuses: []string{"SICK"}}), "nor SICK")
}
