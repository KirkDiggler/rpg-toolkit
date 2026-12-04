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

// PlaySuite is the `play` word (rpg-project#1560): a row that names a way of
// playing. The module carries the word and reads none of it, and gates nothing.
type PlaySuite struct {
	suite.Suite
}

func TestPlaySuite(t *testing.T) { suite.Run(t, new(PlaySuite)) }

func (s *PlaySuite) pick(table behavior.Table, face int, temper behavior.Temper) *behavior.PickOutput {
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: "table", Table: table, Temper: temper, Die: &facedDie{face: face}})
	s.Require().NoError(err)
	s.Require().NotNil(out)

	return out
}

// threeToOne is a table of two ways, weighted 3 and 1.
func threeToOne() behavior.Table {
	return behavior.Table{"table": {
		{Weight: 3, Play: "best-two"},
		{Weight: 1, Play: "careful"},
	}}
}

// TestPickReturnsThePlayWord: the die decides between the two, and the picked
// row carries its word. The die is over the loaded weights, 300 and 100.
func (s *PlaySuite) TestPickReturnsThePlayWord() {
	for face, want := range map[int]string{1: "best-two", 300: "best-two", 301: "careful", 400: "careful"} {
		out := s.pick(threeToOne(), face, behavior.Temper{})
		s.Equal(want, out.Answer.Play, "face %d", face)
	}
}

// TestItIsNeverGated: no fact about moving, striking or paying holds it off.
func (s *PlaySuite) TestItIsNeverGated() {
	out := s.pick(threeToOne(), 1, behavior.Temper{})
	s.Require().Len(out.Candidates, 2)
	s.True(out.Rows[0].Affordable)
	s.True(out.Rows[1].Affordable)
}

// TestItsOwnWhenStillGatesIt: a row's own condition still decides whether it is
// a candidate.
func (s *PlaySuite) TestItsOwnWhenStillGatesIt() {
	table := behavior.Table{"table": {
		{Weight: 1, When: []behavior.When{{Enemy: behavior.EnemyReach}}, Play: "careful"},
		{Weight: 1, Play: "best-two"},
	}}
	out := s.pick(table, 1, behavior.Temper{})
	s.Len(out.Candidates, 1)
	s.Equal("best-two", out.Answer.Play)
}

// TestAGroupOfWaysPicksAWay: weights and nesting work for a way as for any word.
func (s *PlaySuite) TestAGroupOfWaysPicksAWay() {
	table := behavior.Table{"table": {
		{Weight: 1, Rows: []behavior.Answer{{Weight: 1, Play: "reckless"}}},
		{Weight: 1, Play: "careful"},
	}}
	out := s.pick(table, 1, behavior.Temper{})
	s.Equal("reckless", out.Answer.Play)
	s.Equal([]int{0, 0}, out.Path)
}

// TestATemperamentSaysNothingAboutIt: a non-zero profile loads it at 100.
func (s *PlaySuite) TestATemperamentSaysNothingAboutIt() {
	out := s.pick(threeToOne(), 1, behavior.Temper{Word: "coward", Profile: cowardProfile})
	s.Require().Len(out.Candidates, 2)
	for _, c := range out.Candidates {
		s.Equal(c.Weight*100, c.Loaded, "loaded at 100 percent")
	}
}

// TestAGroupCarriesNoPlay: a word, so refused on a group like the others.
func (s *PlaySuite) TestAGroupCarriesNoPlay() {
	group := behavior.Answer{Weight: 1, Play: "careful", Rows: []behavior.Answer{{Weight: 1, Hold: true}}}
	err := group.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadGroup)
	s.Contains(err.Error(), "`play`")
}

// TestACompositionRowHoldsOneWord goes through NewComposer, which checks every
// table row.
func (s *PlaySuite) TestACompositionRowHoldsOneWord() {
	build := func(row behavior.Answer) error {
		spec := compositionSpec("acts", "unused", 1)
		spec.Table["work"] = []behavior.Answer{row}
		config := behavior.ComposerConfig{Instances: []behavior.InstanceSpec{spec}, Vocabulary: compositionVocabulary()}
		_, err := behavior.NewComposer(&config)

		return err
	}
	err := build(behavior.Answer{Weight: 1, Play: "careful", Hold: true})
	s.Require().Error(err)
	s.Contains(err.Error(), "needs one outcome word or a line, not 2 words")
	s.NoError(build(behavior.Answer{Weight: 1, Play: "careful"}))
}

// TestTheRecordReadsPlay: the word rides the row's JSON, and a row without it
// marshals as before.
func (s *PlaySuite) TestTheRecordReadsPlay() {
	row := behavior.Answer{Weight: 1, Play: "careful"}
	raw, err := json.Marshal(row)
	s.Require().NoError(err)
	s.Contains(string(raw), `"Play":"careful"`)
	var back behavior.Answer
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(row, back)

	plain, err := json.Marshal(behavior.Answer{Weight: 1, Hold: true})
	s.Require().NoError(err)
	s.NotContains(string(plain), "Play")

	pick, err := json.Marshal(s.pick(threeToOne(), 301, behavior.Temper{}))
	s.Require().NoError(err)
	s.Contains(string(pick), `"Play":"careful"`)
}
