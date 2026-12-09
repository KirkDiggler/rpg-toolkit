// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// seatOf finds a member's seat in a view's open hand.
func seatOf(s *WatchSuite, v tableplay.View, member string) tableplay.HandSeatView {
	s.Require().NotNil(v.Hand)
	for _, seat := range v.Hand.Seats {
		if seat.Member == member {
			return seat
		}
	}
	s.FailNow("no seat in the hand", member)

	return tableplay.HandSeatView{}
}

func (s *WatchSuite) TestTheViewListsOnlyTheCheatsThisTableAllows() {
	two := func(x *tableplay.Settings) {
		x.Game.Cheats = []tableplay.Cheat{
			{Name: "Palm", Kind: "turn", Skill: "sleight-of-hand"},
			{Name: "Switch", Kind: "turn", Skill: "stealth"},
		}
	}
	data, _ := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { two(x); x.Cheats = []string{"Switch"} })

	for _, viewer := range []string{"ana", "bo", "guard-a", ""} {
		view, err := tableplay.ViewFor(data, viewer, allKinds)
		s.Require().NoError(err)
		s.Equal([]tableplay.Cheat{{Name: "Switch", Kind: "turn", Skill: "stealth"}}, view.Cheats, "viewer %q", viewer)
	}
	whole, err := tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	s.Equal([]tableplay.Cheat{{Name: "Switch", Kind: "turn", Skill: "stealth"}}, whole.Cheats)

	// a step's view carries it too, and a table that allows none lists none.
	c := newChecker(s.T())
	c.totals["bo|perception"] = []int{15}
	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)
	s.Equal(whole.Cheats, watched.Steps[0].View.Cheats)

	none, _ := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { two(x); x.Cheats = nil })
	view, err := tableplay.ViewFor(none, "ana", allKinds)
	s.Require().NoError(err)
	s.Empty(view.Cheats)
	var top map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(marshal(s.T(), view)), &top))
	s.NotContains(top, "cheats", "an empty list is not written")
}

func (s *WatchSuite) TestMyOwnSeatSaysIAmWatching() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	before, err := tableplay.ViewFor(data, "bo", allKinds)
	s.Require().NoError(err)
	s.False(seatOf(s, before, "bo").Watching, "before I watch")

	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)

	mine, err := tableplay.ViewFor(watched.Data, "bo", allKinds)
	s.Require().NoError(err)
	s.True(seatOf(s, mine, "bo").Watching, "my own view says I am watching")
	s.False(seatOf(s, mine, "bo").Turned)
	s.True(seatOf(s, watched.Steps[0].View, "bo").Watching, "so does the step told to me")

	// and a seat that did not watch says so, even while another seat does.
	hers, err := tableplay.ViewFor(watched.Data, "ana", allKinds)
	s.Require().NoError(err)
	s.False(seatOf(s, hers, "ana").Watching, "ana did not watch")
}

func (s *WatchSuite) TestAnotherSeatNeverSaysItIsWatching() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)
	mine, err := tableplay.ViewFor(watched.Data, "bo", allKinds)
	s.Require().NoError(err)
	s.Require().True(seatOf(s, mine, "bo").Watching, "she is watching")

	for _, viewer := range []string{"ana", "guard-a", ""} {
		theirs, err := tableplay.ViewFor(watched.Data, viewer, allKinds)
		s.Require().NoError(err)
		s.False(seatOf(s, theirs, "bo").Watching, "viewer %q", viewer)
	}
	whole, err := tableplay.ViewOf(watched.Data, allKinds)
	s.Require().NoError(err)
	s.False(seatOf(s, whole, "bo").Watching, "the whole truth sets no flag")

	// a step told to another seat: ana watches next, and her step's view of bo.
	c.totals["ana|perception"] = []int{14}
	next, err := s.watch(watched.Data, "ana", c)
	s.Require().NoError(err)
	s.True(seatOf(s, next.Steps[0].View, "ana").Watching, "her own step says she watches")
	s.False(seatOf(s, next.Steps[0].View, "bo").Watching, "and says nothing of bo")

	// a public step: the show of a roll.
	shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: next.Data, Member: "ana", At: rolledAt})
	s.Require().NoError(err)
	for _, seat := range shown.Steps[0].View.Hand.Seats {
		s.False(seat.Watching, seat.Member)
		s.False(seat.Turned, seat.Member)
	}
}

