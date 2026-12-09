// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// CannotActSuite is a seat whose creature cannot act (rpg-project#1592, D2):
// the table asks before it deals and before every roll, and a creature that
// cannot act sits the hand out or folds, as a player who left would.
type CannotActSuite struct {
	suite.Suite
	// door is the Door of the last deal, which holds the guards' purses.
	door *testDoor
}

func TestCannotActSuite(t *testing.T) { suite.Run(t, new(CannotActSuite)) }

// cannotTeller says guard-a cannot act at the moments it is given, from the
// hand number it is given (counting deals from 1) on only that hand.
type cannotTeller struct {
	at  map[tableplay.Moment]bool
	log []string
}

func (c *cannotTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	c.log = append(c.log, in.Member+":"+string(in.Moment))
	if in.Member == "guard-a" && c.at[in.Moment] {
		return &tableplay.Told{CannotAct: true}, nil
	}

	return &tableplay.Told{}, nil
}

// failingRoller fails the test when asked for dice: nothing may be rolled.
type failingRoller struct{ s *suite.Suite }

func (f failingRoller) RollN(context.Context, int, int) ([]int, error) {
	f.s.T().Helper()
	f.s.T().Errorf("a die was rolled")

	return nil, context.Canceled
}

func (s *CannotActSuite) table() tableplay.SittingData {
	return newTable(s.T(), messHall(), "ana")
}

func (s *CannotActSuite) deal(data tableplay.SittingData, t tableplay.Teller, r tableplay.Roller) (*tableplay.DealOutput, error) {
	s.door = doorFor(data, map[string]int{"ana": 1000})
	return playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), s.door, nil), Roller: r, Teller: t,
	})
}

func (s *CannotActSuite) TestASeatThatCannotActIsNotDealtIn() {
	data := s.table()
	stake := data.Settings.Stake.Copper
	before := doorFor(data, nil).purses["guard-a"]

	// positive first: an able guard told `dealing` is dealt in.
	able := &cannotTeller{}
	out, err := s.deal(data, able, threes{})
	s.Require().NoError(err)
	s.Equal(before-stake, s.door.purses["guard-a"], "an able guard's stake is taken")
	s.Nil(stepOf(out.Steps, tableplay.StepNotDealt))
	s.Equal([]string{"guard-a:dealing", "guard-b:dealing"}, able.log[:2], "each guard is told, in seat order")

	// he cannot act: he sits the hand out.
	out, err = s.deal(data, &cannotTeller{at: map[tableplay.Moment]bool{tableplay.MomentDealing: true}},
		newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}))
	s.Require().NoError(err)
	s.Equal(before, s.door.purses["guard-a"], "no stake taken")
	notDealt := stepsOf(out.Steps, tableplay.StepNotDealt)
	s.Require().Len(notDealt, 1)
	s.Equal("guard-a", notDealt[0].Seat)
	s.Empty(notDealt[0].Told, "told to every seat")
	s.False(notDealt[0].RecordOnly)
	s.NotContains(dataMembers(out.Data), "guard-a")
	s.Equal(2*stake, mustView(out.Data).Hand.Pot, "the pot is the stakes of those dealt in")
	s.Contains(out.Data.Seats, core.EntityID("guard-a"), "he keeps his seat")
	moved := s.door.with(out.Wallets)
	s.Equal(-stake, s.door.net(moved), "only ana's stake left a wallet")
	s.Equal(0, s.door.net(moved)+s.door.world(out.Data)-doorFor(data, nil).world(data), "coins are conserved")
	for _, st := range out.Steps {
		s.False(st.Kind == tableplay.StepRolled && st.Seat == "guard-a", "no die was rolled for him")
	}

	// dealt in again at the next deal where he can act.
	folded, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)
	again, err := s.deal(folded.Data, &cannotTeller{}, threes{})
	s.Require().NoError(err)
	s.Contains(dealtMembers(again.Steps), "guard-a")
}

// dataMembers is who is in the open hand.
func dataMembers(d tableplay.SittingData) []string {
	var out []string
	if mustView(d).Hand == nil {
		return out
	}
	for _, seat := range mustView(d).Hand.Seats {
		out = append(out, seat.Member)
	}

	return out
}

// dealtMembers is who the first dealt step's view shows in the hand.
func dealtMembers(steps []tableplay.Step) []string {
	var out []string
	if st := stepOf(steps, tableplay.StepDealt); st != nil && st.View.Hand != nil {
		for _, seat := range st.View.Hand.Seats {
			out = append(out, seat.Member)
		}
	}

	return out
}

// A deal the table can see is short of seats is refused before anyone is
// told: a telling can step a guard's machine, so a refused deal must tell
// nobody.
func (s *CannotActSuite) TestADealRefusedForTooFewSeatsTellsNobody() {
	settings := messHall()
	settings.Seats[0].Purse = currency.FromCopper(1)
	settings.Seats[1].Purse = currency.FromCopper(1)
	data := newTable(s.T(), settings, "ana")
	before := marshal(s.T(), data)
	t := &scriptTeller{}
	r := &countingRoller{}
	_, err := s.deal(data, t, r)
	s.Require().ErrorIs(err, tableplay.ErrNotEnoughSeats)
	s.Empty(t.tellings, "nobody was told of a deal that could not happen")
	s.Zero(r.calls)
	s.Equal(before, marshal(s.T(), data))

	ok, err := s.deal(newTable(s.T(), messHall(), "ana"), &scriptTeller{}, threes{})
	s.Require().NoError(err, "positive first: with the guards able to cover, the deal goes on")
	s.NotNil(mustView(ok.Data).Hand)
}

