// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package behavior_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// select_method_test.go pins the second way a list of rows can select
// (rpg-project#1717): FIRST, the first eligible row in authored order, no die.
// Judging is the same machine for both methods; only the last step differs.

type SelectMethodSuite struct{ suite.Suite }

func TestSelectMethodSuite(t *testing.T) { suite.Run(t, new(SelectMethodSuite)) }

// noDie fails the test if the pick rolls at all.
type noDie struct{ s *SelectMethodSuite }

func (d noDie) Roll(_ context.Context, size int) (int, error) {
	d.s.Fail("the die was rolled", "asked for a d%d", size)
	return 1, nil
}

func twoOpenRows() behavior.Table {
	return behavior.Table{anEventKey: {
		{Weight: 1, Say: "first row"},
		{Weight: 1, Say: "second row"},
	}}
}

func (s *SelectMethodSuite) TestFirstSelectsRowZeroAndNeverRollsTheDie() {
	for range 3 {
		out, err := behavior.Pick(context.Background(), &behavior.PickInput{
			Key: anEventKey, Table: twoOpenRows(), Method: behavior.MethodFirst, Die: noDie{s}})
		s.Require().NoError(err)
		s.Equal(0, out.Entry)
		s.Equal([]int{0}, out.Path)
		s.Equal("first row", out.Answer.Say)
		s.Zero(out.Roll, "first has no roll, none is invented")
		s.Zero(out.Of, "first has no total, none is invented")
	}
}

func (s *SelectMethodSuite) TestFirstNeedsNoDieAtAll() {
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: anEventKey, Table: twoOpenRows(), Method: behavior.MethodFirst})
	s.Require().NoError(err)
	s.Equal(0, out.Entry)
}

func (s *SelectMethodSuite) TestRollOnTheSameListLandsOnRowOne() {
	for _, method := range []behavior.Method{"", behavior.MethodRoll} {
		out, err := behavior.Pick(context.Background(), &behavior.PickInput{
			Key: anEventKey, Table: twoOpenRows(), Method: method, Die: &facedDie{face: 101}})
		s.Require().NoError(err)
		s.Equal(1, out.Entry, "the method, not the order, decided (%q)", method)
		s.Equal(101, out.Roll)
		s.Equal(200, out.Of, "two rows at weight 1, loaded at 100 percent each")
	}
}

func (s *SelectMethodSuite) TestFirstSkipsARowWhoseConditionDoesNotHold() {
	table := behavior.Table{anEventKey: {
		{Weight: 1, Say: "needs a sighting", When: []behavior.When{{Enemy: behavior.EnemySeen}}},
		{Weight: 1, Say: "open"},
	}}
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: anEventKey, Table: table, Method: behavior.MethodFirst, Die: noDie{s}})
	s.Require().NoError(err)
	s.Equal(1, out.Entry)
	s.False(out.Rows[0].Held, "the verdict is recorded exactly as it is for roll")
	s.True(out.Rows[1].Held)
	s.Len(out.Candidates, 1)
}

func (s *SelectMethodSuite) TestFirstIgnoresTheWeightOfARow() {
	table := behavior.Table{anEventKey: {
		{Weight: 1, Say: "light"},
		{Weight: 90, Say: "heavy"},
	}}
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: anEventKey, Table: table, Method: behavior.MethodFirst, Die: noDie{s}})
	s.Require().NoError(err)
	s.Equal(0, out.Entry)
}

func (s *SelectMethodSuite) TestNoRowEligibleIsSilentUnderEitherMethod() {
	table := behavior.Table{anEventKey: {
		{Weight: 1, Say: "needs a sighting", When: []behavior.When{{Enemy: behavior.EnemySeen}}},
	}}
	for _, method := range []behavior.Method{behavior.MethodRoll, behavior.MethodFirst} {
		_, err := behavior.Pick(context.Background(), &behavior.PickInput{
			Key: anEventKey, Table: table, Method: method, Die: noDie{s}})
		s.ErrorIs(err, behavior.ErrSilent, string(method))
	}
}

func (s *SelectMethodSuite) TestNoRowEligibleOnTimeHoldsUnderEitherMethod() {
	table := behavior.Table{behavior.KeyTime: {
		{Weight: 1, Say: "needs a sighting", When: []behavior.When{{Enemy: behavior.EnemySeen}}},
	}}
	for _, method := range []behavior.Method{behavior.MethodRoll, behavior.MethodFirst} {
		out, err := behavior.Pick(context.Background(), &behavior.PickInput{
			Key: behavior.KeyTime, Table: table, Method: method, Die: noDie{s}})
		s.Require().NoError(err)
		s.True(out.Answer.Hold, string(method))
		s.Equal(-1, out.Entry)
	}
}

