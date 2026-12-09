// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type CupSuite struct{ suite.Suite }

func TestCupSuite(t *testing.T) { suite.Run(t, new(CupSuite)) }

var rolledAt = time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)

// beatOf is the guards' table with a beat of the given seconds (the lead's
// placeholder is 3), after ana has taken a seat and been dealt in.
func (s *CupSuite) beatOf(seconds int) tableplay.SittingData {
	settings := messHall()
	settings.Game.RollBeatSeconds = seconds
	data := newTable(s.T(), settings, "ana")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: roller,
	})
	s.Require().NoError(err)
	return out.Data
}

// rolled has ana roll under the cup at rolledAt.
func (s *CupSuite) rolled(data tableplay.SittingData) *tableplay.RollOutput {
	out, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt,
		Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil}),
	})
	s.Require().NoError(err)
	return out
}

func (s *CupSuite) show(data tableplay.SittingData, after time.Duration) (*tableplay.ShowOutput, error) {
	return tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt.Add(after)})
}

// story is what member is told, in order: a step with no audience is told to
// everyone.
func story(steps []tableplay.Step, member string) []tableplay.Step {
	var out []tableplay.Step
	for _, st := range steps {
		if st.RecordOnly {
			continue // a record-only step is told to no one
		}
		if len(st.Told) == 0 || slices.Contains(st.Told, member) {
			out = append(out, st)
		}
	}
	return out
}

func kindsOf(steps []tableplay.Step) []tableplay.StepKind {
	out := []tableplay.StepKind{}
	for _, st := range steps {
		out = append(out, st.Kind)
	}
	return out
}

func (s *CupSuite) TestAPlayersRollIsToldOnlyToTheRoller() {
	out := s.rolled(s.beatOf(3))

	hers := story(out.Steps, "ana")
	s.Require().Equal([]tableplay.StepKind{tableplay.StepRolled}, kindsOf(hers))
	s.Equal([]int{3, 3, 3, 1, 1}, hers[0].Faces)
	s.Equal([]string{"ana"}, hers[0].Told)

	// then the others: no rolled step reaches them.
	for _, other := range []string{"guard-a", "guard-b"} {
		s.NotContains(kindsOf(story(out.Steps, other)), tableplay.StepRolled, other)
	}
}

func (s *CupSuite) TestTheOthersAreToldACupIsDown() {
	out := s.rolled(s.beatOf(3))

	s.Require().Len(out.Steps, 2)
	cupped := out.Steps[1]
	s.Equal(tableplay.StepCupped, cupped.Kind)
	s.Equal("ana", cupped.Seat)
	s.Equal([]string{"guard-a", "guard-b"}, cupped.Told)
	s.Nil(cupped.Faces)

	seat := cupped.View.Hand.Seats[2]
	s.Equal("ana", seat.Member)
	s.True(seat.UnderCup, "the cup is down")
	s.Nil(seat.Rolled, "and no face shows")
	s.True(out.Steps[0].View.Hand.Seats[2].UnderCup)
	s.Equal([]int{3, 3, 3, 1, 1}, out.Steps[0].View.Hand.Seats[2].Rolled, "the roller's own step shows her faces")
}

func (s *CupSuite) TestShowBeforeTheBeatIsRefusedAndChangesNothing() {
	down := s.rolled(s.beatOf(3)).Data
	before := marshal(s.T(), down)

	shown, err := s.show(down, 3*time.Second)
	s.Require().NoError(err, "exactly the beat is accepted")
	s.NotNil(shown)

	out, err := s.show(down, 2*time.Second)
	s.Require().ErrorIs(err, tableplay.ErrBeatNotPassed)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), down))
}

func (s *CupSuite) TestShowAfterTheBeatIsPublic() {
	down := s.rolled(s.beatOf(3)).Data

	out, err := s.show(down, 3*time.Second)
	s.Require().NoError(err)
	s.Require().Len(out.Steps, 1)
	shown := out.Steps[0]
	s.Equal(tableplay.StepShown, shown.Kind)
	s.Equal("ana", shown.Seat)
	s.Equal([]int{3, 3, 3, 1, 1}, shown.Faces)
	s.False(shown.Slow)
	s.Empty(shown.Told, "told to the whole table")
	s.Nil(out.Data.Cup)
	seat := shown.View.Hand.Seats[2]
	s.False(seat.UnderCup)
	s.Equal([]int{3, 3, 3, 1, 1}, seat.Rolled, "the faces are in front of the table")

	// both stories hold the same step.
	for _, m := range []string{"ana", "guard-a"} {
		s.Equal([]tableplay.StepKind{tableplay.StepShown}, kindsOf(story(out.Steps, m)), m)
	}
}

func (s *CupSuite) TestALateShowIsSlow() {
	down := s.rolled(s.beatOf(3)).Data

	inside, err := s.show(down, 6*time.Second)
	s.Require().NoError(err)
	s.False(inside.Steps[0].Slow, "twice the beat exactly is not late")

	late, err := s.show(down, 6*time.Second+time.Millisecond)
	s.Require().NoError(err)
	s.True(late.Steps[0].Slow)
	s.Contains(marshal(s.T(), late.Steps[0]), `"slow":true`)
	s.NotContains(marshal(s.T(), inside.Steps[0]), `"slow"`)
}

