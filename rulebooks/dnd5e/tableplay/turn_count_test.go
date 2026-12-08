// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// limit is the scene's one cheat written with a limit of n turns a hand.
func limit(n int) func(*tableplay.Settings) {
	return func(x *tableplay.Settings) { x.Game.Cheats[0].UsesPerHand = n }
}

// turnAs turns a die at index to face for ana.
func (s *WatchSuite) turnAt(data tableplay.SittingData, c *fakeChecker, index, face int) (*tableplay.TurnOutput, error) {
	return tableplay.Turn(ctx(), &tableplay.TurnInput{Door: openDoor(), Data: data, Member: "ana", Index: index, Face: face, Checker: c})
}

func (s *WatchSuite) TestUnwrittenUsesMeansNoLimit() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	at := data
	for i := 1; i <= 3; i++ {
		out, err := s.turn(at, c)
		s.Require().NoError(err, "turn %d", i)
		s.Equal(i, out.Data.Turns["ana"])
		at = out.Data
		view, err := tableplay.ViewFor(at, "ana")
		s.Require().NoError(err)
		s.Nil(seatOf(s, view, "ana").TurnsLeft, "with no limit there is nothing left to count")
	}
}

func (s *WatchSuite) TestALimitOfTwoAllowsTwoTurnsAndRefusesTheThird() {
	data, c := s.scene([]string{"ana", "bo"}, limit(2))
	first, err := s.turn(data, c)
	s.Require().NoError(err)
	second, err := s.turn(first.Data, c)
	s.Require().NoError(err, "the second is within the limit")
	s.Equal(2, second.Data.Turns["ana"])

	calls := c.calls()
	before := marshal(s.T(), second.Data)
	out, err := s.turn(second.Data, c)
	s.Require().ErrorIs(err, tableplay.ErrAlreadyTurned)
	s.Nil(out)
	s.Equal(calls, c.calls(), "a refused turn rolls nothing")
	s.Equal(before, marshal(s.T(), second.Data), "and changes nothing")
}

func (s *WatchSuite) TestEachTurnIsItsOwnRollAndCompare() {
	data, c := s.scene([]string{"ana", "bo"}, func(x *tableplay.Settings) { x.CaughtTopic = "cheated" })
	c.passive["bo"] = 13
	first, err := s.turn(data, c)
	s.Require().NoError(err)
	second, err := s.turnAt(first.Data, c, 1, 4)
	s.Require().NoError(err)

	s.Len(c.asks, 2, "each turn is its own cheat roll")
	for i, out := range []*tableplay.TurnOutput{first, second} {
		turned := stepOf(out.Steps, tableplay.StepTurned)
		s.Require().NotNil(turned, "turn %d", i+1)
		compared := stepOf(out.Steps, tableplay.StepCompared)
		s.Require().NotNil(compared, "turn %d has its own compare", i+1)
		s.True(compared.RecordOnly)
		s.Equal([]string{"bo"}, compared.Beaten)
		s.Require().NotNil(compared.Note, "and its own note")
		s.Equal("ana", compared.Note.Subject)
		s.Equal([]string{"bo"}, compared.Note.Holders)
		spotted := stepOf(out.Steps, tableplay.StepSpotted)
		s.Require().NotNil(spotted, "and its own spotted step")
		s.Equal("bo", spotted.Spotter)
	}
	s.Equal(2, stepOf(second.Steps, tableplay.StepTurned).Die, "the second turn names its own die, counting from 1")
}

func (s *WatchSuite) TestTheSameDieMayBeTurnedAgain() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	first, err := s.turnAt(data, c, 0, 3)
	s.Require().NoError(err)
	second, err := s.turnAt(first.Data, c, 0, 5)
	s.Require().NoError(err, "the same die again")

	turned := stepOf(second.Steps, tableplay.StepTurned)
	s.Equal(3, turned.From, "it turns from where the first turn left it")
	s.Equal(5, turned.To)
	s.Equal(1, turned.Die)
	view, err := tableplay.ViewFor(second.Data, "ana")
	s.Require().NoError(err)
	s.Equal([]int{5, 2, 2, 2, 2}, seatOf(s, view, "ana").Rolled)
}

func (s *WatchSuite) TestTheWatchScoreIsRemadeOnlyOnTheFirstTurn() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	first, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	s.Require().Len(c.worsens, 1, "the first turn re-makes it")
	s.Equal(9, first.Data.Watch["ana"].Total)

	second, err := s.turnAt(first.Data, c, 1, 4)
	s.Require().NoError(err)
	s.Len(c.worsens, 1, "doing both applies once: a second turn does not re-make it again")
	s.Equal(9, second.Data.Watch["ana"].Total)
}