func (s *SelectMethodSuite) TestTheTraceNamesTheMethod() {
	for _, tc := range []struct {
		given, named behavior.Method
		die          behavior.Die
	}{
		{"", behavior.MethodRoll, &facedDie{face: 1}},
		{behavior.MethodRoll, behavior.MethodRoll, &facedDie{face: 1}},
		{behavior.MethodFirst, behavior.MethodFirst, noDie{s}},
	} {
		out, err := behavior.Pick(context.Background(), &behavior.PickInput{
			Key: anEventKey, Table: twoOpenRows(), Method: tc.given, Die: tc.die})
		s.Require().NoError(err)
		s.Equal(tc.named, out.Method, "given %q", tc.given)
	}
}

func (s *SelectMethodSuite) TestAnUnknownMethodIsRefusedByName() {
	_, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: anEventKey, Table: twoOpenRows(), Method: "last", Die: &facedDie{face: 1}})
	s.Require().ErrorIs(err, behavior.ErrUnknownMethod)
	s.Contains(err.Error(), `"last"`)
}

func (s *SelectMethodSuite) TestFirstAppliesToTheListsOwnLevelAndNestedLevelsKeepRolling() {
	table := behavior.Table{anEventKey: {
		{Weight: 1, Rows: []behavior.Answer{{Weight: 1, Say: "inner a"}, {Weight: 1, Say: "inner b"}}},
		{Weight: 1, Say: "outer second"},
	}}
	die := &facedDie{face: 101}
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: anEventKey, Table: table, Method: behavior.MethodFirst, Die: die})
	s.Require().NoError(err)
	s.Equal([]int{0, 1}, out.Path, "the group is the first eligible row; inside it the die still decides")
	s.Equal("inner b", out.Answer.Say)
	s.Zero(out.Roll, "no roll at the list's own level")
	s.Equal(101, out.Rows[0].Roll, "the nested level rolled")
}

func (s *SelectMethodSuite) TestAComposerInstanceCarriesItsMethodThroughItsCopy() {
	spec := compositionSpec("worker", "first work", 1)
	spec.Table["work"] = []behavior.Answer{{Weight: 1, Say: "first work"}, {Weight: 1, Say: "second work"}}
	config := compositionConfig(spec)
	config.Selects = map[string]map[behavior.AnswerKey]behavior.Method{"worker": {"work": behavior.MethodFirst}}
	composer, err := behavior.NewComposer(&config)
	s.Require().NoError(err)
	out, err := composer.Decide(context.Background(), &behavior.DecideInput{On: composeTick, Die: noDie{s}})
	s.Require().NoError(err)
	s.Equal("first work", out.Pick.Answer.Say)
	s.Equal(behavior.MethodFirst, out.Pick.Method)
}

func (s *SelectMethodSuite) TestAComposerRefusesAMethodForATableItDoesNotHave() {
	spec := compositionSpec("worker", "x", 1)
	config := compositionConfig(spec)
	config.Selects = map[string]map[behavior.AnswerKey]behavior.Method{"worker": {"nowhere": behavior.MethodFirst}}
	_, err := behavior.NewComposer(&config)
	s.Require().Error(err)
	s.Contains(err.Error(), "nowhere")
}

func (s *SelectMethodSuite) TestAComposerRefusesAnUnknownMethod() {
	spec := compositionSpec("worker", "x", 1)
	config := compositionConfig(spec)
	config.Selects = map[string]map[behavior.AnswerKey]behavior.Method{"worker": {"work": "last"}}
	_, err := behavior.NewComposer(&config)
	s.True(errors.Is(err, behavior.ErrUnknownMethod))
}

func (s *SelectMethodSuite) TestAComposerRefusesAMethodForAnInstanceItDoesNotHave() {
	config := compositionConfig(compositionSpec("worker", "x", 1))
	config.Selects = map[string]map[behavior.AnswerKey]behavior.Method{"ghost": {"work": behavior.MethodFirst}}
	_, err := behavior.NewComposer(&config)
	s.Require().Error(err)
	s.Contains(err.Error(), "ghost")
}

func (s *SelectMethodSuite) TestARestoredComposerSelectsAsTheSavedOneDid() {
	spec := compositionSpec("worker", "first work", 1)
	spec.Table["work"] = []behavior.Answer{{Weight: 1, Say: "first work"}, {Weight: 1, Say: "second work"}}
	config := compositionConfig(spec)
	config.Selects = map[string]map[behavior.AnswerKey]behavior.Method{"worker": {"work": behavior.MethodFirst}}
	composer, err := behavior.NewComposer(&config)
	s.Require().NoError(err)
	restored, err := behavior.LoadComposer(&behavior.LoadComposerInput{Config: config, Data: composer.ToData()})
	s.Require().NoError(err)
	out, err := restored.Decide(context.Background(), &behavior.DecideInput{On: composeTick, Die: noDie{s}})
	s.Require().NoError(err)
	s.Equal(behavior.MethodFirst, out.Pick.Method)
}