func (s *WatchSuite) TestMyOwnSeatSaysIHaveTurned() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	before, err := tableplay.ViewFor(data, "ana", allKinds)
	s.Require().NoError(err)
	s.False(seatOf(s, before, "ana").Turned)

	out, err := s.turn(data, c)
	s.Require().NoError(err)

	mine, err := tableplay.ViewFor(out.Data, "ana", allKinds)
	s.Require().NoError(err)
	s.True(seatOf(s, mine, "ana").Turned, "my own view says I turned")
	s.False(seatOf(s, mine, "ana").Watching)
	s.True(seatOf(s, stepOf(out.Steps, tableplay.StepTurned).View, "ana").Turned)
}

func (s *WatchSuite) TestAnotherSeatNeverSaysItHasTurned() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)
	mine, err := tableplay.ViewFor(out.Data, "ana", allKinds)
	s.Require().NoError(err)
	s.Require().True(seatOf(s, mine, "ana").Turned, "she has turned")

	for _, viewer := range []string{"bo", "guard-a", ""} {
		theirs, err := tableplay.ViewFor(out.Data, viewer, allKinds)
		s.Require().NoError(err)
		s.False(seatOf(s, theirs, "ana").Turned, "viewer %q", viewer)
	}
	whole, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.False(seatOf(s, whole, "ana").Turned)

	// the step told to the seat that caught her: it carries her cup and her
	// seat, and says nothing of her turn.
	spotted := stepOf(out.Steps, tableplay.StepSpotted)
	s.Require().NotNil(spotted)
	s.True(seatOf(s, spotted.View, "ana").UnderCup)
	s.False(seatOf(s, spotted.View, "ana").Turned)
	s.False(seatOf(s, spotted.View, "ana").Watching)
	s.False(seatOf(s, spotted.View, "bo").Turned)
}

func (s *WatchSuite) TestATurnedStepNamesTheDieFromOne() {
	for index, want := range map[int]int{0: 1, 2: 3, 4: 5} {
		data, c := s.scene([]string{"ana", "bo"}, nil)
		c.passive["bo"] = 13
		out, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: index, Face: 3})
		s.Require().NoError(err)
		s.Equal(want, stepOf(out.Steps, tableplay.StepTurned).Die, "index %d", index)
		s.Contains(marshal(s.T(), stepOf(out.Steps, tableplay.StepTurned)), `"die"`)

		// only the turned step names a die.
		for _, st := range out.Steps {
			if st.Kind != tableplay.StepTurned {
				s.Zero(st.Die, st.Kind)
			}
		}
		shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "ana", At: rolledAt})
		s.Require().NoError(err)
		s.Zero(shown.Steps[0].Die)
	}
}

func (s *WatchSuite) TestTheSpottedViewCarriesNoFlagOfTheSpotters() {
	// bo watched earlier in the hand and has turned a die earlier in it.
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)
	held := tableplay.WithMade(watched.Data, "bo", 1)

	mine, err := tableplay.ViewFor(held, "bo", allKinds)
	s.Require().NoError(err)
	s.True(seatOf(s, mine, "bo").Watching, "bo's own view says she watched")
	s.True(seatOf(s, mine, "bo").Turned, "and that she turned")

	out, err := s.turn(held, c)
	s.Require().NoError(err)
	spotted := stepOf(out.Steps, tableplay.StepSpotted)
	s.Require().NotNil(spotted, "bo's 15 beats the cheat")
	s.Equal("bo", spotted.Spotter)
	seat := seatOf(s, spotted.View, "bo")
	s.False(seat.Watching, "a step that can be shared says nothing of what the spotter did")
	s.False(seat.Turned)
	s.True(seatOf(s, spotted.View, "ana").UnderCup, "the turner's cup is still down")
	s.Nil(seatOf(s, spotted.View, "ana").Rolled)
}
