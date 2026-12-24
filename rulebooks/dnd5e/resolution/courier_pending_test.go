// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type CourierPendingTestSuite struct {
	suite.Suite
}

func TestCourierPendingSuite(t *testing.T) {
	suite.Run(t, new(CourierPendingTestSuite))
}

// by is do as said by holder's status.
func by(holder, name string, do status.Do) sourced {
	return sourced{Holder: holder, Status: name, Do: do}
}

func (s *CourierPendingTestSuite) blow() *pendingBlow {
	return &pendingBlow{Components: []dnd5eEvents.DamageComponent{{}, {}}}
}

func (s *CourierPendingTestSuite) TestTheDealersDamageTakesBonusesAndRerolls() {
	b := s.blow()
	s.Require().NoError(b.join([]sourced{
		by(heroID, "rage", status.Bonus{Amount: 2}),
		by(heroID, "great weapon fighting", status.Reroll{Below: 2}),
	}, phaseDamage))
	s.Equal([]sourcedBonus{{Source: heldSource{Holder: heroID, Status: "rage"}, Bonus: status.Bonus{Amount: 2}}}, b.Bonuses)
	s.Equal([]sourcedReroll{{Source: heldSource{Holder: heroID, Status: "great weapon fighting"}, Reroll: status.Reroll{Below: 2}}}, b.Rerolls)
}

func (s *CourierPendingTestSuite) TestTheLowestLeaveAtWinsAndTheFirstStop() {
	b := s.blow()
	s.Require().NoError(b.join([]sourced{
		by(heroID, "relentless", status.LeaveAt{HP: 5}),
		by(heroID, "half-orc", status.LeaveAt{HP: 1}),
		by(heroID, "warded", status.Stop{}),
		by(heroID, "other ward", status.Stop{}),
	}, phaseDroppedToZero))
	s.Equal(&leaveAt{HP: 1, By: heldSource{Holder: heroID, Status: "half-orc"}}, b.LeaveAt)
	s.Equal(&heldSource{Holder: heroID, Status: "warded"}, b.Stopped)
}

func (s *CourierPendingTestSuite) TestAnAnswerOutOfPlaceJoinsNothing() {
	b := s.blow()
	err := b.join([]sourced{by(heroID, "rage", status.Bonus{Amount: 2}), by(heroID, "warded", status.Stop{})}, phaseDamage)
	s.Require().ErrorIs(err, ErrAnswerOutOfPlace)
	s.ErrorContains(err, "warded")
	s.Empty(b.Bonuses, "nothing joined")
}

func (s *CourierPendingTestSuite) TestTheTargetsTakingsArePerComponent() {
	b := s.blow()
	s.Require().NoError(b.joinTaken(1, []sourced{by(heroID, "fire elemental", status.Immunity{})}))
	s.Equal([]sourcedTaking{{Source: heldSource{Holder: heroID, Status: "fire elemental"}, Component: 1, Kind: "immunity"}}, b.Takings)
	s.Require().ErrorIs(b.joinTaken(2, nil), ErrBadStep)
	s.Require().ErrorIs(b.joinTaken(0, []sourced{by(heroID, "rage", status.Bonus{Amount: 2})}), ErrAnswerOutOfPlace)
}

func (s *CourierPendingTestSuite) TestATestTakesModeBeforeTheDieAndBonusAfter() {
	t := newPendingTest(status.RollCheck, heroID, 10)
	s.Require().NoError(t.join([]sourced{by(heroID, "helped", status.Mode{Toward: status.ModeAdvantage})}, phaseBeforeDie))
	s.Equal(status.ModeAdvantage, t.mode())
	s.Require().ErrorIs(t.join([]sourced{by(heroID, "warded", status.LeaveAt{HP: 1})}, phaseAfterDie), ErrAnswerOutOfPlace)
}

// carryProbe carries steps for the hero's "seer" outside any hearing.
type carryProbe struct {
	steps []status.Do
	got   []sourced
}

func (p *carryProbe) doorShape() doorShape { return shapeStatuses }

func (p *carryProbe) Start(ctx context.Context, cast *Participants) (Step, error) {
	got, err := cast.courier.carry(ctx, heldSource{Holder: heroID, Status: "asker"}, p.steps, nil)
	if err != nil {
		return nil, err
	}
	p.got = got
	return Done{Outcome: captureOutcome{}}, nil
}

func (s *CourierPendingTestSuite) TestCarryBringsBackWhatTheResultsAnswer() {
	scene := &CourierTestSuite{}
	scene.SetT(s.T())
	scene.SetupTest()
	probe := &carryProbe{steps: []status.Do{status.AskSave{To: "holder", Ability: "con", DC: 1, For: "x"}}}
	out, err := scene.resolveWith(probe, &sequenceRoller{singles: []int{10}}, scene.member(heroID, status.Data{ID: "asker"}))
	s.Require().NoError(err)
	s.Equal([]string{"asker heard"}, words(out), "the save's result fired back at the asker")
}

func (s *CourierPendingTestSuite) TestABystandersModeJoinsTheAttackersRoll() {
	t := newPendingTest(status.RollAttack, heroID, 12)
	s.Require().NoError(t.join([]sourced{by(allyID, "protection", status.Mode{Toward: status.ModeDisadvantage})}, phaseBeforeDie))
	s.Equal([]heldSource{{Holder: allyID, Status: "protection"}}, t.Imposed, "the bystander is named as the source")
	s.Equal(status.ModeDisadvantage, t.mode())
}