// When it is the guards' own answers that leave too few seats, the deal is not
// refused (the guards were told, and a refusal would have changed their state
// for nothing): no hand is opened, every seat is told who sat out, and no coin
// moves.
func (s *CannotActSuite) TestADealThatTheGuardsLeaveTooShortOpensNoHand() {
	data := s.table()
	t := &bothCannot{}
	r := failingRoller{&s.Suite}
	out, err := s.deal(data, t, r)
	s.Require().NoError(err)
	s.Nil(mustView(out.Data).Hand, "no hand was opened")
	notDealt := stepsOf(out.Steps, tableplay.StepNotDealt)
	s.Require().Len(notDealt, 2)
	s.Equal("guard-a", notDealt[0].Seat)
	s.Equal("guard-b", notDealt[1].Seat)
	s.Empty(notDealt[0].Told, "told to every seat")
	noHand := stepsOf(out.Steps, tableplay.StepNoHand)
	s.Require().Len(noHand, 1, "and the player is told plainly that no hand opened")
	s.Equal([]string{"only 1 seat could play the hand, and a hand needs two; no stake was taken"}, noHand[0].Detail)
	s.Empty(noHand[0].Told, "told to every seat")
	s.False(noHand[0].RecordOnly)
	s.Nil(noHand[0].View.Hand, "the view the player gets has no hand in it")
	s.Equal(tableplay.StepNoHand, out.Steps[len(out.Steps)-1].Kind, "it is the last thing said")
	s.Empty(out.Wallets, "no coin moved")
	s.Empty(s.door.charges, "the Door was asked for nothing")
	s.Equal(doorFor(data, nil).purses, s.door.purses, "no purse moved")
	s.Equal(0, s.door.net(s.door.charges)+s.door.world(out.Data)-doorFor(data, nil).world(data))
}

// bothCannot says both guards cannot act at the deal.
type bothCannot struct{}

func (bothCannot) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	return &tableplay.Told{CannotAct: in.Moment == tableplay.MomentDealing}, nil
}

func (s *CannotActSuite) TestASeatThatCannotActFoldsAndNothingRolls() {
	for _, moment := range []tableplay.Moment{tableplay.MomentTurn, tableplay.MomentDealt} {
		s.Run(string(moment), func() {
			data := s.table()
			stake := data.Settings.Stake.Copper
			before := doorFor(data, nil).purses["guard-a"]

			// positive first: an able guard told `turn` rolls and keeps.
			able, err := s.deal(data, &cannotTeller{}, threes{})
			s.Require().NoError(err)
			s.NotNil(stepOf(able.Steps, tableplay.StepRolled), "an able guard rolled")
			s.Nil(stepOf(able.Steps, tableplay.StepFolded))

			// guard-a cannot act: guard-b rolls alone, nothing is rolled for guard-a.
			out, err := s.deal(data, &cannotTeller{at: map[tableplay.Moment]bool{moment: true}},
				newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}))
			s.Require().NoError(err)
			folds := stepsOf(out.Steps, tableplay.StepFolded)
			s.Require().Len(folds, 1)
			s.Equal("guard-a", folds[0].Seat)
			s.Empty(folds[0].Told, "a fold is told to the whole table")
			s.Equal(before-stake, s.door.purses["guard-a"], "his stake stays in the pot")
			for _, st := range out.Steps {
				s.False(st.Kind == tableplay.StepRolled && st.Seat == "guard-a", "nothing was rolled for him")
			}
			s.Equal(0, s.door.net(s.door.charges)+s.door.world(out.Data)-doorFor(data, nil).world(data), "coins are conserved")
			s.Contains(out.Data.Seats, core.EntityID("guard-a"), "he keeps his seat")
			s.NotContains(dataMembers(out.Data), "guard-a")
		})
	}
}

// A fold at the turn after he has rolled once: the turn passes at once, and
// the remaining seats play on.
func (s *CannotActSuite) TestAFoldMidHandNeedsNoRollForHim() {
	teller := &sequenceCannot{turns: 2}
	out, err := s.deal(s.table(), teller, newRoller(s.T(),
		rollCall{5, 6, []int{3, 3, 5, 1, 6}, nil},
		rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}))
	s.Require().NoError(err)
	s.Len(stepsOf(out.Steps, tableplay.StepRolled), 2, "his first roll, and guard-b's: none for his second")
	folds := stepsOf(out.Steps, tableplay.StepFolded)
	s.Require().Len(folds, 1)
	s.Equal("guard-a", folds[0].Seat, "folded at the second time the turn came to him")
}

// sequenceCannot says guard-a cannot act the turns-th time the turn is his.
type sequenceCannot struct{ turns, seen int }

func (c *sequenceCannot) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	if in.Member == "guard-a" && in.Moment == tableplay.MomentTurn {
		c.seen++

		return &tableplay.Told{CannotAct: c.seen == c.turns}, nil
	}

	return &tableplay.Told{}, nil
}

func (s *CannotActSuite) TestCannotActIsReadOnlyAtTheDealAndTheTurn() {
	data, c := (&TableSenderSuite{}).scene2(s.T())
	t := cannotEverywhere{}
	out, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: 0, Face: 3, Teller: t})
	s.Require().NoError(err, "a catch told to a guard who 'cannot act' changes nothing")
	s.Nil(stepOf(out.Steps, tableplay.StepFolded))
}

// cannotEverywhere answers cannot-act to every telling.
type cannotEverywhere struct{}

func (cannotEverywhere) Tell(context.Context, *tableplay.Telling) (*tableplay.Told, error) {
	return &tableplay.Told{CannotAct: true}, nil
}
