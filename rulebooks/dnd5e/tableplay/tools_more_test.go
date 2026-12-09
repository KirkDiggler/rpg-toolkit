// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// facesShown is every step view that shows a cup's faces [6 2 2 2 2] under it.
func facesShown(steps []tableplay.Step) int {
	n := 0
	for _, st := range steps {
		if st.View.Hand == nil {
			continue
		}
		for _, seat := range st.View.Hand.Seats {
			if len(seat.Rolled) == 5 && seat.Rolled[0] == 6 {
				n++
			}
		}
	}

	return n
}

func (s *WatchSuite) TestAFoldOfAnotherSeatNeverShowsTheCupsFaces() {
	data, _ := s.scene([]string{"ana", "bo"}, nil)
	s.Require().NotNil(data.Cup, "ana's cup stands")
	view, err := tableplay.ViewFor(data, "ana", allKinds)
	s.Require().NoError(err)
	s.Equal([]int{6, 2, 2, 2, 2}, seatOf(s, view, "ana").Rolled, "she holds her faces")

	out, err := s.fold(data, "bo")
	s.Require().NoError(err)
	s.NotNil(out.Data.Cup, "the cup of another seat stands")
	s.Zero(facesShown(out.Steps), "and no step shows its faces")
	for _, st := range out.Steps {
		s.True(seatOf(s, st.View, "ana").UnderCup)
	}
}

func (s *WatchSuite) TestAFoldedSeatsCupIsClearedAndNeverShown() {
	data, _ := s.scene([]string{"ana", "bo"}, nil)
	s.Require().NotNil(data.Cup)

	out, err := s.fold(data, "ana")
	s.Require().NoError(err)
	s.Nil(out.Data.Cup)
	s.Zero(facesShown(out.Steps))
	whole, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.NotContains(handMembersOf(s, out.Data), "ana")
	s.Nil(whole.Hand.Seats[0].Rolled)

	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "ana", At: rolledAt})
	s.Require().ErrorIs(err, tableplay.ErrNoCup, "there is nothing left to show")
}

func (s *WatchSuite) TestUnseatingTheCupSeatClearsItsCup() {
	data, _ := s.scene([]string{"ana", "bo"}, nil)
	s.Require().NotNil(data.Cup)

	out, err := s.unseat(data, "ana")
	s.Require().NoError(err)
	s.Nil(out.Data.Cup)
	s.Zero(facesShown(out.Steps))
}

func (s *WatchSuite) TestCallingOffClearsTheCupAndTheWatchAndTheTurn() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)
	turned, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	s.Require().NotNil(turned.Data.Cup)
	s.Require().NotEmpty(turned.Data.WatchRolls)
	s.Require().Equal(1, madeOf(s.T(), turned.Data, "ana"))

	out, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: turned.Data})
	s.Require().NoError(err)
	s.Nil(out.Data.Cup)
	s.Empty(out.Data.WatchRolls)
	s.Zero(madeOf(s.T(), out.Data, "ana"))
	s.Zero(facesShown(out.Steps), "no step shows the faces that were under the cup")
	for _, r := range out.Data.Results {
		s.Empty(r.Seats, "a called-off hand names no seat's dice")
	}
}

func (s *WatchSuite) TestEveryToolsStepsArePublic() {
	data, _ := s.scene([]string{"ana", "bo"}, nil)
	calls := map[string]func() ([]tableplay.Step, tableplay.SittingData){
		"fold": func() ([]tableplay.Step, tableplay.SittingData) {
			o, err := s.fold(data, "bo")
			s.Require().NoError(err)
			return o.Steps, o.Data
		},
		"unseat": func() ([]tableplay.Step, tableplay.SittingData) {
			o, err := s.unseat(data, "bo")
			s.Require().NoError(err)
			return o.Steps, o.Data
		},
		"bar": func() ([]tableplay.Step, tableplay.SittingData) {
			o, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
			s.Require().NoError(err)
			return o.Steps, o.Data
		},
		"award": func() ([]tableplay.Step, tableplay.SittingData) {
			o, err := tableplay.Award(ctx(), &tableplay.AwardInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Amount: 5})
			s.Require().NoError(err)
			return o.Steps, o.Data
		},
		"fine": func() ([]tableplay.Step, tableplay.SittingData) {
			o, err := tableplay.Fine(ctx(), &tableplay.FineInput{
				Data: data, Member: "bo", Amount: 5, To: tableplay.ToPot, Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"bo": 100}), nil),
			})
			s.Require().NoError(err)
			return o.Steps, o.Data
		},
		"calloff": func() ([]tableplay.Step, tableplay.SittingData) {
			o, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
			s.Require().NoError(err)
			return o.Steps, o.Data
		},
	}
	for name, call := range calls {
		steps, after := call()
		s.Require().NotEmpty(steps, name)
		for _, st := range steps {
			s.Empty(st.Told, "%s: %s is told to the whole table", name, st.Kind)
			s.False(st.RecordOnly, "%s: %s", name, st.Kind)
			s.Nil(st.Note, name)
			public, err := tableplay.ViewFor(after, "", allKinds)
			s.Require().NoError(err)
			s.Equal(public.Hand == nil, st.View.Hand == nil, name)
			if st.View.Hand != nil {
				for _, seat := range st.View.Hand.Seats {
					s.False(seat.Watching, "%s: no seat's own flag in a public view", name)
					s.False(seat.Turned, name)
					if seat.Member == "ana" && seat.UnderCup {
						s.Nil(seat.Rolled, "%s: the cup's faces stay hidden", name)
					}
				}
			}
		}
	}
	closed, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: newTable(s.T(), messHall(), "ana")})
	s.Require().NoError(err)
	reopened, err := tableplay.Reopen(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: closed.Data})
	s.Require().NoError(err)
	for _, st := range append(closed.Steps, reopened.Steps...) {
		s.Empty(st.Told, st.Kind)
		s.False(st.RecordOnly, st.Kind)
	}
}

