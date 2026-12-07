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

// NotedSuite is the `noted` condition: a row asks whether a topic is among
// those the host handed for the one a moment is about. The module knows no
// topic's meaning; every topic here is a fixture.
type NotedSuite struct {
	suite.Suite
}

func TestNotedSuite(t *testing.T) { suite.Run(t, new(NotedSuite)) }

func noted(topic string) behavior.When {
	return behavior.When{Noted: behavior.Name{Literal: topic}}
}

func (s *NotedSuite) candidate(w behavior.When, facts behavior.Facts) bool {
	table := behavior.Table{behavior.KeyTime: {{Weight: 1, When: []behavior.When{w}, Hold: true}}}
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: behavior.KeyTime, Table: table, Facts: facts, Die: &facedDie{face: 1}})
	s.Require().NoError(err)

	return out.Entry == 0
}

func (s *NotedSuite) TestANotedRowHoldsOnlyForATopicHeldAboutTheOneNamed() {
	about := behavior.Facts{NotedAbout: []string{"alpha"}}
	s.True(s.candidate(noted("alpha"), about), "positive first: the topic is held")
	s.False(s.candidate(noted("beta"), about), "another topic is held, not this one")
	s.False(s.candidate(noted("alpha"), behavior.Facts{}), "nobody named: nothing handed")
	s.False(s.candidate(noted("alpha"), behavior.Facts{NotedAbout: []string{}}), "handed, and empty")
}

func (s *NotedSuite) TestANotedPatternMatchesTheWholeTopic() {
	about := behavior.Facts{NotedAbout: []string{"alpha-one"}}
	s.True(s.candidate(behavior.When{Noted: behavior.Name{Pattern: "alpha-.*"}}, about))
	s.False(s.candidate(behavior.When{Noted: behavior.Name{Pattern: "alpha"}}, about), "the whole name, not inside it")
}

func (s *NotedSuite) TestNotUnderNotedIsPlainNegation() {
	not := behavior.When{Not: &behavior.When{Noted: behavior.Name{Literal: "alpha"}}}
	s.False(s.candidate(not, behavior.Facts{NotedAbout: []string{"alpha"}}))
	s.True(s.candidate(not, behavior.Facts{}), "nothing handed: the `not` holds")
}

func (s *NotedSuite) TestNotedIsOneCondition() {
	w := behavior.When{Noted: behavior.Name{Literal: "alpha"}, Fact: behavior.Name{Literal: "beta"}}
	err := w.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadWhen)
	s.Equal("a `when` entry names `fact` and `noted`; give each its own entry in the list, "+
		"and every entry must hold: behavior: when cannot be read", err.Error())

	one := noted("alpha")
	s.Require().NoError(one.Validate(), "positive first: alone it is one condition")
}

func (s *NotedSuite) TestANotedNameThatIsBothFormsIsRefused() {
	w := behavior.When{Noted: behavior.Name{Literal: "alpha", Pattern: "b"}}
	err := w.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadWhen)
	s.Contains(err.Error(), "`noted` names both")

	bad := behavior.When{Noted: behavior.Name{Pattern: "("}}
	err = bad.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadWhen)
	s.Contains(err.Error(), "`noted` /(/ is not a pattern")
}

func (s *NotedSuite) TestAConditionThatDoesNotAskMarshalsAsBefore() {
	plain, err := json.Marshal(behavior.When{Enemy: behavior.EnemySeen})
	s.Require().NoError(err)
	s.NotContains(string(plain), "Noted")

	asked, err := json.Marshal(noted("alpha"))
	s.Require().NoError(err)
	s.Contains(string(asked), `"Noted":"alpha"`)

	var back behavior.When
	s.Require().NoError(json.Unmarshal(asked, &back))
	s.Equal(noted("alpha"), back)
}