func (s *WatchSuite) TestEveryCheatRollWhileWatchingIsAtDisadvantage() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	watched, err := s.watch(data, "ana", c)
	s.Require().NoError(err)
	first, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	_, err = s.turnAt(first.Data, c, 1, 4)
	s.Require().NoError(err)
	s.Require().Len(c.asks, 3, "the watch and two cheat rolls")
	for _, ask := range c.asks[1:] {
		s.Equal("sleight-of-hand", ask.Skill)
		s.Require().Len(ask.Imposed, 1, "each cheat roll of a watching seat is straight-up doing both")
		s.Equal("Watching and cheating at once", ask.Imposed[0].Name)
	}

	// A seat that is not watching rolls every cheat straight.
	data, c = s.scene([]string{"ana", "bo"}, nil)
	one, err := s.turn(data, c)
	s.Require().NoError(err)
	_, err = s.turnAt(one.Data, c, 1, 4)
	s.Require().NoError(err)
	for _, ask := range c.asks {
		s.Empty(ask.Imposed)
	}
}

func (s *WatchSuite) TestAWatchAfterTurnsIsAtDisadvantageOnce() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	one, err := s.turn(data, c)
	s.Require().NoError(err)
	two, err := s.turnAt(one.Data, c, 1, 4)
	s.Require().NoError(err)
	_, err = s.watch(two.Data, "ana", c)
	s.Require().NoError(err)
	s.Require().Len(c.asks, 3)
	s.Len(c.asks[2].Imposed, 1, "a watch after two turns is at disadvantage, once")
	s.Empty(c.worsens)
}

func (s *WatchSuite) TestTurnsLeftIsOnMyOwnSeatOnly() {
	data, c := s.scene([]string{"ana", "bo"}, limit(2))
	// Positive first: my own seat, counting down as I turn.
	left := func(d tableplay.SittingData, viewer, seat string) *int {
		v, err := tableplay.ViewFor(d, viewer)
		s.Require().NoError(err)
		return seatOf(s, v, seat).TurnsLeft
	}
	s.Require().NotNil(left(data, "ana", "ana"))
	s.Equal(2, *left(data, "ana", "ana"))
	first, err := s.turn(data, c)
	s.Require().NoError(err)
	s.Equal(1, *left(first.Data, "ana", "ana"))
	second, err := s.turnAt(first.Data, c, 1, 4)
	s.Require().NoError(err)
	s.Require().NotNil(left(second.Data, "ana", "ana"))
	s.Equal(0, *left(second.Data, "ana", "ana"), "a limit reached is zero, not absent")
	turnerStep := stepOf(second.Steps, tableplay.StepTurned)
	s.Require().NotNil(seatOf(s, turnerStep.View, "ana").TurnsLeft, "the turner's own step carries her own count")
	s.Equal(0, *seatOf(s, turnerStep.View, "ana").TurnsLeft)

	// Then nobody else, and nothing public.
	for _, viewer := range []string{"bo", "guard-a", ""} {
		s.Nil(left(second.Data, viewer, "ana"), "viewer %q is not told ana's count", viewer)
	}
	s.Require().NotNil(left(second.Data, "bo", "bo"), "bo sees her own count: a limit is written")
	s.Equal(2, *left(second.Data, "bo", "bo"), "bo has turned nothing, so she has all of them")
	whole, err := tableplay.ViewOf(second.Data)
	s.Require().NoError(err)
	s.Nil(seatOf(s, whole, "ana").TurnsLeft, "the author's whole view is not a viewer's own seat")
	for _, st := range second.Steps {
		if st.Kind == tableplay.StepTurned || st.View.Hand == nil {
			continue
		}
		for _, seat := range st.View.Hand.Seats {
			s.Nil(seat.TurnsLeft, "step %s carries no count", st.Kind)
		}
	}
	var top map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(marshal(s.T(), seatOf(s, whole, "ana"))), &top))
	s.NotContains(top, "turns_left", "an absent count is not written")
}

