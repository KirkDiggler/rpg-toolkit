// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// TestALeaverIsToldNothingMoreAndNotScored is the one deliberate change in play
// (review of PR 2870, finding 1): the old table read the seats as they were at
// the start of the verb, so a player who left in a verb that went on to play a
// guard was still told his `cupped` step and scored at a compare. Someone who
// has left the table is told nothing more and is not scored.
func (s *GuardTurnSuite) TestALeaverIsToldNothingMoreAndNotScored() {
	settings := s.settings(nil)
	data := newTable(s.T(), settings, "ana", "bo")
	data.Button = "ana" // ana acts first, then the guards
	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Out: true})
	s.Require().NoError(err)
	c := s.checker()
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: out.Data, Member: "ana", Host: tableplay.HostOf(c, doorFor(out.Data, map[string]int{"ana": 1000, "bo": 1000}), nil), Roller: newRoller(s.T()), Teller: teller("sly"),
	})
	s.Require().NoError(err)
	s.Require().Equal("ana", mustView(dealt.Data).Hand.Active, "the guards wait behind ana")
	s.Empty(c.passed)

	left, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: dealt.Data, Member: "ana",
		Roller: newRoller(s.T(), join(turnedRoll(), []rollCall{{5, 6, []int{3, 3, 3, 3, 3}, nil}})...),
		Teller: teller("sly"),
	})
	s.Require().NoError(err)

	cupped := stepsOf(left.Steps, tableplay.StepCupped)
	s.Require().NotEmpty(cupped, "guard-a's roll went under the cup")
	s.Contains(cupped[0].Told, "bo", "positive first: a seat still at the table is told")
	s.NotContains(cupped[0].Told, "ana", "the leaver is not")
	compared := stepsOf(left.Steps, tableplay.StepCompared)
	s.Require().Len(compared, 1, "guard-a turned a die")
	var scored []string
	for _, sc := range compared[0].Scores {
		scored = append(scored, sc.Member)
	}
	s.Contains(scored, "bo", "positive first: a seat still at the table is scored")
	s.NotContains(scored, "ana", "the leaver is not scored")
	s.NotContains(c.passed, "ana", "and no draw is taken for her")
	s.Contains(c.passed, "bo")
	for _, st := range left.Steps {
		if st.Kind == tableplay.StepSpotted {
			s.NotEqual("ana", st.Spotter)
		}
	}
}

// TestTheButtonGoesToTheSeatThatTakesTheLeaversPlace pins who gets the button
// when its holder leaves: the seat that takes the leaver's index in table order,
// as play/tablegame's Leave gave it, and the first seat when the holder sat last.
func TestTheButtonGoesToTheSeatThatTakesTheLeaversPlace(t *testing.T) {
	for _, tc := range []struct {
		name, holder, leaver, next string
	}{
		{"a middle seat passes it to the seat after", "ana", "ana", "bo"},
		{"the seat that sat last wraps to the first", "bo", "bo", "guard-a"},
		{"the first seat passes it to the second", "guard-a", "guard-a", "guard-b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := newTable(t, messHall(), "ana", "bo") // table order: guard-a guard-b ana bo
			data.Button = core.EntityID(tc.holder)
			out, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: tc.leaver, Roller: newRoller(t)})
			require.NoError(t, err)
			require.Equal(t, core.EntityID(tc.next), out.Data.Button)
			var moved []string
			for _, st := range out.Steps {
				if st.Kind == tableplay.StepButton {
					moved = append(moved, st.Seat)
				}
			}
			require.Equal(t, []string{tc.next}, moved, "one button step, naming the seat")
			require.False(t, slices.Contains(out.Data.Seats, core.EntityID(tc.leaver)))
		})
	}
	// positive first: a leaver who does not hold the button moves nothing.
	data := newTable(t, messHall(), "ana", "bo")
	out, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Roller: newRoller(t)})
	require.NoError(t, err)
	require.Equal(t, data.Button, out.Data.Button)
	require.NotContains(t, kinds(out.Steps), tableplay.StepButton)
}

