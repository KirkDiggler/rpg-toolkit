// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// machinePendingProbe is the pending probe's name in the resume table.
const machinePendingProbe = "test.pending_probe"

func init() {
	resumers[machinePendingProbe] = func(h frozenHeader, in *ResumeInput) (Machine, error) {
		var state pendingProbeState
		if err := decodeState(h, &state); err != nil {
			return nil, err
		}
		return &pendingProbe{resumed: &state, answer: in.Answer}, nil
	}
}

// pendingProbeState is the probe frozen at a status's offer: its pending
// check and the courier.
type pendingProbeState struct {
	Test    *pendingTest   `json:"test"`
	Courier *frozenCourier `json:"courier"`
}

// pendingProbe is a statuses door that runs one check through the courier:
// it throws the d20, raises rolled at the roller, joins what comes back
// and settles. An offer pauses it; resumed, it carries the frozen courier
// on with the answer.
type pendingProbe struct {
	roller  string
	against int

	resumed *pendingProbeState
	answer  Answer

	test    *pendingTest
	courier *courier
}

func (p *pendingProbe) Start(ctx context.Context, cast *Participants) (Step, error) {
	c := cast.courier
	p.courier = c
	if p.resumed != nil {
		p.test = p.resumed.Test
		joined, err := c.resume(ctx, p.resumed.Courier, p.answer)
		if err != nil {
			return p.paused(c, err)
		}
		return p.settle(ctx, joined)
	}
	p.test = newPendingTest(status.RollCheck, p.roller, p.against)
	src := dnd5eEvents.RollSource{Ref: status.RefOf("probe"), Name: "probe", SourceID: p.roller}
	if err := c.rollTest(ctx, p.test, src, src, 0); err != nil {
		return nil, err
	}
	rolled, err := statusRolledEvent(status.RollCheck, generic.Event{}, p.test.Die.Face)
	if err != nil {
		return nil, err
	}
	h, err := c.hear(ctx, courierEvent{Holder: p.roller, Event: rolled})
	if err != nil {
		return p.paused(c, err)
	}
	return p.settle(ctx, h.Answers)
}

// settle joins what came back after the die and finishes.
func (p *pendingProbe) settle(ctx context.Context, joined []sourced) (Step, error) {
	if err := p.test.join(joined, phaseAfterDie); err != nil {
		return nil, err
	}
	if err := p.courier.settleTest(ctx, p.test); err != nil {
		return nil, err
	}
	return Done{Outcome: captureOutcome{}}, nil
}

// paused freezes the probe when err is the courier stopping for an offer.
func (p *pendingProbe) paused(c *courier, err error) (Step, error) {
	var stop *courierPaused
	if !errors.As(err, &stop) {
		return nil, err
	}
	f, err := c.freeze(stop)
	if err != nil {
		return nil, err
	}
	frozen, err := writeFrozen(machinePendingProbe, PauseStatusOffer, pendingProbeState{Test: p.test, Courier: f})
	if err != nil {
		return nil, err
	}
	return Pause{Kind: PauseStatusOffer, Ask: askAt(stop.ask, p.test), Cost: stop.cost, Frozen: frozen}, nil
}

// pauseSite is the site the frozen pause is tested with, beside the
// rulebook, whose guided holds one d4, offered on a check's die and spent
// on a yes.
//
//	seer    offers a free look, then asks a d20 for "peek"
//	purse   loses a coin on every check, then offers for free
func pauseSite(extra string) string {
	return `{
  "seer": {"again": "replace", "effects": [
    {"on": ["rolled"], "do": [{"kind": "offer", "to": "holder", "for": "look"}, {"kind": "roll", "to": "holder", "against": 10, "for": "peek"}]},
    {"on": ["roll_result"], "when": [{"for": ["peek"]}], "do": [{"kind": "show", "words": "peeked"}]}]},
  "purse": {"again": "replace", "resources": {"coins": {"max": 3, "start": 3}}, "effects": [
    {"on": ["rolled"], "drain": {"coins": 1}, "do": [{"kind": "offer", "to": "holder", "for": "spend"}]}]},
  "mark": {"again": "stack"}` + extra + `
}`
}

type CourierPauseTestSuite struct {
	suite.Suite
	courier *CourierTestSuite
}

func TestCourierPauseSuite(t *testing.T) {
	suite.Run(t, new(CourierPauseTestSuite))
}

func (s *CourierPauseTestSuite) SetupTest() {
	s.courier = &CourierTestSuite{}
	s.courier.SetT(s.T())
	s.courier.SetupTest()
	s.courier.game = s.courier.gameOf(pauseSite(""))
}

// roll runs the probe's check for the hero against against.
func (s *CourierPauseTestSuite) roll(against int, roller dice.Roller, held ...status.Data) (*Output, *pendingProbe, error) {
	probe := &pendingProbe{roller: heroID, against: against}
	out, err := s.courier.resolveWith(probe, roller, s.courier.member(heroID, held...))
	return out, probe, err
}

