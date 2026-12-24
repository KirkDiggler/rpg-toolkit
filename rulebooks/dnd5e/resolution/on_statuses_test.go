// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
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

func (s *OnStatusesTestSuite) TestAGameAndNoConditionIsTheStatusesPath() {
	game := status.RulebookGame()
	blob := []json.RawMessage{json.RawMessage(`{"ref":"dnd5e:conditions:dodging"}`)}
	clean := []Participant{
		{Character: &character.Data{ID: "a", Statuses: []status.Data{{ID: "blessed"}}}},
		{Monster: &monster.Data{ID: "m"}},
	}

	s.True(OnStatuses(game, clean))
	s.True(OnStatuses(game, nil), "no sheets hold nothing")
	s.False(OnStatuses(nil, clean), "no game is the legacy path")
	s.False(OnStatuses(game, append(clean, Participant{Character: &character.Data{ID: "b", Conditions: blob}})),
		"a character holding a condition")
	s.False(OnStatuses(game, append(clean, Participant{Monster: &monster.Data{ID: "n", Conditions: blob}})),
		"a monster holding a condition")
}
