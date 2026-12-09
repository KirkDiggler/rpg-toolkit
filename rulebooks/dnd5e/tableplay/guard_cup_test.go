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
	var top map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal(raw, &top))
	s.NotContains(top, "cup", "the saved sitting holds no cup of the table's")
	// and, as strongly as "no cup anywhere" was: no player's cup place on the
	// board holds a piece, and no seat of the hand is under the cup.
	s.Require().NotNil(data.Play.Board)
	places := 0
	for _, player := range data.Play.Board.Players {
		for _, place := range player.Places {
			if place.Place == "cup" {
				places++
				s.Empty(place.Pieces, "%s's cup place holds nothing", player.Player)
			}
		}
	}
	s.Positive(places, "the board has cup places to look in")
	for _, seat := range mustView(data).Hand.Seats {
		s.False(seat.UnderCup, seat.Member)
	}
	var loaded tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &loaded))
	s.Equal(string(raw), marshal(s.T(), loaded), "load and save: byte-identical")

	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: loaded, Member: "ana", At: rolledAt, Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil})})
	s.Require().NoError(err, "the hand goes on from the loaded sitting")
	s.NotEmpty(out.Steps)
}