// resume answers out's pause and runs the resumed probe over held, the
// hero's statuses as the host stored them.
func (s *CourierPauseTestSuite) resume(out *Output, a Answer, roller dice.Roller, held ...status.Data) (*Output, *pendingProbe, error) {
	s.Require().NotNil(out.Posed, "the call paused")
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: a, Roller: roller})
	s.Require().NoError(err)
	probe := m.(*pendingProbe)
	out, err = s.courier.resolveWith(probe, roller, s.courier.member(heroID, held...))
	return out, probe, err
}

func (s *CourierPauseTestSuite) TestARolledOfferPausesAndTheBonusJoinsTheRoll() {
	guided := status.Data{ID: "guided"}
	out, _, err := s.roll(15, &sequenceRoller{singles: []int{13}}, guided)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Equal(PauseStatusOffer, out.Posed.Kind)
	s.Equal(13, out.Posed.Ask.Roll)
	s.Equal(13, out.Posed.Ask.Total)
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(status.RefOf("guided").String(), out.Posed.Ask.Offer.Ref.String())
	s.Nil(out.Posed.Cost, "nothing of the turn is asked")

	out, probe, err := s.resume(out, Take(""), &sequenceRoller{singles: []int{3}, pair: []int{3}}, guided)
	s.Require().NoError(err)
	s.Nil(out.Posed)
	s.Equal(16, probe.test.Die.Total)
	s.True(probe.test.passed())
	s.Empty(probe.courier.heldBy(heroID), "the die is spent")
	s.Equal([][3]string{{heroID, status.RefOf("guided").String(), "emptied"}}, endedReasons(out))
}

func (s *CourierPauseTestSuite) TestDecliningCostsNothing() {
	guided := status.Data{ID: "guided"}
	out, _, err := s.roll(15, &sequenceRoller{singles: []int{13}}, guided)
	s.Require().NoError(err)

	out, probe, err := s.resume(out, Decline(), &sequenceRoller{}, guided)
	s.Require().NoError(err)
	s.Equal(13, probe.test.Die.Total)
	s.False(probe.test.passed())
	held := probe.courier.heldBy(heroID)
	s.Require().Len(held, 1)
	s.Equal(1, held[0].Resources["die"].Have)
	s.Empty(out.Ended)
}

func (s *CourierPauseTestSuite) TestTheFrozenStackCarriesTheRemainingSteps() {
	seer := status.Data{ID: "seer"}
	out, _, err := s.roll(10, &sequenceRoller{singles: []int{13}}, seer)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Empty(words(out), "the roll waits behind the offer")

	out, _, err = s.resume(out, Decline(), &sequenceRoller{singles: []int{12}}, seer)
	s.Require().NoError(err)
	s.Equal([]string{"peeked"}, words(out), "the roll after the offer is made on the resume")
}

func (s *CourierPauseTestSuite) TestTheStepBudgetSpansAResume() {
	marks := func(n int) string {
		return strings.TrimSuffix(strings.Repeat(`{"kind": "apply", "status": "mark", "to": "holder"},`, n), ",")
	}
	s.courier.game = s.courier.gameOf(pauseSite(fmt.Sprintf(`,
  "busy": {"again": "replace", "effects": [
    {"on": ["rolled"], "do": [%s, {"kind": "offer", "to": "holder", "for": "busy"}, %s]}]}`, marks(59), marks(41))))
	busy := status.Data{ID: "busy"}
	out, _, err := s.roll(10, &sequenceRoller{singles: []int{13}}, busy)
	s.Require().NoError(err, "60 steps fit")
	s.Require().NotNil(out.Posed)

	_, _, err = s.resume(out, Decline(), &sequenceRoller{}, busy)
	s.Require().ErrorIs(err, ErrStepLimit)
	s.ErrorContains(err, "step 101")
}

func (s *CourierPauseTestSuite) TestAPausedCallWritesBackWhatWasPaid() {
	out, _, err := s.roll(10, &sequenceRoller{singles: []int{13}}, status.Data{ID: "purse", Have: map[string]int{"coins": 3}})
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	saved := statusesOf(out, heroID)
	s.Require().Len(saved, 1, "the paused call hands the drained purse back")
	s.Equal(2, saved[0].Have["coins"])
}

func (s *CourierPauseTestSuite) TestAStaleVersionIsRefused() {
	out, _, err := s.roll(15, &sequenceRoller{singles: []int{13}}, status.Data{ID: "guided"})
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	stale := *out.Posed
	stale.Frozen = []byte(strings.Replace(string(stale.Frozen), `"v":9,`, `"v":8,`, 1))

	_, err = Resume(&ResumeInput{Pause: stale, Answer: Take(""), Roller: &sequenceRoller{}})
	s.Require().ErrorIs(err, ErrStalePause)
}

// yesChooser takes every offer at once.
type yesChooser struct{ asked []Ask }

func (y *yesChooser) Choose(_ context.Context, ask Ask) (Answer, bool) {
	y.asked = append(y.asked, ask)
	return Take(""), true
}

