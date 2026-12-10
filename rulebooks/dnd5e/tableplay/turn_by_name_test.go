// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S24a. Two face-turning moves at one table. "Slip" and its skill are
// PLACEHOLDERS OF OURS; "Palm" is the scene's own cheat.

// twoCheats is the scene with a second cheat the table allows, rolled with a
// skill of its own so the Checker's ask says which move was made.
func (s *WatchSuite) twoCheats() (tableplay.SittingData, *fakeChecker) {
	data, c := s.scene([]string{"ana", "bo"}, func(st *tableplay.Settings) {
		st.Game.Cheats = append(st.Game.Cheats, tableplay.Cheat{Name: "Slip", Kind: "turn", Skill: "acrobatics"})
		st.Cheats = append(st.Cheats, "Slip")
	})
	c.totals["ana|acrobatics"] = []int{12}

	return data, c
}

func (s *WatchSuite) turnBy(data tableplay.SittingData, c *fakeChecker, move string) (*tableplay.TurnOutput, error) {
	return tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Move: move, Index: 0, Face: 3})
}

func (s *WatchSuite) TestTwoFaceTurningMovesAtOneTableEachIsMadeByItsName() {
	data, c := s.twoCheats()
	_, err := s.turnBy(data, c, "Palm")
	s.Require().NoError(err, "positive first: the first move is made by its name")
	s.Require().Len(c.asks, 1)
	s.Equal("sleight-of-hand", c.asks[0].Skill)

	data, c = s.twoCheats()
	_, err = s.turnBy(data, c, "Slip")
	s.Require().NoError(err)
	s.Require().Len(c.asks, 1)
	s.Equal("acrobatics", c.asks[0].Skill, "the second move is the one made, not the first the table lists")
}

func (s *WatchSuite) TestNoNameWithTwoFaceTurningMovesIsRefusedNamingBoth() {
	data, c := s.twoCheats()
	_, err := s.turnBy(data, c, "")
	s.Require().ErrorIs(err, tableplay.ErrNotOffered)
	for _, name := range []string{"Palm", "Slip"} {
		s.True(strings.Contains(err.Error(), name), "names %s: %v", name, err)
	}
	s.Zero(c.calls(), "refused before any roll")

	single, c1 := s.scene([]string{"ana", "bo"}, nil)
	_, err = s.turnBy(single, c1, "")
	s.NoError(err, "positive: with exactly one such move, no name makes that one")
}

func (s *WatchSuite) TestAMoveTheTableDoesNotAllowIsRefusedByName() {
	data, c := s.twoCheats()
	_, err := s.turnBy(data, c, "Sneeze")
	s.Require().ErrorIs(err, tableplay.ErrCheatNotAllowed)
	s.Contains(err.Error(), "Sneeze")
	s.Zero(c.calls())
}

func (s *WatchSuite) TestTheViewOffersEveryFaceTurningMoveByItsOwnName() {
	single, _ := s.scene([]string{"ana", "bo"}, nil)
	one, err := tableplay.ViewFor(single, "ana", allKinds)
	s.Require().NoError(err)
	var names []string
	for _, o := range one.Offered {
		if o.Sends == "turn" {
			names = append(names, o.Name)
		}
	}
	s.Equal([]string{"Palm"}, names, "positive first: a table with one such move offers it, as before")

	data, _ := s.twoCheats()
	two, err := tableplay.ViewFor(data, "ana", allKinds)
	s.Require().NoError(err)
	skills := map[string]string{}
	for _, o := range two.Offered {
		if o.Sends == "turn" {
			skills[o.Name] = o.Skill
		}
	}
	s.Equal(map[string]string{"Palm": "sleight-of-hand", "Slip": "acrobatics"}, skills, "each is offered by its own name, with its own skill")
}

func (s *WatchSuite) TestASeatThatMadeTheSecondMoveIsTurnedInItsView() {
	data, c := s.twoCheats()
	before, err := tableplay.ViewFor(data, "ana", allKinds)
	s.Require().NoError(err)
	s.False(seatOf(s, before, "ana").Turned, "positive first: ana is in the hand, nothing is turned yet")

	out, err := s.turnBy(data, c, "Slip")
	s.Require().NoError(err)
	after, err := tableplay.ViewFor(out.Data, "ana", allKinds)
	s.Require().NoError(err)
	s.True(seatOf(s, after, "ana").Turned, "the seat turned by the second move, not the first")
}

// A save edited to carry a cheat of a kind the rules skip (placeholder "steal")
// plays exactly as before: judged by the move's verb, it is no face-turning move.
func (s *WatchSuite) withSteal(data tableplay.SittingData) tableplay.SittingData {
	data.Settings.Game.Cheats = append(data.Settings.Game.Cheats, tableplay.Cheat{Name: "Steal", Kind: "steal"})
	data.Settings.Cheats = append(data.Settings.Cheats, "Steal")

	return data
}

func (s *WatchSuite) TestACheatOfAnotherKindIsNoFaceTurningMove() {
	data, c := s.scene([]string{"ana", "bo"}, nil)
	_, err := s.turn(data, c)
	s.Require().NoError(err, "positive first: the unedited sitting turns")

	data, c = s.scene([]string{"ana", "bo"}, nil)
	data = s.withSteal(data)
	view, err := tableplay.ViewFor(data, "ana", allKinds)
	s.Require().NoError(err, "the seat's own view reads")
	var offered []string
	for _, o := range view.Offered {
		if o.Sends == "turn" {
			offered = append(offered, o.Name)
		}
	}
	s.Equal([]string{"Palm"}, offered, "the other cheat is not offered")

	_, err = s.watch(data, "bo", c)
	s.Require().NoError(err, "a watch works")
	_, err = s.turn(data, c)
	s.Require().NoError(err, "a nameless turn is not refused for two moves, and a palm works")

	data, c = s.scene([]string{"ana", "bo"}, nil)
	_, err = s.turnBy(s.withSteal(data), c, "Steal")
	s.Require().ErrorIs(err, tableplay.ErrCheatNotAllowed)
	s.Contains(err.Error(), "Steal")
	s.Zero(c.calls())
}
