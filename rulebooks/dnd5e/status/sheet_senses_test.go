// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SheetSensesSuite holds SheetRead's two sense answers to the one rule: a
// status that takes noticing away leaves passive Perception and sight at
// zero; anything else leaves the sheet's own numbers.
type SheetSensesSuite struct {
	suite.Suite
}

func TestSheetSensesSuite(t *testing.T) { suite.Run(t, new(SheetSensesSuite)) }

func (s *SheetSensesSuite) TestNothingHeldLeavesTheSheetsNumbers() {
	read := status.SheetRead{Cannot: map[effects.Value][]string{}}
	s.Equal(13, read.PassivePerception(13))
	s.Equal(120, read.SightFeet(120))
}

func (s *SheetSensesSuite) TestTheZeroValueLeavesTheSheetsNumbers() {
	var read status.SheetRead
	s.Equal(13, read.PassivePerception(13))
	s.Equal(60, read.SightFeet(60))
}

func (s *SheetSensesSuite) TestCannotNoticeIsZero() {
	read := status.SheetRead{Cannot: map[effects.Value][]string{status.CanNotice: {"asleep"}}}
	s.Zero(read.PassivePerception(13))
	s.Zero(read.SightFeet(120))
}

func (s *SheetSensesSuite) TestAnotherThingTakenLeavesTheSheetsNumbers() {
	read := status.SheetRead{Cannot: map[effects.Value][]string{status.CanMove: {"held"}, status.CanSpeak: {"silenced"}}}
	s.Equal(13, read.PassivePerception(13))
	s.Equal(120, read.SightFeet(120))
}

// Read from a held status end to end: a game's "asleep" takes all four
// things, so the read leaves the creature noticing nothing.
func (s *SheetSensesSuite) TestAHeldStatusThatTakesNoticingIsZero() {
	game, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{asleepAsGo}})
	s.Require().NoError(err)
	given, err := game.Give(&status.GiveInput{ID: "asleep"})
	s.Require().NoError(err)
	data, err := status.ToData(given.Status)
	s.Require().NoError(err)
	held, err := game.LoadHeld([]status.Data{data})
	s.Require().NoError(err)
	read, err := status.ReadSheet(held, status.SheetFacts{Sheet: 10})
	s.Require().NoError(err)

	s.Zero(read.PassivePerception(13))
	s.Zero(read.SightFeet(120))
}