func (s *CourierPauseTestSuite) TestADoorsChooserAnswersWithoutAPause() {
	guided := status.Data{ID: "guided"}
	chooser := &yesChooser{}
	probe := &pendingProbe{roller: heroID, against: 15}
	c := &chooserProbe{pendingProbe: probe, chooser: chooser}
	out, err := s.courier.resolveWith(c, &sequenceRoller{singles: []int{13, 3}, pair: []int{3}}, s.courier.member(heroID, guided))
	s.Require().NoError(err)
	s.Nil(out.Posed)
	s.Require().Len(chooser.asked, 1)
	s.Equal(13, chooser.asked[0].Roll)
	s.Equal(16, probe.test.Die.Total)
	s.Empty(statusesOf(out, heroID))
}

// TestAnOfferStatesItsDie: the ask names the die a yes adds, as the
// status holds it: Guidance's 1d4, a bard's die as it was given, both on
// the pause a seat answers and on the ask a door's chooser answers.
func (s *CourierPauseTestSuite) TestAnOfferStatesItsDie() {
	out, _, err := s.roll(15, &sequenceRoller{singles: []int{13}}, status.Data{ID: "guided"})
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Equal("1d4", out.Posed.Ask.Offer.Die, "the posed offer states Guidance's die")

	for name, held := range map[string]status.Data{
		"guidance":    {ID: "guided"},
		"inspiration": {ID: "inspired", With: map[string]any{"die": "1d8", status.GiverHole: allyID}},
	} {
		s.Run(name, func() {
			chooser := &yesChooser{}
			probe := &pendingProbe{roller: heroID, against: 15}
			c := &chooserProbe{pendingProbe: probe, chooser: chooser}
			_, err := s.courier.resolveWith(c, &sequenceRoller{singles: []int{13, 3}, pair: []int{3}},
				s.courier.member(heroID, held), s.courier.member(allyID))
			s.Require().NoError(err)
			s.Require().Len(chooser.asked, 1)
			want := map[string]string{"guidance": "1d4", "inspiration": "1d8"}[name]
			s.Equal(want, chooser.asked[0].Offer.Die)
		})
	}
}

func (s *CourierPauseTestSuite) TestATurnCostIsPricedThroughTheEconomy() {
	cost := offerCost(heroID, map[string]int{status.CostReaction: 1, status.CostMovement: 5}, nil)
	s.Require().NotNil(cost)
	s.Equal(heroID, cost.PayerID)
	s.Equal(1, cost.Profile.Slots[coreCombat.ActionReaction])
	s.Equal(5, cost.Profile.Capacity[combat.CapacityMovement])
	s.Nil(offerCost(heroID, nil, nil), "nothing of the turn and no pool is no cost")
}

func (s *CourierPauseTestSuite) TestATurnCostThatCannotBePaidAsksNobody() {
	s.courier.game = s.courier.gameOf(pauseSite(`,
  "ready": {"again": "replace", "effects": [
    {"on": ["rolled"], "do": [{"kind": "offer", "to": "holder", "for": "ready", "costs": {"turn": {"reaction": 1}}}]}]}`))
	out, _, err := s.roll(10, &sequenceRoller{singles: []int{13}}, status.Data{ID: "ready"})
	s.Require().NoError(err)
	s.Nil(out.Posed, "out of a turn the hero has no reaction to spend, so nobody is asked")
}

// TestATurnedHolderIsNotAskedToShield: a Shield-shaped offer (a reaction
// spent when its holder is attacked; the Shield spell itself is not
// castable as a reaction at this pin) is asked of a hero with a reaction
// left, and not asked once she holds turned, which takes reacting away.
// Catches: a reaction offer priced only off the sheet's slot.
func (s *CourierPauseTestSuite) TestATurnedHolderIsNotAskedToShield() {
	s.courier.game = s.courier.gameOf(pauseSite(`,
  "shield": {"again": "replace", "effects": [
    {"on": ["rolled"], "do": [{"kind": "offer", "to": "holder", "for": "shield", "label": "Shield", "says": "Use Shield?", "costs": {"turn": {"reaction": 1}}}]}]}`))
	run := func(held ...status.Data) *Output {
		hero := s.courier.member(heroID, held...)
		hero.Character.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ReactionsRemaining: 1}
		out, err := s.courier.resolveWith(&pendingProbe{roller: heroID, against: 15}, &sequenceRoller{singles: []int{13}}, hero)
		s.Require().NoError(err)
		return out
	}
	shield := status.Data{ID: "shield"}
	s.NotNil(run(shield).Posed, "with a reaction left she is asked")
	s.Nil(run(shield, turnedBy(allyID)).Posed, "turned, she is not")
}

// chooserProbe is the pending probe with a chooser set on its courier.
type chooserProbe struct {
	*pendingProbe
	chooser StatusChooser
}

func (p *chooserProbe) Start(ctx context.Context, cast *Participants) (Step, error) {
	cast.courier.chooser = p.chooser
	return p.pendingProbe.Start(ctx, cast)
}
