// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

type ResultSuite struct{ suite.Suite }

func TestResultSuite(t *testing.T) { suite.Run(t, new(ResultSuite)) }

// threes rolls every die as a three, which scores 0 in Lady's Favor and which
// a guard keeps whole: every seat finishes at total 0 and the hand is a tie.
type threes struct{}

func (threes) RollN(_ context.Context, count, _ int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = 3
	}
	return out, nil
}

func keepAll() []int { return []int{0, 1, 2, 3, 4} }

// playTied deals with ana as dealer (wallets 100) and has ana roll and keep five
// threes, so a hand of ties settles. It returns the data and every step.
func (s *ResultSuite) playTied(data tableplay.SittingData) (tableplay.SittingData, []tableplay.Step) {
	var steps []tableplay.Step
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	steps = append(steps, dealt.Steps...)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: dealt.Data, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	steps = append(steps, rolled.Steps...)
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: threes{}})
	s.Require().NoError(err)
	steps = append(steps, kept.Steps...)
	return kept.Data, steps
}

func (s *ResultSuite) TestASettledHandLeavesItsResult() {
	data, _ := dealtAna(s.T())
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil})})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: newRoller(s.T())})
	s.Require().NoError(err)

	want := tableplay.HandResult{
		Hand: 1,
		Pot:  60,
		Seats: []tableplay.ResultSeat{
			{Member: "guard-a", Kept: []int{3, 3, 1, 3, 2}, Done: true, Total: 3},
			{Member: "guard-b", Kept: []int{2, 3, 1, 5, 4}, Done: true, Total: 12},
			{Member: "ana", Kept: []int{3, 3, 3, 1, 1}, Done: true, Total: 2},
		},
		Winners: []string{"ana"},
		Paid:    []tableplay.Payment{{Member: "ana", Amount: 60}},
	}
	s.Equal([]tableplay.HandResult{want}, kept.Data.Results)

	closing := map[tableplay.StepKind]bool{tableplay.StepPaid: true, tableplay.StepSettled: true, tableplay.StepButton: true}
	seen := 0
	for _, st := range kept.Steps {
		s.Nil(st.View.Past, st.Kind)
		if closing[st.Kind] {
			seen++
			s.Require().NotNil(st.View.Last, st.Kind)
			s.Equal(want, *st.View.Last, st.Kind)
		}
	}
	s.Equal(3, seen)
	s.Nil(kept.Steps[0].View.Last, "kept is still inside the hand")
}

func (s *ResultSuite) TestATieListsEveryWinnerAndTheCarry() {
	// a pot of 3 stakes and a coin left from before: 61. The coin is left by an
	// earlier hand: a fine of one coin into its pot makes 61 for three winners.
	data := newTable(s.T(), messHall(), "ana")
	data = s.leaveACoin(data)
	data, _ = s.playTied(data)

	s.Require().Len(data.Results, 1)
	r := data.Results[0]
	s.Equal(61, r.Pot)
	s.Equal([]string{"guard-a", "guard-b", "ana"}, r.Winners)
	s.Equal([]tableplay.Payment{{"guard-a", 20}, {"guard-b", 20}, {"ana", 20}}, r.Paid)
	s.Equal(1, r.Carry)
	s.Equal(1, mustView(data).Carry)
}

func (s *ResultSuite) TestTheResultStaysUntilTheNextDeal() {
	data, _ := s.playTied(newTable(s.T(), messHall(), "ana"))

	view, err := tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	s.Require().NotNil(view.Last)
	s.Equal(1, view.Last.Hand)

	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	s.Nil(dealt.Steps[0].View.Last, "the dealt step is inside a hand")
	view, err = tableplay.ViewOf(dealt.Data, allKinds)
	s.Require().NoError(err)
	s.Nil(view.Last)
	s.Len(view.Past, 1, "the hand stays in the past list")
}

func (s *ResultSuite) TestAVoidedHandIsKept() {
	// a hand with only ana left in it, which is the one shape that can void.
	// No verb of the table leaves a sitting there (a ready hand settles in the
	// verb that made it ready), so bo is folded on the game itself.
	settings := messHall()
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.FromCopper(0) // the guards cannot cover the stake
	}
	data := newTable(s.T(), settings, "ana", "bo")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: dealt.Data, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: threes{}})
	s.Require().NoError(err)
	data = kept.Data
	rules, err := tableplay.RulesOf(data.Settings)
	s.Require().NoError(err)
	engine, err := handplay.Load(data.Play, rules)
	s.Require().NoError(err)
	_, err = engine.Fold(&handplay.FoldInput{Player: "bo"})
	s.Require().NoError(err)
	data.Play = engine.ToData()

	out, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T())})
	s.Require().NoError(err)

	s.Equal([]tableplay.HandResult{{Hand: 1, Pot: 40, Carry: 40, Voided: true}}, out.Data.Results)
	s.Equal(1, out.Data.Hands)
	s.Equal(40, mustView(out.Data).Carry)
	voided := 0
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepVoided {
			voided++
			s.Require().NotNil(st.View.Last)
			s.True(st.View.Last.Voided)
			s.Equal(1, st.View.Hands)
		}
	}
	s.Equal(1, voided)
}

