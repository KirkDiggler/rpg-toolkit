// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// heldWithout is the character's statuses, without the one called id.
func heldWithout(char *Character, id string) []status.Data {
	var out []status.Data
	for _, d := range char.Statuses() {
		if d.ID != id {
			out = append(out, d)
		}
	}
	return out
}

func (s *StatusLimitsSuite) TestAnEndedRaiseTakesTheHitPointsAboveIt() {
	char := s.holding("feasted")
	char.ReadStatusesIn(s.game)
	char.hitPoints = 34
	markSaved(char)

	char.SetStatuses(nil)
	s.Equal(32, char.GetMaxHitPoints())
	s.Equal(32, char.GetHitPoints(), "feasted ended: 34 becomes the base 32")
	s.True(char.IsDirty())
}

func (s *StatusLimitsSuite) TestAStatusThatDoesNotTouchTheMaximumChangesNothing() {
	char := s.holding("feasted", "warmed")
	char.ReadStatusesIn(s.game)
	char.hitPoints = 34

	char.SetStatuses(heldWithout(char, "warmed"))
	s.Equal(34, char.GetHitPoints(), "feasted still holds the maximum at 34")
}

func (s *StatusLimitsSuite) TestHitPointsUnderTheMaximumAreLeftAlone() {
	char := s.holding("feasted")
	char.ReadStatusesIn(s.game)
	char.hitPoints = 20
	markSaved(char)

	char.SetStatuses(char.Statuses())
	s.Equal(20, char.GetHitPoints())
	s.False(char.IsDirty(), "a write-back that changed nothing does not dirty the sheet")
	char.SetStatuses(nil)
	s.Equal(20, char.GetHitPoints())
}

func (s *StatusLimitsSuite) TestWithNoGameASiteStatusIsNeverCappedAgainst() {
	char := s.holding("feasted", "warmed")
	char.hitPoints = 34

	char.SetStatuses(heldWithout(char, "warmed"))
	s.Equal(34, char.GetHitPoints(), "feasted cannot be read with no game: the hit points are left alone")
}

func (s *StatusLimitsSuite) TestWithNoGameRulebookStatusesAreStillCapped() {
	// Rulebook statuses read the same with or without a game, so the
	// maximum they give is the true one and the cap holds.
	char := s.holding("dodging")
	char.hitPoints = 40

	char.SetStatuses(nil)
	s.Equal(32, char.GetHitPoints())
}

func (s *StatusLimitsSuite) TestALoadNeverCaps() {
	data := (&SheetLedgerTestSuite{}).monk()
	data.HitPoints = 40
	data.Statuses = []status.Data{{ID: "feasted", Link: "giving-feasted"}}
	char, err := LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)
	s.Equal(40, char.GetHitPoints(), "loaded before its game is set: kept as saved")
	char.ReadStatusesIn(s.game)
	s.Equal(40, char.GetHitPoints(), "setting the game alone writes nothing")
}