func (s *CupSuite) TestAGameWithNoBeatIsNeverSlow() {
	slowAt := func(beat int) bool {
		down := s.rolled(s.beatOf(beat)).Data
		out, err := s.show(down, 7*time.Second)
		s.Require().NoError(err)
		return out.Steps[0].Slow
	}
	s.True(slowAt(3), "with a beat of 3, seven seconds is late")
	s.False(slowAt(0), "with no beat there is nothing to be late for")
}

func (s *CupSuite) TestAGameWithNoBeatNeverRefusesAShowAsEarly() {
	early := func(beat int) error {
		down := s.rolled(s.beatOf(beat)).Data
		_, err := s.show(down, -time.Second)
		return err
	}
	s.Require().ErrorIs(early(3), tableplay.ErrBeatNotPassed, "with a beat, an early show is refused")
	s.Require().NoError(early(0), "with no beat there is no early")
}

func (s *CupSuite) TestKeepUnderTheCupIsRefused() {
	down := s.rolled(s.beatOf(3)).Data
	shown, err := s.show(down, 3*time.Second)
	s.Require().NoError(err)
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: shown.Data, Member: "ana", Picks: keepAll(), Roller: newRoller(s.T())})
	s.Require().NoError(err, "after the show a keep is taken")
	s.NotNil(kept)

	before := marshal(s.T(), down)
	out, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down, Member: "ana", Picks: keepAll(), Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNotShown)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), down))
}

func (s *CupSuite) TestRollUnderTheCupRollsNothing() {
	down := s.rolled(s.beatOf(3)).Data

	// the empty roller fails the test on any call.
	out, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down, Member: "ana", At: rolledAt.Add(time.Second), Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNotShown)
	s.Nil(out)
}

// A guard's roll waits under his cup like a player's (ruling 33): the deal that
// passes him the turn rolls his first roll and stops. Rewritten on purpose from
// TestAGuardRollsAndShowsAtOnce, which pinned the old rule that a guard shows
// at once and no sitting holds his cup.
func (s *CupSuite) TestAGuardShowsOnlyWhenPlayedOnAfterTheWait() {
	data := newTable(s.T(), messHall(), "ana")
	roller := newRoller(s.T(), guardAFour()[0])
	deal, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: roller,
	})
	s.Require().NoError(err)

	rolls := 0
	for i, st := range deal.Steps {
		if st.Kind != tableplay.StepRolled {
			continue
		}
		rolls++
		s.NotEmpty(st.Faces)
		s.Equal([]string{st.Seat}, st.Told, "a guard's roll is told to him alone, so in effect the record")
		s.Equal(tableplay.StepCupped, deal.Steps[i+1].Kind)
		s.Empty(deal.Steps[i+1].Faces, "the table is not told the faces")
		s.NotContains(deal.Steps[i+1].Told, st.Seat, "told to every other seat")
	}
	s.Equal(1, rolls, "only the first guard's first roll is down: the table waits")
	s.NotContains(kindsOf(deal.Steps), tableplay.StepShown, "nothing is shown before the wait has passed")
	s.Require().NotNil(deal.Data.Cup, "a saved sitting holds a guard's cup")
	s.Equal("guard-a", deal.Data.Cup.Seat)
}

func (s *CupSuite) TestLeavingUnderTheCupClearsIt() {
	down := s.rolled(s.beatOf(3)).Data
	s.Require().NotNil(down.Cup)
	s.Equal("ana", down.Cup.Seat)
	s.Equal(rolledAt, down.Cup.RolledAt)

	out, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down, Member: "ana", Roller: newRoller(s.T())})
	s.Require().NoError(err)
	s.Nil(out.Data.Cup)
}

func (s *CupSuite) TestLeavingUnderTheCupWhileTheHandGoesOnClearsIt() {
	data := newTable(s.T(), messHall(), "ana", "bo")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	down := s.rolledWith(dealt.Data, threes{}).Data
	s.Require().NotNil(down.Cup)

	left, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)
	s.NotNil(mustView(left.Data).Hand, "bo is still to play: the hand goes on")
	s.Nil(left.Data.Cup)
}

func (s *CupSuite) TestTheCupIsClearedWhenTheHandCloses() {
	// a hand of ana and bo alone (the guards could not cover), with ana's roll
	// under the cup: bo leaving closes it, and the cup must not outlive it.
	settings := messHall()
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.FromCopper(0) // the guards cannot cover the stake
	}
	data := newTable(s.T(), settings, "ana", "bo")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	data = s.rolledWith(dealt.Data, threes{}).Data
	s.Require().NotNil(data.Cup)

	left, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Roller: threes{}})
	s.Require().NoError(err)
	s.Nil(mustView(left.Data).Hand, "the hand closed")
	s.Equal(1, left.Data.Hands)
	s.Nil(left.Data.Cup)
}

func (s *CupSuite) rolledWith(data tableplay.SittingData, roller tableplay.Roller) *tableplay.RollOutput {
	out, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt, Roller: roller})
	s.Require().NoError(err)
	return out
}