func (s *ResultSuite) TestTheReadCarriesEveryHandNewestFirst() {
	data := newTable(s.T(), messHall(), "ana")
	var all []tableplay.Step
	for i := 0; i < 3; i++ {
		var steps []tableplay.Step
		data, steps = s.playTied(data)
		all = append(all, steps...)
	}
	view, err := tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	hands := []int{}
	for _, r := range view.Past {
		hands = append(hands, r.Hand)
	}
	s.Equal([]int{3, 2, 1}, hands)
	s.Equal(view.Past[0], *view.Last)
	for _, st := range all {
		s.Nil(st.View.Past, st.Kind)
	}
}

func (s *ResultSuite) TestTheSittingKeepsTwentyHands() {
	data := newTable(s.T(), messHall(), "ana")
	for i := 0; i < 21; i++ {
		data, _ = s.playTied(data)
	}
	s.Require().Len(data.Results, 20)
	s.Equal(21, data.Results[0].Hand)
	s.Equal(2, data.Results[19].Hand)
	s.Equal(21, data.Hands)
}

func (s *ResultSuite) TestResultsSurviveARoundTrip() {
	data, _ := s.playTied(newTable(s.T(), messHall(), "ana"))
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Require().Equal(data, back)

	deal := func(d tableplay.SittingData) *tableplay.DealOutput {
		out, err := playedDeal(ctx(), &tableplay.DealInput{
			Data: d, Member: "ana", Host: tableplay.HostOf(nil, doorFor(d, map[string]int{"ana": 100}), nil), Roller: threes{},
		})
		s.Require().NoError(err)
		return out
	}
	s.Equal(deal(data), deal(back))
}

func (s *ResultSuite) TestAFoldedSeatIsNotInTheResult() {
	data := newTable(s.T(), messHall(), "ana", "bo")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	left, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: dealt.Data, Member: "bo", Roller: threes{}})
	s.Require().NoError(err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: left.Data, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: threes{}})
	s.Require().NoError(err)

	s.Require().Len(kept.Data.Results, 1)
	members := []string{}
	for _, seat := range kept.Data.Results[0].Seats {
		members = append(members, seat.Member)
	}
	s.Equal([]string{"guard-a", "guard-b", "ana"}, members)
	s.Equal(80, kept.Data.Results[0].Pot, "bo's stake stays in the pot")
}

func (s *ResultSuite) TestTheCallersDataIsUntouched() {
	data, _ := s.playTied(newTable(s.T(), messHall(), "ana"))
	before := marshal(s.T(), data)
	firstSeats := data.Results[0].Seats
	firstKept := append([]int(nil), firstSeats[0].Kept...)

	next, _ := s.playTied(data)
	s.Len(next.Results, 2)

	s.Equal(before, marshal(s.T(), data))
	s.Len(data.Results, 1)
	s.Equal(firstKept, data.Results[0].Seats[0].Kept)
	next.Results[1].Seats[0].Kept[0] = 99
	next.Results[1].Winners[0] = "mutated"
	s.Equal(before, marshal(s.T(), data), "the new data shares no slice with the old")
}

// leaveACoin plays a hand of ties on which a fine of one coin was paid into the
// pot, so the three winners split 61 and one coin is carried; the hand's own
// result is dropped, so the sitting is as a table is with a coin left over.
func (s *ResultSuite) leaveACoin(data tableplay.SittingData) tableplay.SittingData {
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	fined, err := tableplay.Fine(ctx(), &tableplay.FineInput{
		Data: dealt.Data, Member: "ana", Amount: 1, To: tableplay.ToPot, Host: tableplay.HostOf(nil, doorFor(dealt.Data, map[string]int{"ana": 100}), nil),
	})
	s.Require().NoError(err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: fined.Data, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: threes{}})
	s.Require().NoError(err)
	s.Equal(1, mustView(kept.Data).Carry)
	left := kept.Data
	left.Results, left.Hands = nil, 0
	left.Button = "guard-a" // the button is where it was
	return left
}