// TestASavedSittingBetweenHandsHoldsNoPerHandState: a guard watches, the hand
// settles, and the saved game holds no once-a-hand mark and every per-hand score
// at its start, as if nobody had watched.
func TestASavedSittingBetweenHandsHoldsNoPerHandState(t *testing.T) {
	c := newChecker(t)
	c.totals["guard-a|perception"] = []int{9}
	tell := answering("guard-a", tableplay.MomentDealt, `{"watch":true}`)
	data := newTable(t, messHall(), "ana")
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(c, doorFor(data, map[string]int{"ana": 100}), nil), Roller: threes{}, Teller: tell,
	})
	require.NoError(t, err)
	// positive first: in the open hand the guard's watch is held, by the game too.
	require.Contains(t, dealt.Data.WatchRolls, "guard-a")
	score, err := engineOf(t, dealt.Data).Score("watch", "guard-a")
	require.NoError(t, err)
	require.Equal(t, 9, score)
	require.NotEmpty(t, dealt.Data.Play.Game.Made)

	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: dealt.Data, Member: "ana", Roller: threes{}})
	require.NoError(t, err)
	rolled.Data = showIt(t, rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: keepAll(), Roller: threes{}, Teller: tell})
	require.NoError(t, err)
	require.Nil(t, kept.Data.Play.Board, "the hand settled")

	require.Empty(t, kept.Data.Play.Game.Made, "no once-a-hand mark is saved")
	score, err = engineOf(t, kept.Data).Score("watch", "guard-a")
	require.NoError(t, err)
	require.Equal(t, 0, score, "the per-hand score is back at its start")
	require.Nil(t, kept.Data.WatchRolls)
}

// TestACupWithNoHandOpenIsRefused: a cup is the table's only while a hand is
// open, so a sitting between hands that holds one is refused by name.
func (s *WatchSuite) TestACupWithNoHandOpenIsRefused() {
	between := newTable(s.T(), messHall(), "ana")
	_, err := tableplay.ViewOf(between, allKinds)
	s.Require().NoError(err, "positive first: a table between hands loads")

	bad := cloneSitting(s.T(), between)
	bad.Cup = &tableplay.Cup{Seat: "ana"}
	_, err = tableplay.ViewOf(bad, allKinds)
	s.Require().ErrorIs(err, tablegame.ErrInvalidData)
	s.Require().ErrorContains(err, "a cup is recorded, and no hand is open")
}

// TestTheRefusalsOfAKeepKeepTheTablesOwnWords: the sentinels and the sentences
// are what the table always said.
func (s *HandSuite) TestTheRefusalsOfAKeepKeepTheTablesOwnWords() {
	data, _ := dealtAna(s.T())
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil})})
	s.Require().NoError(err)
	shown := showIt(s.T(), rolled.Data, "ana")
	keep := func(picks ...int) error {
		_, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: shown, Member: "ana", Picks: picks, Roller: newRoller(s.T())})
		return err
	}
	s.Require().NoError(keep(0), "positive first: one die is a keep")

	err = keep()
	s.Require().ErrorIs(err, tablegame.ErrKeepTooFew)
	s.Equal("tableplay: must keep more dice: kept 0, need at least 1", err.Error())
	err = keep(5)
	s.Require().ErrorIs(err, tablegame.ErrBadPick)
	s.Equal("tableplay: invalid pick: index 5 of 5 faces showing", err.Error())
	err = keep(-1)
	s.Equal("tableplay: invalid pick: index -1 of 5 faces showing", err.Error())
	err = keep(2, 2)
	s.Require().ErrorIs(err, tablegame.ErrBadPick)
	s.Equal("tableplay: invalid pick: index 2 picked twice", err.Error())
}

// TestTheRefusalsOfATurnKeepTheTablesOwnWords: a turn of a die that is not there,
// or to a face the die lacks, says what the table always said.
func (s *WatchSuite) TestTheRefusalsOfATurnKeepTheTablesOwnWords() {
	data, c := s.scene([]string{"ana", "bo"}, limit(2))
	_, err := s.turnAt(data, c, 0, 3)
	s.Require().NoError(err, "positive first: a die under the cup, a face it has")
	_, err = s.turnAt(data, c, 9, 3)
	s.Require().ErrorIs(err, tablegame.ErrBadPick)
	s.Equal("tableplay: invalid pick: index 9 of 5 in rolled", err.Error())
	_, err = s.turnAt(data, c, 0, 9)
	s.Require().ErrorIs(err, tablegame.ErrBadFace)
	s.Equal("tableplay: face out of range: 9 is outside 1..6", err.Error())
}
