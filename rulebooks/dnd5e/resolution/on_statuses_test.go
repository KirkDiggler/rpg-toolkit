// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// OnStatusesTestSuite holds the exported path rule a host asks ahead.
type OnStatusesTestSuite struct {
	suite.Suite
}

func TestOnStatusesSuite(t *testing.T) {
	suite.Run(t, new(OnStatusesTestSuite))
}

// TestAGameIsTheStatusesPath: OnStatuses answers whether a game is given;
// the sheets are not read.
func (s *OnStatusesTestSuite) TestAGameIsTheStatusesPath() {
	game := status.RulebookGame()
	clean := []Participant{
		{Character: &character.Data{ID: "a", Statuses: []status.Data{{ID: "blessed"}}}},
		{Monster: &monster.Data{ID: "m"}},
	}

	s.True(OnStatuses(game, clean))
	s.True(OnStatuses(game, nil), "no sheets hold nothing")
	s.False(OnStatuses(nil, clean), "no game is refused")
}
