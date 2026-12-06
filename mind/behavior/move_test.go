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

// MoveSuite is the `move` word (rpg-project#1562, ruling 21): a row carries
// keep, turn and watch parts. The module carries them and reads none; every
// number and word here is a fixture.
type MoveSuite struct {
	suite.Suite
}

func TestMoveSuite(t *testing.T) { suite.Run(t, new(MoveSuite)) }

func (s *MoveSuite) pick(table behavior.Table, facts behavior.Facts, temper behavior.Temper) *behavior.PickOutput {
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: "table", Table: table, Facts: facts, Temper: temper, Die: &facedDie{face: 1}})
	s.Require().NoError(err)
	s.Require().NotNil(out)

	return out
}

func keepBest(n int) *behavior.Move { return &behavior.Move{Keep: &behavior.Keep{Best: n}} }

// twoRows is a pot-gated pair: a bigger pot keeps the best one, else two.
func twoRows() behavior.Table {
	return behavior.Table{"table": {
		{Weight: 1, When: []behavior.When{between(pot, ptr(500), nil)}, Move: keepBest(1)},
		{Weight: 1, Move: keepBest(2)},
	}}
}

// TestPickReturnsTheMoveItCarries: the positive first. A picked row carries
// its move whole, parts and numbers as written.
func (s *MoveSuite) TestPickReturnsTheMoveItCarries() {
	out := s.pick(twoRows(), behavior.Facts{Numbers: map[string]int{pot: 100}}, behavior.Temper{})
	s.Require().NotNil(out.Answer.Move)
	s.Equal(&behavior.Move{Keep: &behavior.Keep{Best: 2}}, out.Answer.Move)
}

// TestAHandedNumberDecidesWhichMove: the same table, a bigger pot handed.
func (s *MoveSuite) TestAHandedNumberDecidesWhichMove() {
	big := s.pick(twoRows(), behavior.Facts{Numbers: map[string]int{pot: 900}}, behavior.Temper{})
	s.Require().Len(big.Candidates, 2)
	s.Equal(1, big.Answer.Move.Keep.Best)
	small := s.pick(twoRows(), behavior.Facts{Numbers: map[string]int{pot: 100}}, behavior.Temper{})
	s.Require().Len(small.Candidates, 1)
}

// TestItIsNeverGated: no fact about moving or striking holds it off.
func (s *MoveSuite) TestItIsNeverGated() {
	table := behavior.Table{"table": {{Weight: 1, Move: keepBest(1)}}}
	out := s.pick(table, behavior.Facts{}, behavior.Temper{})
	s.Require().Len(out.Candidates, 1)
	s.True(out.Rows[0].Affordable)
}

// TestATemperamentLoadsItAtOneHundred: a coward's profile says nothing about a
// game.
func (s *MoveSuite) TestATemperamentLoadsItAtOneHundred() {
	table := behavior.Table{"table": {{Weight: 3, Move: keepBest(1)}, {Weight: 1, Move: keepBest(2)}}}
	out := s.pick(table, behavior.Facts{}, behavior.Temper{Word: "coward", Profile: cowardProfile})
	for _, c := range out.Candidates {
		s.Equal(c.Weight*100, c.Loaded)
	}
}

// TestSeveralPartsAreOneWord: turn then keep on one row is one outcome word;
// a move beside another word is two.
func (s *MoveSuite) TestSeveralPartsAreOneWord() {
	build := func(row behavior.Answer) error {
		spec := compositionSpec("acts", "unused", 1)
		spec.Table["work"] = []behavior.Answer{row}
		_, err := behavior.NewComposer(&behavior.ComposerConfig{
			Instances: []behavior.InstanceSpec{spec}, Vocabulary: compositionVocabulary()})

		return err
	}
	both := &behavior.Move{Turn: "worst", Keep: &behavior.Keep{Faces: []int{3}}}
	s.NoError(build(behavior.Answer{Weight: 1, Move: both}))
	err := build(behavior.Answer{Weight: 1, Move: both, Hold: true})
	s.Require().Error(err)
	s.Contains(err.Error(), "needs one outcome word or a line, not 2 words")
}

// TestAGroupCarriesNoMove: a word, so refused on a group like the others.
func (s *MoveSuite) TestAGroupCarriesNoMove() {
	group := behavior.Answer{Weight: 1, Move: keepBest(1), Rows: []behavior.Answer{{Weight: 1, Hold: true}}}
	err := group.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadGroup)
	s.Contains(err.Error(), "`move`")
}

// TestAMoveInsideAGroupIsPicked: weights and nesting work for a move.
func (s *MoveSuite) TestAMoveInsideAGroupIsPicked() {
	table := behavior.Table{"table": {{Weight: 1, Rows: []behavior.Answer{{Weight: 1, Move: keepBest(3)}}}}}
	out := s.pick(table, behavior.Facts{}, behavior.Temper{})
	s.Equal(3, out.Answer.Move.Keep.Best)
	s.Equal([]int{0, 0}, out.Path)
}

// TestABadMoveIsRefusedByItsReason: each refusal on a fresh row, ErrBadMove,
// naming what is wrong. The good move is accepted first.
func (s *MoveSuite) TestABadMoveIsRefusedByItsReason() {
	good := behavior.Answer{Weight: 1, Move: &behavior.Move{Turn: "worst", Keep: &behavior.Keep{BestScores: 2}}}
	s.Require().NoError(good.Validate())
	watch := false
	s.Require().NoError((&behavior.Answer{Weight: 1, Move: &behavior.Move{Watch: &watch}}).Validate())

	for name, c := range map[string]struct {
		move *behavior.Move
		want string
	}{
		"empty":       {&behavior.Move{}, "says nothing"},
		"two rules":   {&behavior.Move{Keep: &behavior.Keep{Best: 1, BestScores: 1}}, "names 2 rules"},
		"no rule":     {&behavior.Move{Keep: &behavior.Keep{}}, "names 0 rules"},
		"negative":    {&behavior.Move{Keep: &behavior.Keep{Best: -1}}, "below 1"},
		"empty faces": {&behavior.Move{Keep: &behavior.Keep{Faces: []int{}}}, "names no face"},
	} {
		err := (&behavior.Answer{Weight: 1, Move: c.move}).Validate()
		s.Require().ErrorIs(err, behavior.ErrBadMove, name)
		s.Contains(err.Error(), c.want, name)
	}
}

// TestTheRecordReadsTheMove: the move rides the row's JSON and a row without
// it marshals as before.
func (s *MoveSuite) TestTheRecordReadsTheMove() {
	watch := true
	row := behavior.Answer{Weight: 1, Move: &behavior.Move{Turn: "worst", Watch: &watch, Keep: &behavior.Keep{Faces: []int{3, 1}}}}
	raw, err := json.Marshal(row)
	s.Require().NoError(err)
	var back behavior.Answer
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(row, back)

	plain, err := json.Marshal(behavior.Answer{Weight: 1, Hold: true})
	s.Require().NoError(err)
	s.NotContains(string(plain), "Move")
}

// TestAKeepSaysOnlyItsRule: a keep marshals the one rule it names, no zeros.
func (s *MoveSuite) TestAKeepSaysOnlyItsRule() {
	raw, err := json.Marshal(behavior.Answer{Weight: 1, Move: &behavior.Move{Keep: &behavior.Keep{Faces: []int{3}}}})
	s.Require().NoError(err)
	s.Contains(string(raw), `"Move":{"Keep":{"Faces":[3]}}`)
	best, err := json.Marshal(behavior.Keep{Best: 2})
	s.Require().NoError(err)
	s.JSONEq(`{"Best":2}`, string(best))
}
