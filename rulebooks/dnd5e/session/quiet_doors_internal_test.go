// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// QuietDoorsSuite holds every door the session reads a held status through
// for someone other than the rules: a sheet's rows, the held facts the
// encounter is told, a watcher's sighting, and the copies a creature's own
// status-change moments compare. Each asks the verb's WORLD game whether a
// player is told of a copy ([status.Game.QuietHeld], rpg-toolkit#3289), so a
// world status declared told never is left out of every one as the
// rulebook's own quiet statuses are; a told status beside it stays.
type QuietDoorsSuite struct {
	suite.Suite
	game  *status.Game
	saved []status.Data
}

func TestQuietDoorsSuite(t *testing.T) { suite.Run(t, new(QuietDoorsSuite)) }

func (s *QuietDoorsSuite) SetupTest() {
	watched := json.RawMessage(`{"name":"Watched","told":"never","maintenance":[{"ends_on":"rest"}],"again":"refused"}`)
	marked := json.RawMessage(`{"name":"Marked","maintenance":[{"ends_on":"rest"}],"again":"refused"}`)
	game, err := statusGameOf(map[string]json.RawMessage{"watched": watched, "marked": marked})
	s.Require().NoError(err)
	s.Require().True(game.Quiet("watched"), "fixture: the world's status declares told never")
	s.Require().False(game.Quiet("marked"), "fixture: the world's other status is told")
	s.game = game
	s.saved = []status.Data{{ID: "watched"}, {ID: "marked"}, {ID: "yet_to_act"}}
}

// TestASheetListsNoStatusNoPlayerIsToldOf: the rows a sheet shows are the
// world game's ([status.Game.View]). Mutant: the rulebook's game read (the
// world's status then fails to load).
func (s *QuietDoorsSuite) TestASheetListsNoStatusNoPlayerIsToldOf() {
	rows, err := sheetStatusRows(s.game, s.saved)
	s.Require().NoError(err)
	titles := make([]string, 0, len(rows))
	for _, row := range rows {
		titles = append(titles, row.Title)
	}
	s.Equal([]string{"Marked"}, titles)
}

// TestTheHeldFactsNameNoStatusNoPlayerIsToldOf: the statuses the encounter
// is told a sheet holds leave out every quiet copy. Mutant: heldReads not
// asking quietness.
func (s *QuietDoorsSuite) TestTheHeldFactsNameNoStatusNoPlayerIsToldOf() {
	read, err := readStatuses(s.game, s.saved, status.SheetFacts{})
	s.Require().NoError(err)
	reads := read.heldReads()
	s.Equal([]string{"marked"}, reads.statuses)
	s.Empty(reads.heldConditions, "yet_to_act is the rulebook's and quiet")
}

// TestATitleOfAQuietStatusNamesNothing: a status that takes something away is
// shown by its title; a quiet one, which the rulebook lets answer nothing
// today, would be shown as something not shown, its entry kept so what it
// takes stays taken. Mutant: titles not asking quietness.
func (s *QuietDoorsSuite) TestATitleOfAQuietStatusNamesNothing() {
	read, err := readStatuses(s.game, s.saved, status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal([]string{notShown, "Marked"}, read.titles([]string{"watched", "marked"}))
}

// TestASightingCarriesNoStatusNoPlayerIsToldOf: a watcher's sighting of a
// creature's statuses ([equipmentSeam.HeldStatuses]) names no quiet copy.
// Mutant: seenStatuses not asking quietness.
func (s *QuietDoorsSuite) TestASightingCarriesNoStatusNoPlayerIsToldOf() {
	set := seenStatuses(s.game, s.saved)
	s.Require().NotNil(set)
	refs := make([]string, 0, len(set.Statuses))
	for _, seen := range set.Statuses {
		refs = append(refs, seen.StatusRef)
	}
	s.Equal([]string{status.RefOf("marked").String()}, refs)
}

// TestACreatureHearsNoChangeOfAStatusNoPlayerIsToldOf: the copies a
// creature's status-change moments compare ([statusCopies]) hold no quiet
// copy, so yet_to_act coming and going each turn is no change. Mutant:
// statusCopies not asking quietness.
func (s *QuietDoorsSuite) TestACreatureHearsNoChangeOfAStatusNoPlayerIsToldOf() {
	copies, ok := statusCopies(s.game, s.saved)
	s.Require().True(ok)
	ids := make([]string, 0, len(copies))
	for _, held := range copies {
		ids = append(ids, held.id)
	}
	s.Equal([]string{"marked"}, ids)
}
