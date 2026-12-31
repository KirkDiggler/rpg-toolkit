// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GiveStatusBrokenSuite holds a thing's giving of a world status whose entry
// does not compile: refused in words that say so, with status.ErrBroken.
type GiveStatusBrokenSuite struct {
	suite.Suite
}

func TestGiveStatusBrokenSuite(t *testing.T) { suite.Run(t, new(GiveStatusBrokenSuite)) }

func (s *GiveStatusBrokenSuite) TestABrokenWorldStatusIsRefusedAsBroken() {
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"broken": json.RawMessage(`{"name":"Broken","again":"refused"}`),
	})
	s.Require().NoError(err)

	_, err = GiveStatus(&GiveStatusInput{ID: "broken", Statuses: game})

	s.Require().ErrorIs(err, status.ErrBroken)
	s.Equal("`give.status` is \"broken\", whose entry on the world's list does not compile: "+
		`world status "broken": status: not a status this engine can run: a status that changes nothing needs an end: write maintenance, what ends it`,
		err.Error())
}

// Door: GiveStatus, a thing's giving. A thing gives to whoever uses it, so
// a status whose speed reads a monk level and whether its holder wears
// armor is refused where the thing is written, naming what it reads; one
// every creature can hold is given.
func (s *GiveStatusBrokenSuite) TestAThingGivesNoStatusOnlySomeCreaturesCanHold() {
	_, err := GiveStatus(&GiveStatusInput{ID: "unarmored_movement", Statuses: status.RulebookGame()})
	s.Require().ErrorIs(err, status.ErrCannotHold)
	s.Contains(err.Error(), "`give.status` is \"unarmored_movement\", which not every creature can hold")
	s.Contains(err.Error(), "armored")

	_, err = GiveStatus(&GiveStatusInput{ID: "dodging", Statuses: status.RulebookGame()})
	s.Require().NoError(err)
}