func (s *WatchSuite) TestEveryRefusalChangesNothing() {
	open := s.dealt("ana", "bo")
	between := newTable(s.T(), messHall(), "ana", "bo")
	barredTable, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: between, Member: "cy"})
	s.Require().NoError(err)
	closedTable, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: between})
	s.Require().NoError(err)
	roller := newRoller(s.T())
	wallets := map[string]int{"ana": 100, "bo": 100}

	type refusal struct {
		name string
		data tableplay.SittingData
		run  func(tableplay.SittingData) error
		is   error
	}
	fold := func(m string) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: m, Roller: roller})
			return err
		}
	}
	unseat := func(m string) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: m, Roller: roller})
			return err
		}
	}
	award := func(m string, n int) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Award(ctx(), &tableplay.AwardInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: m, Amount: n})
			return err
		}
	}
	fine := func(m string, n int, to string) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: d, Member: m, Amount: n, To: to, Host: tableplay.HostOf(nil, doorFor(d, wallets), nil)})
			return err
		}
	}
	refusals := []refusal{
		{"fold between hands", between, fold("ana"), tableplay.ErrNoHand},
		{"fold a seat not in the hand", open, fold("zed"), tableplay.ErrNotInHand},
		{"unseat a stranger", open, unseat("zed"), tableplay.ErrNotSeated},
		{"award between hands", between, award("ana", 5), tableplay.ErrNoHand},
		{"award nothing", open, award("ana", 0), tableplay.ErrBadAmount},
		{"award more than the pot", open, award("ana", 81), tableplay.ErrBadAmount},
		{"award a stranger", open, award("zed", 5), tableplay.ErrNotSeated},
		{"fine a stranger", open, fine("zed", 5, "ana"), tableplay.ErrNotSeated},
		{"fine nothing", open, fine("ana", 0, "bo"), tableplay.ErrBadAmount},
		{"fine to a stranger", open, fine("ana", 5, "zed"), tableplay.ErrNotSeated},
		{"fine into the pot between hands", between, fine("ana", 5, tableplay.ToPot), tableplay.ErrNoHand},
		{"fine more than the wallet", open, fine("ana", 101, "bo"), tableplay.ErrCannotCover},
		{"fine more than a purse", open, fine("guard-a", 301, "bo"), tableplay.ErrCannotCover},
		{"fine from a wallet that was not read", open, func(d tableplay.SittingData) error {
			_, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: d, Member: "ana", Amount: 5, To: "bo", Host: tableplay.HostOf(nil, doorFor(d, nil), nil)})
			return err
		}, tableplay.ErrCannotCover},
		{"call off between hands", between, func(d tableplay.SittingData) error {
			_, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d})
			return err
		}, tableplay.ErrNoHand},
		{"close while a hand is open", open, func(d tableplay.SittingData) error {
			_, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d})
			return err
		}, tableplay.ErrHandOpen},
		{"sit while barred", barredTable.Data, func(d tableplay.SittingData) error {
			_, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: "cy"})
			return err
		}, tableplay.ErrBarred},
		{"sit while closed", closedTable.Data, func(d tableplay.SittingData) error {
			_, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: "cy"})
			return err
		}, tableplay.ErrTableClosed},
		{"deal while closed", closedTable.Data, func(d tableplay.SittingData) error {
			_, err := playedDeal(ctx(), &tableplay.DealInput{Data: d, Member: "ana", Host: tableplay.HostOf(nil, doorFor(d, wallets), nil), Roller: roller})
			return err
		}, tableplay.ErrTableClosed},
	}
	for _, r := range refusals {
		s.Run(r.name, func() {
			before := marshal(s.T(), r.data)
			err := r.run(r.data)
			s.Require().ErrorIs(err, r.is)
			s.Equal(before, marshal(s.T(), r.data), "the caller's data is unchanged")
		})
	}
	// the empty roller fails the test on any call, so none was made.
}

func (s *WatchSuite) TestEveryToolNilInputIsRefused() {
	data := newTable(s.T(), messHall(), "ana")
	r := newRoller(s.T())
	checks := []func() error{
		func() error { _, err := playedFoldSeat(ctx(), nil); return err },
		func() error {
			_, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana"})
			return err
		},
		func() error {
			_, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Roller: r})
			return err
		},
		func() error {
			_, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
			return err
		},
		func() error { _, err := tableplay.Unbar(ctx(), nil); return err },
		func() error {
			_, err := tableplay.Award(ctx(), &tableplay.AwardInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
			return err
		},
		func() error {
			_, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: data, Member: "ana"})
			return err
		},
		func() error { _, err := tableplay.CallOff(ctx(), nil); return err },
		func() error { _, err := tableplay.Close(ctx(), nil); return err },
		func() error { _, err := tableplay.Reopen(ctx(), nil); return err },
	}
	for i, c := range checks {
		s.Require().ErrorIs(c(), tableplay.ErrNilInput, "check %d", i)
	}
}
