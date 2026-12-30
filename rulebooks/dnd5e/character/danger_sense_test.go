// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// dangerSenseID is Danger Sense's id, written out so these fail on the
// missing grant, not on a missing accessor.
const dangerSenseID = "danger_sense"

func (s *AdvanceTestSuite) TestABarbarianTakesLevelTwoAndHoldsDangerSense() {
	char, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "advancing-barbarian", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)
	_, held := status.Find(char.Statuses(), dangerSenseID)
	s.Require().False(held, "a level 1 barbarian has no Danger Sense")

	out, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Barbarian, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	s.Contains(out.Gained.Statuses, dangerSenseID, "the level 2 row gives Danger Sense")
	s.Require().Len(out.Gained.Features, 1)
	s.Equal(refs.Features.RecklessAttack().ID, out.Gained.Features[0].ID, "beside the Reckless Attack feature")
	_, held = status.Find(char.Statuses(), dangerSenseID)
	s.True(held, "she holds it")
}

func (s *AdvanceTestSuite) TestALevelTwoBarbariansDangerSenseSurvivesSaveAndLoad() {
	char := s.barbarianAtTwo()

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	_, held := status.Find(loaded.Statuses(), dangerSenseID)
	s.True(held, "Danger Sense survives save and load")
}

func (s *AdvanceTestSuite) TestStatusesAtLevelGivesALevelTwoBarbarianDangerSense() {
	out, err := StatusesAtLevel(&StatusesAtLevelInput{Class: classes.Barbarian, Level: 2})
	s.Require().NoError(err)
	_, held := status.Find(out.Statuses, dangerSenseID)
	s.True(held, "a level 2 barbarian holds danger_sense")

	below, err := StatusesAtLevel(&StatusesAtLevelInput{Class: classes.Barbarian, Level: 1})
	s.Require().NoError(err)
	_, held = status.Find(below.Statuses, dangerSenseID)
	s.False(held, "not at level 1")
}