func (s *CupSuite) TestViewForHidesOnlyOthersFaces() {
	data := s.rolled(s.beatOf(3)).Data

	hers, err := tableplay.ViewFor(data, "ana", allKinds)
	s.Require().NoError(err)
	s.True(hers.Hand.Seats[2].UnderCup)
	s.Equal([]int{3, 3, 3, 1, 1}, hers.Hand.Seats[2].Rolled)

	theirs, err := tableplay.ViewFor(data, "guard-a", allKinds)
	s.Require().NoError(err)
	s.True(theirs.Hand.Seats[2].UnderCup, "the cup is down for them too")
	s.Nil(theirs.Hand.Seats[2].Rolled)
	s.Equal(hers.Hand.Seats[0], theirs.Hand.Seats[0], "a guard's kept faces are public")

	whole, err := tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	s.Equal([]int{3, 3, 3, 1, 1}, whole.Hand.Seats[2].Rolled, "ViewOf stays the whole truth")
	// her view is the whole truth plus exactly her own offers.
	s.Equal([]tableplay.OfferedMove{
		{Name: "show", Sends: "show", NotBefore: rolledAt.Add(3 * time.Second)}, {Name: "watch", Sends: "watch"},
		{Name: "sit_out", Sends: "sit_out"}, {Name: "leave", Sends: "leave"},
	}, hers.Offered, "her go's moves, then the table's own")
	hers.Offered = nil
	s.Equal(hers, whole)
}

func (s *CupSuite) TestACupSurvivesARoundTrip() {
	data := s.rolled(s.beatOf(3)).Data
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Require().Equal(data, back)

	a, err := s.show(data, 4*time.Second)
	s.Require().NoError(err)
	b, err := s.show(back, 4*time.Second)
	s.Require().NoError(err)
	s.Equal(a, b)
}

func (s *CupSuite) TestABeatOfZeroShowsAtOnce() {
	down := s.rolled(s.beatOf(0)).Data

	out, err := s.show(down, 0)
	s.Require().NoError(err)
	s.Equal(tableplay.StepShown, out.Steps[0].Kind)
	s.False(out.Steps[0].Slow)
}

func (s *CupSuite) TestAShowWithNoCupIsRefused() {
	data := s.beatOf(3)
	before := marshal(s.T(), data)

	out, err := s.show(data, time.Hour)
	s.Require().ErrorIs(err, tableplay.ErrNoCup)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))

	down := s.rolled(data).Data
	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down, Member: "guard-a", At: rolledAt.Add(time.Hour)})
	s.Require().ErrorIs(err, tableplay.ErrGuardSeat)
	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down, Member: "zed", At: rolledAt.Add(time.Hour)})
	s.Require().ErrorIs(err, tableplay.ErrNotSeated)
	_, err = tableplay.Show(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
}

func (s *CupSuite) TestSomeoneElseCannotShowAnotherSeatsRoll() {
	settings := messHall()
	data := newTable(s.T(), settings, "ana", "bo")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	down := s.rolledWith(dealt.Data, threes{}).Data

	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: down, Member: "bo", At: rolledAt.Add(time.Hour)})
	s.Require().ErrorIs(err, tableplay.ErrNoCup)
}

func (s *CupSuite) TestANegativeBeatIsRefused() {
	settings := messHall()
	settings.Game.RollBeatSeconds = -1
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)

	settings.Game.RollBeatSeconds = 3
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	s.Require().NoError(err, "a positive beat is accepted")
	s.Contains(marshal(s.T(), out.Data.Settings.Game), `"roll_beat_seconds":3`)
}

// TestAGuardShowsAtOnceWhateverTheBeat: the beat is the table's rule on a
// PLAYER's own Show (ruling A, rpg-project#1625); a guard rolls, shows and keeps
// in one verb whatever the game's beat is. TestAGuardRollsAndShowsAtOnce plays
// a game with no beat, where asking the guard to wait would pass unseen; this
// one writes a beat of three seconds.
func (s *CupSuite) TestAGuardShowsAtOnceWhateverTheBeat() {
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	data := newTable(s.T(), settings, "ana")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)

	deal, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: roller,
	})

	s.Require().NoError(err, "no guard waits for a beat")
	roller.assertDone()
	shown := 0
	for i, st := range deal.Steps {
		if st.Kind != tableplay.StepShown {
			continue
		}
		shown++
		s.Equal(tableplay.StepCupped, deal.Steps[i-1].Kind, "rolled, cupped, then shown")
		s.False(st.Slow, "a guard's show is never slow")
	}
	s.Equal(8, shown, "both guards showed each of four rolls")
	s.Nil(deal.Data.Cup, "no sitting holds a guard's cup")

	// positive first: a PLAYER's show in the same game still waits for its beat.
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: deal.Data, Member: "ana", At: rolledAt, Roller: newRoller(s.T(), rollCall{5, 6, []int{1, 2, 3, 4, 5}, nil})})
	s.Require().NoError(err)
	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", At: rolledAt})
	s.Require().ErrorIs(err, tableplay.ErrBeatNotPassed, "a player is asked the beat")
}
