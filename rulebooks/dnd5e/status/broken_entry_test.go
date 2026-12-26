// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// BrokenEntrySuite covers a world entry that is on the list and does not
// compile: every door that gives it or asks about giving it fails loudly
// with ErrBroken, what it would compile to beside itself is not had, and
// one already held loads inert as broken.
type BrokenEntrySuite struct {
	suite.Suite
	game *status.Game
}

func TestBrokenEntrySuite(t *testing.T) { suite.Run(t, new(BrokenEntrySuite)) }

const (
	// brokenDoc changes nothing and says nothing of its end.
	brokenDoc = `{"name":"Broken","again":"refused"}`
	// brokenKeptDoc is kept by its giver and names a word the compiler refuses.
	brokenKeptDoc = `{"name":"Broken blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"dawn"}],"again":"refused"}`
	brokenWords   = `world status "broken": status: not a status this engine can run: a status that changes nothing needs an end: write maintenance, what ends it`
)

func (s *BrokenEntrySuite) SetupTest() {
	var err error
	s.game, err = status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"broken":          json.RawMessage(brokenDoc),
		"broken-blessing": json.RawMessage(brokenKeptDoc),
		"kathys-blessing": json.RawMessage(plainBlessingDoc),
		"warm":            json.RawMessage(`{"name":"Warm","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`),
	})
	s.Require().NoError(err)
}

// brokenLoudly asserts err is a broken entry's refusal and not a status
// missing from the list.
func (s *BrokenEntrySuite) brokenLoudly(err error, door string) {
	s.Require().Error(err, door)
	s.ErrorIs(err, status.ErrBroken, door)
	s.NotErrorIs(err, status.ErrNotInGame, door)
	s.NotErrorIs(err, status.ErrNothingGiven, door)
}

func (s *BrokenEntrySuite) TestABrokenEntryIsHadAndItsRecordIsNot() {
	s.True(s.game.Has("broken"), "the entry is on the list: a giving of it is made and fails")
	s.True(s.game.Has("broken-blessing"))
	s.False(s.game.Has("broken-blessing"+status.KeptSuffix), "what it would compile to is not known")
	s.False(s.game.Has("broken" + status.TouchedSuffix))
	s.True(s.game.Has("kathys-blessing"+status.KeptSuffix), "a kept entry that compiles has its record")
}

func (s *BrokenEntrySuite) TestABrokenEntryKeepsNoRecord() {
	record, kept := s.game.KeptRecordOf("broken-blessing")
	s.False(kept)
	s.Empty(record)

	record, kept = s.game.KeptRecordOf("kathys-blessing")
	s.True(kept)
	s.Equal("kathys-blessing"+status.KeptSuffix, record)
}

func (s *BrokenEntrySuite) TestGivingABrokenEntryFailsLoudly() {
	_, err := s.game.Give(&status.GiveInput{ID: "broken"})

	s.brokenLoudly(err, "give")
	s.ErrorIs(err, status.ErrCannotRead)
	s.Equal(brokenWords, err.Error())
}

func (s *BrokenEntrySuite) TestGivingABrokenEntrysRecordFailsLoudly() {
	_, err := s.game.Give(&status.GiveInput{ID: "broken-blessing" + status.KeptSuffix})

	s.brokenLoudly(err, "give the record")
}

func (s *BrokenEntrySuite) TestAskingWhetherABrokenEntryIsRefusedFailsLoudly() {
	for name, held := range map[string][]status.Data{"holding nothing": nil, "holding another": {{ID: "warm"}}} {
		words, refused, err := s.game.RefusesGiving(held, "broken")

		s.brokenLoudly(err, name)
		s.False(refused, name)
		s.Empty(words, name)
	}
}

func (s *BrokenEntrySuite) TestEveryOtherDoorFailsLoudly() {
	_, err := s.game.ForPlaces("broken")
	s.brokenLoudly(err, "for places")

	_, err = s.game.AgainOf("broken")
	s.brokenLoudly(err, "again of")

	_, err = s.game.SayGiven("broken")
	s.brokenLoudly(err, "say given")
}

func (s *BrokenEntrySuite) TestAnEntryNotOnTheListIsNotBroken() {
	_, err := s.game.Give(&status.GiveInput{ID: "absent"})

	s.Require().ErrorIs(err, status.ErrNotInGame)
	s.NotErrorIs(err, status.ErrBroken)
}

func (s *BrokenEntrySuite) TestABrokenEntryAlreadyHeldLoadsInertAsBroken() {
	for _, id := range []string{"broken", "broken-blessing" + status.KeptSuffix} {
		out, err := s.game.Load(&status.LoadInput{Saved: status.Data{ID: id}})
		s.Require().NoError(err, id)

		why, inert := status.InertOf(out.Status)
		s.True(inert, id)
		s.Equal(status.InertBroken, why, id)
	}
	s.Empty(s.game.Unknown([]status.Data{{ID: "broken"}}), "a broken entry is the game's, not unknown")

	_, rows, err := s.game.ReadSheetOf([]status.Data{{ID: "broken"}}, status.SheetFacts{})
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	s.Equal(status.InertBroken, rows[0].Inert)
}

func (s *BrokenEntrySuite) TestAHeldBrokenEntryRefusesNothing() {
	words, refused, err := s.game.RefusesGiving([]status.Data{{ID: "broken"}}, "warm")

	s.Require().NoError(err, "it is inert: it adds nothing and stops nothing")
	s.False(refused)
	s.Empty(words)
}
