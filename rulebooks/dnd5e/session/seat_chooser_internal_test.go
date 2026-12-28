// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// SeatChooserSuite is decision Q7 at the seam: who a status's offer is
// answered for without asking.
type SeatChooserSuite struct {
	suite.Suite
	seats   *memorySeats
	chooser resolution.StatusChooser
}

func TestSeatChooserSuite(t *testing.T) { suite.Run(t, new(SeatChooserSuite)) }

func (s *SeatChooserSuite) SetupTest() {
	s.seats = newFakeSeats()
	m := &Manager{seats: s.seats}
	s.chooser = m.statusChooser(&writeScope{session: "sess"})
}

func (s *SeatChooserSuite) choose(audience string) (resolution.Answer, bool) {
	return s.chooser.Choose(context.Background(), resolution.Ask{Audience: audience})
}

// TestAMonstersOfferIsTaken: a creature no seat was ever written for — a
// monster, a world NPC — takes the offer, as the old autofire did.
func (s *SeatChooserSuite) TestAMonstersOfferIsTaken() {
	answer, ok := s.choose("skel-1")
	s.Require().True(ok, "answered without asking")
	s.True(answer.Taken())
}

// TestASeatedPlayerIsAsked: a character seated in this run gets no answer,
// so the call pauses and the player is asked.
func (s *SeatChooserSuite) TestASeatedPlayerIsAsked() {
	s.Require().NoError(s.seats.SaveSeat(context.Background(), &SeatData{Character: "fighter", Session: "sess"}))
	_, ok := s.choose("fighter")
	s.False(ok)
}

// TestAnUnseatedCharacterIsAnsweredForLikeAMonster: a character whose seat
// was cleared, or who sits in another run, is seated by no player here.
func (s *SeatChooserSuite) TestAnUnseatedCharacterIsAnsweredForLikeAMonster() {
	ctx := context.Background()
	s.Require().NoError(s.seats.SaveSeat(ctx, &SeatData{Character: "cleared", Session: ""}))
	s.Require().NoError(s.seats.SaveSeat(ctx, &SeatData{Character: "elsewhere", Session: "other"}))
	for _, id := range []string{"cleared", "elsewhere"} {
		answer, ok := s.choose(id)
		s.Require().True(ok, id)
		s.True(answer.Taken(), id)
	}
}

// TestASeatThatCannotBeReadAsks: a failing seat read gives no answer, so the
// question is posed rather than answered for somebody who may be a player.
func (s *SeatChooserSuite) TestASeatThatCannotBeReadAsks() {
	m := &Manager{seats: failingSeats{}}
	_, ok := m.statusChooser(&writeScope{session: "sess"}).Choose(context.Background(), resolution.Ask{Audience: "fighter"})
	s.False(ok)
}

// failingSeats is a seat repository whose every read fails.
type failingSeats struct{}

func (failingSeats) GetSeat(context.Context, string) (*SeatData, error) {
	return nil, errors.New("seat store down")
}

func (failingSeats) SaveSeat(context.Context, *SeatData) error { return errors.New("seat store down") }
