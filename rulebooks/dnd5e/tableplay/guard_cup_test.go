// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// GuardCupSuite is part 3 of rpg-project#1562, the tableplay half (ruling 18:
// "Yes they should look identical"): every guard's roll goes under the cup, as
// a player's does, whether or not his way would turn it.
type GuardCupSuite struct{ suite.Suite }

func TestGuardCupSuite(t *testing.T) { suite.Run(t, new(GuardCupSuite)) }

func (s *GuardCupSuite) TestEveryGuardRollGoesUnderTheCup() {
	_, out := dealtAna(s.T())
	var guardRolls int
	for i, st := range out.Steps {
		if st.Kind != tableplay.StepRolled {
			continue
		}
		guardRolls++
		rolled, cupped, shown := out.Steps[i], out.Steps[i+1], out.Steps[i+2]
		s.Equal([]tableplay.StepKind{tableplay.StepRolled, tableplay.StepCupped, tableplay.StepShown},
			[]tableplay.StepKind{rolled.Kind, cupped.Kind, shown.Kind}, "the same three steps a player's roll makes, in order")
		// the guard's own step carries the faces, and his own view too.
		s.Equal([]string{st.Seat}, rolled.Told)
		s.NotEmpty(rolled.Faces)
		for _, seat := range rolled.View.Hand.Seats {
			if seat.Member == st.Seat {
				s.NotEmpty(seat.Rolled, "his own step shows his faces")
			}
		}
		// the table is told a roll is down, and its view hides the faces.
		s.Empty(cupped.Faces)
		s.NotContains(cupped.Told, st.Seat)
		for _, seat := range cupped.View.Hand.Seats {
			if seat.Member == st.Seat {
				s.Nil(seat.Rolled, "the cupped view holds no faces")
				s.True(seat.UnderCup)
			}
		}
		// then shown to everyone, at once.
		s.Empty(shown.Told)
		s.Equal(rolled.Faces, shown.Faces)
		s.False(shown.Slow)
		for _, seat := range shown.View.Hand.Seats {
			s.False(seat.UnderCup, "the cup is up")
		}
	}
	s.Equal(8, guardRolls, "both guards rolled four times")
}

// What a player is told of a guard's roll is exactly what he is told of a
// player's: the same steps in the same order, a roll down then a roll shown.
func (s *GuardCupSuite) TestAGuardsRollLooksLikeAPlayersToTheTable() {
	_, out := dealtAna(s.T())
	table := story(out.Steps, "ana")
	var guard []tableplay.StepKind
	for i, st := range table {
		if st.Seat == "guard-a" && st.Kind == tableplay.StepCupped {
			guard = append(guard, table[i].Kind, table[i+1].Kind)
			break
		}
	}
	s.Equal([]tableplay.StepKind{tableplay.StepCupped, tableplay.StepShown}, guard)
	s.NotContains(kindsOf(story(out.Steps, "ana")), tableplay.StepRolled, "the table is never told a guard's faces before they are shown")
}

// A sitting saved mid-hand has no cup in it: the guard's cup is lifted inside
// the move, and the saved bytes hold nothing new.
func (s *GuardCupSuite) TestASittingSavedMidHandLoadsAndContinues() {
	data, out := dealtAna(s.T())
	s.Nil(data.Cup)
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	s.NotContains(string(raw), `"cup"`)
	var loaded tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &loaded))
	s.Equal(string(raw), marshal(s.T(), loaded), "load and save: byte-identical")

	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: loaded, Member: "ana", At: rolledAt, Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil}),
	})
	s.Require().NoError(err, "the hand goes on from the loaded sitting")
	s.NotEmpty(out.Steps)
}

// Owed from 2803's review: FoldSeat, Unseat and Leave each refuse a table whose
// game defines a watching way when no Checker is given, as their first act: no
// die is rolled, and the sitting is byte-identical. The watching guard is NOT
// the first to act: two hands in, guard-a (who never watches) plays on after
// ana and then guard-b (who always does), so without the check guard-a's dice
// would be rolled before the refusal.
func (s *GuardCupSuite) holdingTheTurn() (tableplay.SittingData, map[string]tableplay.Way, *GuardWatchSuite) {
	w := &GuardWatchSuite{}
	w.SetT(s.T())
	settings, per := w.guardBWatches()
	settings.Seats = append(settings.Seats, tableplay.GuardSeat{Member: "guard-c", Purse: settings.Seats[0].Purse})
	data := newTable(s.T(), settings, "ana")
	play := func() tableplay.SittingData {
		out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: threes{}, Decider: w.decider(per), Checker: w.checker(),
		})
		s.Require().NoError(err)
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: out.Data, Member: "ana", Roller: threes{}})
		s.Require().NoError(err)

		return showIt(s.T(), rolled.Data, "ana")
	}
	for range 2 {
		kept, err := tableplay.Keep(ctx(), &tableplay.KeepInput{
			Data: play(), Member: "ana", Picks: keepAll(), Roller: threes{}, Decider: w.decider(per), Checker: w.checker(),
		})
		s.Require().NoError(err)
		data = kept.Data
	}

	return play(), per, w
}

func (s *GuardCupSuite) TestFoldSeatLeaveAndUnseatWithNoCheckerRollNothing() {
	data, per, w := s.holdingTheTurn()
	before := marshal(s.T(), data)
	verbs := map[string]func(r tableplay.Roller, c tableplay.Checker) error{
		"FoldSeat": func(r tableplay.Roller, c tableplay.Checker) error {
			_, err := tableplay.FoldSeat(ctx(), &tableplay.FoldSeatInput{Data: data, Member: "ana", Roller: r, Decider: w.decider(per), Checker: c})
			return err
		},
		"Leave": func(r tableplay.Roller, c tableplay.Checker) error {
			_, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "ana", Roller: r, Decider: w.decider(per), Checker: c})
			return err
		},
		"Unseat": func(r tableplay.Roller, c tableplay.Checker) error {
			_, err := tableplay.Unseat(ctx(), &tableplay.UnseatInput{Data: data, Member: "ana", Roller: r, Decider: w.decider(per), Checker: c})
			return err
		},
	}
	for _, name := range []string{"FoldSeat", "Leave", "Unseat"} {
		s.Run(name, func() {
			c := w.checker()
			played := &countingRoller{}
			s.Require().NoError(verbs[name](played, c), "positive first: with a Checker the verb plays the guards on")
			s.Positive(played.calls, "guard-a's dice were rolled")
			s.True(w.watched(c, "guard-b"), "and the watcher rolled his Perception")

			r := &countingRoller{}
			err := verbs[name](r, nil)
			s.Require().ErrorIs(err, tableplay.ErrNilInput)
			s.Contains(err.Error(), "which watches, and no Checker was given")
			s.Zero(r.calls, "no die was rolled")
			s.Equal(before, marshal(s.T(), data), "the sitting is byte-identical")
		})
	}
}