func (s *WatchSuite) TestAnOldTurnedListLoadsAsOneTurnEach() {
	data, c := s.scene([]string{"ana", "bo"}, limit(2))
	// The old shape: a sitting saved with the list of the seats that turned.
	// ana turns once for real, so the game's own count agrees; her count is
	// then written as the old list.
	turned, err := s.turn(data, c)
	s.Require().NoError(err)
	var old map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(marshal(s.T(), turned.Data)), &old))
	s.Require().NotContains(old, "turned")
	delete(old, "turns")
	old["turned"] = json.RawMessage(`["ana"]`)
	raw, err := json.Marshal(old)
	s.Require().NoError(err)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &back))

	mine, err := tableplay.ViewFor(back, "ana")
	s.Require().NoError(err)
	s.True(seatOf(s, mine, "ana").Turned, "she turned once")
	s.Require().NotNil(seatOf(s, mine, "ana").TurnsLeft)
	s.Equal(1, *seatOf(s, mine, "ana").TurnsLeft, "as a count of one")

	out, err := s.turn(back, c)
	s.Require().NoError(err, "one more is within a limit of two")
	s.Equal(map[string]int{"ana": 2}, out.Data.Turns)
	s.Empty(out.Data.Turned, "the old list is emptied")
	_, err = s.turn(out.Data, c)
	s.Require().ErrorIs(err, tableplay.ErrAlreadyTurned)

	// And at a limit of one, the old list is already at it.
	limited, c2 := s.scene([]string{"ana", "bo"}, limit(1))
	usedOne, err := s.turn(limited, c2)
	s.Require().NoError(err)
	var again map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(marshal(s.T(), usedOne.Data)), &again))
	delete(again, "turns")
	again["turned"] = json.RawMessage(`["ana"]`)
	raw, err = json.Marshal(again)
	s.Require().NoError(err)
	var backOne tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &backOne))
	_, err = s.turn(backOne, c2)
	s.Require().ErrorIs(err, tableplay.ErrAlreadyTurned)
}

func (s *WatchSuite) TestTurnsClearWhenTheHandCloses() {
	data, c := s.scene([]string{"ana"}, limit(2))
	first, err := s.turn(data, c)
	s.Require().NoError(err)
	second, err := s.turnAt(first.Data, c, 1, 4)
	s.Require().NoError(err)
	s.Require().Equal(2, second.Data.Turns["ana"])

	shown := showIt(s.T(), second.Data, "ana")
	kept, err := tableplay.Keep(ctx(), &tableplay.KeepInput{Door: openDoor(), Data: shown, Member: "ana", Picks: keepAll(), Roller: threes{}})
	s.Require().NoError(err)
	s.Nil(mustView(kept.Data).Hand, "the hand settled")
	s.Empty(kept.Data.Turns, "the counts are gone with the hand")
}

// TestASecondTurnIsAsInvisibleAsTheFirst: nothing another seat can read
// differs between one turn and two. bo does not beat the cheat in this hand.
func (s *WatchSuite) TestASecondTurnIsAsInvisibleAsTheFirst() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	one, err := s.turn(data, c)
	s.Require().NoError(err)
	two, err := s.turnAt(one.Data, c, 1, 4)
	s.Require().NoError(err)

	for _, other := range []string{"bo", "guard-a", ""} {
		s.Empty(story(two.Steps, other), "viewer %q is told nothing by the second turn", other)
		s.Empty(story(one.Steps, other), "or by the first")
		before, err := tableplay.ViewFor(one.Data, other)
		s.Require().NoError(err)
		after, err := tableplay.ViewFor(two.Data, other)
		s.Require().NoError(err)
		s.Equal(marshal(s.T(), before), marshal(s.T(), after), "viewer %q reads the same table after one turn and after two", other)
	}
}

// TestASecondSpottedStepIsAsPublicAsTheFirst: the step a spotter is told on a
// second turn carries the public sight, as the first does.
func (s *WatchSuite) TestASecondSpottedStepIsAsPublicAsTheFirst() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	watched, err := s.watch(data, "bo", c)
	s.Require().NoError(err)
	one, err := s.turn(watched.Data, c)
	s.Require().NoError(err)
	two, err := s.turnAt(one.Data, c, 1, 4)
	s.Require().NoError(err)

	first, second := stepOf(one.Steps, tableplay.StepSpotted), stepOf(two.Steps, tableplay.StepSpotted)
	s.Require().NotNil(first)
	s.Require().NotNil(second)
	public, err := tableplay.ViewFor(two.Data, "")
	s.Require().NoError(err)
	s.Equal(marshal(s.T(), public), marshal(s.T(), second.View), "the second spotted view is the public sight")
	for _, seat := range second.View.Hand.Seats {
		s.False(seat.Watching, "no flag of the spotter's")
		s.False(seat.Turned)
		s.Nil(seat.TurnsLeft)
		s.Nil(seat.Rolled, "and no face")
	}
	s.Equal(first.Shareable, second.Shareable)
}

func (s *WatchSuite) TestANegativeLimitIsRefused() {
	settings := messHall()
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn", UsesPerHand: -1}}
	settings.Cheats = []string{"Palm"}
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)
}
