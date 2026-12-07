// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package behavior_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// HostSuite is the host row: a sender's answer carried whole and never read.
// Every payload here is a neutral fixture; the module reads none of it.
type HostSuite struct {
	suite.Suite
}

func TestHostSuite(t *testing.T) { suite.Run(t, new(HostSuite)) }

// fixedJudge answers the same for every host row and counts being asked.
type fixedJudge struct {
	open  bool
	kinds map[string]string // by Host bytes
	asked int
}

func (j *fixedJudge) Open(_ *behavior.Answer, _ behavior.Facts) bool {
	j.asked++
	return j.open
}

func (j *fixedJudge) Kind(row *behavior.Answer) string { return j.kinds[string(row.Host)] }

// hostBytes is the payload no module here may reorder or tidy.
var hostBytes = json.RawMessage(`{"b":1,"a":[2]}`)

func (s *HostSuite) pick(table behavior.Table, in behavior.PickInput) (*behavior.PickOutput, error) {
	in.Key, in.Table = "table", table
	if in.Die == nil {
		in.Die = &facedDie{face: 1}
	}

	return behavior.Pick(context.Background(), &in)
}

func (s *HostSuite) TestAHostRowIsPickedAndCarriedUnread() {
	table := behavior.Table{"table": {{Weight: 1, Host: hostBytes}}}
	out, err := s.pick(table, behavior.PickInput{})
	s.Require().NoError(err)
	s.Require().Len(out.Candidates, 1)
	s.True(bytes.Equal(hostBytes, out.Answer.Host), "got %s", out.Answer.Host)
}

func (s *HostSuite) TestAHostRowIsAbsentWhenTheJudgeSaysClosed() {
	table := behavior.Table{"table": {{Weight: 1, Host: hostBytes}}}

	open := &fixedJudge{open: true}
	out, err := s.pick(table, behavior.PickInput{Judge: open})
	s.Require().NoError(err)
	s.Require().Len(out.Candidates, 1, "positive first: an open row is a candidate")
	s.Equal(1, open.asked)

	closed := &fixedJudge{}
	_, err = s.pick(table, behavior.PickInput{Judge: closed})
	s.Require().ErrorIs(err, behavior.ErrSilent)
	s.Equal(1, closed.asked)

	verdict, err := s.pickVerdict(table, closed)
	s.Require().NoError(err)
	s.Require().Len(verdict, 1)
	s.False(verdict[0].Affordable, "the verdict row says ineligible")
	s.True(verdict[0].Held)
	s.Zero(verdict[0].Loaded)
}

// pickVerdict reads the verdict rows of a pick that has nothing to land on:
// a `time` key answers a hold that carries them.
func (s *HostSuite) pickVerdict(table behavior.Table, j behavior.RowJudge) ([]behavior.RowVerdict, error) {
	out, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: behavior.KeyTime, Table: behavior.Table{behavior.KeyTime: table["table"]},
		Die: &facedDie{face: 1}, Judge: j,
	})
	if err != nil {
		return nil, err
	}

	return out.Rows, nil
}

func (s *HostSuite) TestAHostRowLoadsByTheKindTheJudgeNames() {
	temper := behavior.Temper{Word: "t", Profile: behavior.TemperProfile{
		Attack: 200, Toward: 100, Away: 100, Flee: 100, Hold: 100,
	}}
	one, two := json.RawMessage(`{"n":1}`), json.RawMessage(`{"n":2}`)
	table := behavior.Table{"table": {{Weight: 1, Host: one}, {Weight: 1, Host: two}}}
	judge := &fixedJudge{open: true, kinds: map[string]string{string(one): "attack", string(two): ""}}

	out, err := s.pick(table, behavior.PickInput{Temper: temper, Judge: judge})
	s.Require().NoError(err)
	s.Equal(300, out.Of)

	out, err = s.pick(table, behavior.PickInput{Temper: temper})
	s.Require().NoError(err)
	s.Equal(200, out.Of, "no judge: both load at 100")
}

func (s *HostSuite) TestATypedRowIgnoresTheJudge() {
	table := behavior.Table{"table": {{Weight: 1, Attack: &behavior.Selector{Word: "enemy"}}}}
	facts := behavior.Facts{CanAttack: true, FoesInReach: []core.EntityID{"foe"}, EnemyInReach: true}
	closed := &fixedJudge{}
	out, err := s.pick(table, behavior.PickInput{Facts: facts, Judge: closed})
	s.Require().NoError(err)
	s.Require().Len(out.Candidates, 1)
	s.Zero(closed.asked, "a typed row never asks the judge")
}

func (s *HostSuite) TestHostMustBeJSON() {
	neutral := behavior.Answer{Weight: 1, Host: json.RawMessage(`{"b":1,"a":[2]}`)}
	s.Require().NoError(neutral.Validate(), "positive first: a JSON object passes")

	for name, host := range map[string]json.RawMessage{
		"not json": json.RawMessage(`{`),
		"null":     json.RawMessage(`null`),
	} {
		row := behavior.Answer{Weight: 1, Host: host}
		err := row.Validate()
		s.Require().ErrorIs(err, behavior.ErrBadHost, name)
		s.Contains(err.Error(), "`host`", name)
	}

	group := behavior.Answer{Weight: 1, Host: hostBytes, Rows: []behavior.Answer{{Weight: 1, Hold: true}}}
	err := group.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadHost)
	s.Contains(err.Error(), "a group carries `host`")
}

func (s *HostSuite) TestAHostRowMarshalsOnlyWhenItCarriesOne() {
	plain, err := json.Marshal(behavior.Answer{Weight: 1, Hold: true})
	s.Require().NoError(err)
	s.NotContains(string(plain), "Host")

	carried, err := json.Marshal(behavior.Answer{Weight: 1, Host: hostBytes})
	s.Require().NoError(err)
	s.Contains(string(carried), `"Host":{"b":1,"a":[2]}`)
}

