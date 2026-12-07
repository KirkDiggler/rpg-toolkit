// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package behavior_test

import (
	"bytes"
	"context"
	"encoding/json"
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
