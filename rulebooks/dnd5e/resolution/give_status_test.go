// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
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

const wellFedName = "Well fed"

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

func (s *GiveStatusTestSuite) give(interaction *Input, member, application string) (*GiveStatusOutput, error) {
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: interaction, Member: member,
		Library: json.RawMessage(wellFedLibrary), StatusID: "well-fed",
		SourceID: "cook", Source: cookRef(), ApplicationID: application,
	})
	if err == nil {
		s.Empty(out.Resolved.StatusRoundCountChanges, "Well fed never publishes a count change")
	}
	return out, err
}

func (s *GiveStatusTestSuite) monsterSheet(out *Output, id string) *monster.Data {
	for _, data := range out.DirtyMonsters {
		if data.ID == id {
			return data
		}
	}
	s.Require().Failf("no dirty monster", "%q did not come back to be saved", id)

	return nil
}

// grantedBy reports whether a keep record names the status as a source of
// advantage.
func grantedBy(keep *dnd5eEvents.DiceKeep, name string) bool {
	if keep == nil {
		return false
	}
	for _, source := range keep.Granted {
		if source.Name == name {
			return true
		}
	}
	return false
}