// byBytes is a judge that closes the host rows named by their bytes, and
// counts every question it is asked.
type byBytes struct {
	closed map[string]bool
	kinds  map[string]string
	asked  int
}

func (j *byBytes) Open(row *behavior.Answer, _ behavior.Facts) bool {
	j.asked++
	return !j.closed[string(row.Host)]
}

func (j *byBytes) Kind(row *behavior.Answer) string { return j.kinds[string(row.Host)] }

// TestTheJudgeIsAskedOnlyAboutRowsWhoseWhenHolds: a sender is never shown a
// row it could not have been picked.
func (s *HostSuite) TestTheJudgeIsAskedOnlyAboutRowsWhoseWhenHolds() {
	row := behavior.Answer{Weight: 1, Host: hostBytes, When: []behavior.When{between(pot, ptr(500), nil)}}
	table := behavior.Table{"table": {row}}

	holds := &byBytes{}
	out, err := s.pick(table, behavior.PickInput{Judge: holds, Facts: behavior.Facts{Numbers: map[string]int{pot: 900}}})
	s.Require().NoError(err)
	s.Require().Len(out.Candidates, 1, "positive first: its when holds")
	s.Equal(1, holds.asked)

	fails := &byBytes{}
	_, err = s.pick(table, behavior.PickInput{Judge: fails, Facts: behavior.Facts{Numbers: map[string]int{pot: 100}}})
	s.Require().ErrorIs(err, behavior.ErrSilent)
	s.Zero(fails.asked, "a row whose when fails never reaches the judge")

	verdict, err := s.pickVerdict(table, fails)
	s.Require().NoError(err)
	s.Require().Len(verdict, 1)
	s.False(verdict[0].Held)
	s.True(verdict[0].Affordable, "out by its condition, as a typed row's verdict reads; nothing asked the sender")
	s.Zero(fails.asked)
}

// TestTheJudgeIsAskedInsideGroups: a group whose only rows are closed host
// rows is closed, and is left out of the loaded total.
func (s *HostSuite) TestTheJudgeIsAskedInsideGroups() {
	inner, outer := json.RawMessage(`{"n":1}`), json.RawMessage(`{"n":2}`)
	table := behavior.Table{"table": {
		{Weight: 1, Rows: []behavior.Answer{{Weight: 1, Host: inner}}},
		{Weight: 1, Host: outer},
	}}

	open := &byBytes{}
	out, err := s.pick(table, behavior.PickInput{Judge: open})
	s.Require().NoError(err)
	s.Require().Len(out.Candidates, 2, "positive first: the group is a candidate")
	s.Equal(200, out.Of)

	shut := &byBytes{closed: map[string]bool{string(inner): true}}
	out, err = s.pick(table, behavior.PickInput{Judge: shut})
	s.Require().NoError(err)
	s.Require().Len(out.Candidates, 1)
	s.Equal(100, out.Of, "the closed group is not counted")
	s.Equal(1, out.Entry)
}

// TestAKindOutsideTheWordsLoadsAtOneHundred: a word the module does not know
// is no disposition, so it loads as nothing does.
func (s *HostSuite) TestAKindOutsideTheWordsLoadsAtOneHundred() {
	temper := behavior.Temper{Word: "t", Profile: behavior.TemperProfile{
		Attack: 200, Toward: 300, Away: 400, Flee: 500, Hold: 600,
	}}
	table := behavior.Table{"table": {{Weight: 1, Host: hostBytes}}}
	judge := &byBytes{kinds: map[string]string{string(hostBytes): "no-such-word"}}
	out, err := s.pick(table, behavior.PickInput{Temper: temper, Judge: judge})
	s.Require().NoError(err)
	s.Equal(100, out.Of)
}

func (s *HostSuite) TestHostMustBeOneStrictJSONValue() {
	row := behavior.Answer{Weight: 1, Host: json.RawMessage(`{"a":1,"a":2}`)}
	err := row.Validate()
	s.Require().ErrorIs(err, behavior.ErrBadHost, "a repeated member name")
	s.Contains(err.Error(), "not one valid JSON value")

	config := compositionConfig(hostSpecWith(row))
	_, err = behavior.NewComposer(&config)
	s.Require().ErrorIs(err, behavior.ErrBadComposition)
	s.Require().ErrorIs(err, behavior.ErrBadHost, "refused by Validate's sentence, not a raw decoder error")
}

// TestAHostRowWithATypedWordIsTwoWords: Validate leaves the one-word rule to
// the composition (as it does for every pair of words); NewComposer refuses.
func (s *HostSuite) TestAHostRowWithATypedWordIsTwoWords() {
	row := behavior.Answer{Weight: 1, Host: hostBytes, Hold: true}
	s.Require().NoError(row.Validate(), "Validate does not count outcome words")

	config := compositionConfig(hostSpecWith(row))
	_, err := behavior.NewComposer(&config)
	s.Require().ErrorIs(err, behavior.ErrBadComposition)
	s.Contains(err.Error(), "needs one outcome word or a line, not 2 words")

	plain := behavior.Answer{Weight: 1, Host: hostBytes}
	config = compositionConfig(hostSpecWith(plain))
	_, err = behavior.NewComposer(&config)
	s.Require().NoError(err, "positive first: a host row alone composes")
}

// countingDie counts every roll asked, refused or not.
type countingDie struct{ asked int }

func (d *countingDie) Roll(context.Context, int) (int, error) {
	d.asked++
	return 0, errors.New("no roll expected")
}
