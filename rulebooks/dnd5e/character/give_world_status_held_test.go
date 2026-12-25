// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A sheet already holding a world status is asked whether a thing that gives
// that status may give it again in the game the host gave the sheet: the
// status's own again answers, never the rulebook's game alone, which has no
// such status.
type GiveWorldStatusHeldSuite struct {
	suite.Suite
}

// holding is the tonic's owner, reading in the game whose Bull's strength
// says again, already holding Bull's strength given in that game.
func (s *GiveWorldStatusHeldSuite) holding(again string) *Character {
	t := s.T()
	c := bullsOwner(t, tonicBlock, again)
	given, err := bullsGame(t, again).Give(&status.GiveInput{ID: "bulls-strength", With: map[string]any{status.GiverHole: "tonic-1"}})
	s.Require().NoError(err)
	held, err := status.ToData(given.Status)
	s.Require().NoError(err)
	c.SetStatuses([]status.Data{held})
	return c
}

func (s *GiveWorldStatusHeldSuite) TestARefusedSecondGivingIsRefusedInTheStatussWords() {
	c := s.holding("refused")
	_, err := c.GrantedAbility(&GrantedAbilityInput{ItemID: "tonic-1", Grant: "status"})
	s.Require().Error(err)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
	s.Equal("already holding Bull's strength", err.Error())

	entries := statusEntries(c)
	s.Require().Len(entries, 1)
	s.False(entries[0].CanUse)
	s.Equal("already holding Bull's strength", entries[0].Reason)
}

func (s *GiveWorldStatusHeldSuite) TestASecondGivingThatIsAGivingIsOffered() {
	for _, again := range []string{"stacks", "one applies", "starts over"} {
		c := s.holding(again)
		out, err := c.GrantedAbility(&GrantedAbilityInput{ItemID: "tonic-1", Grant: "status"})
		s.Require().NoError(err, again)
		s.Equal("Bull's strength", out.Definition.Name, again)

		entries := statusEntries(c)
		s.Require().Len(entries, 1, again)
		s.True(entries[0].CanUse, again)
	}
}

// A carried thing whose status is not on this game's list is unavailable,
// and the row keeps the typed error: a layer above tells "not in this game"
// from any other refusal with errors.Is, not by reading the text.
func (s *GiveWorldStatusHeldSuite) TestAThingWhoseStatusTheGameLacksKeepsTheTypedError() {
	c := packOwner(s.T(), events.NewEventBus(), statusItem(s.T(), "tonic-1", tonicBlock))
	c.ReadStatusesIn(status.RulebookGame())

	entries := statusEntries(c)
	s.Require().Len(entries, 1, "the tonic still has its row")
	row := entries[0]
	s.False(row.CanUse)
	s.Require().Error(row.Err)
	s.True(errors.Is(row.Err, status.ErrNotInGame), row.Err.Error())
	s.Equal(row.Err.Error(), row.Reason, "Reason stays the error's text")
}

func (s *GiveWorldStatusHeldSuite) TestAnOrdinaryRefusalIsNotNotInTheGame() {
	entries := statusEntries(s.holding("refused"))
	s.Require().Len(entries, 1)
	s.Require().Error(entries[0].Err, "the refusal keeps its error")
	s.False(errors.Is(entries[0].Err, status.ErrNotInGame))
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(entries[0].Err))
	s.Equal(entries[0].Err.Error(), entries[0].Reason)

	offered := statusEntries(s.holding("stacks"))
	s.Require().Len(offered, 1)
	s.NoError(offered[0].Err, "an offered row carries no error")
}

func TestGiveWorldStatusHeldSuite(t *testing.T) {
	suite.Run(t, new(GiveWorldStatusHeldSuite))
}
