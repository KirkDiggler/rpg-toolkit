// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// wellFedLibrary is a status an author wrote: it lasts until the holder's run
// ends, and grants advantage on Charisma and Strength checks and on
// Constitution saves.
const wellFedLibrary = `{
 "parts":{
  "cha-checks":{"kind":"advantage","params":{"on":"ability_check"},"when":{"fact":{"name":"action.ability","op":"eq","value":"cha"}}},
  "con-saves":{"kind":"advantage","params":{"on":"saving_throw"},"when":{"fact":{"name":"action.ability","op":"eq","value":"con"}}},
  "str-checks":{"kind":"advantage","params":{"on":"ability_check"},"when":{"fact":{"name":"action.ability","op":"eq","value":"str"}}},
  "run-end":{"kind":"end_on","params":{"beat":"run_end","reason":"run_ended"}}
 },
 "benefit_sets":{"fed":["cha-checks","con-saves","str-checks"]},
 "definitions":{
  "well-fed":{"name":"Well fed","coordinator":"recipient","maintenance":[{"key":"run-end","part":"run-end"}],"benefits":[{"key":"fed","set":"fed"}]}
 }
}`

// GiveStatusTestSuite gives a member a status an author wrote, and follows it
// through a save, a reload, a roll, a repeated give and a departure.
type GiveStatusTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestGiveStatusSuite(t *testing.T) {
	suite.Run(t, new(GiveStatusTestSuite))
}

func (s *GiveStatusTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *GiveStatusTestSuite) fixtures() *ContestDamageTestSuite {
	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	fixtures.ctx = s.ctx

	return fixtures
}

func (s *GiveStatusTestSuite) interaction(fixtures *ContestDamageTestSuite, participants ...Participant) *Input {
	return &Input{Game: rulebookGame(),
		World:        fixtures.world(),
		Participants: participants,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	}
}

func cookRef() core.Ref { return core.Ref{Module: "site", Type: "statuses", ID: "well-fed"} }
