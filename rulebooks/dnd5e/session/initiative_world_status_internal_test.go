// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/initiative"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// InitiativeWorldStatusSuite holds the initiative seam to the verb's game:
// a status from the world's list (the host's [WorldStatusRepository], not
// the rulebook and not the site) that adds to initiative reaches the roll,
// for a player's sheet and a monster's alike. The seam loads the sheet with
// the verb's game, so a sheet read with the rulebook's alone would hold the
// status inert and the bonus would never arrive.
type InitiativeWorldStatusSuite struct {
	suite.Suite
	seam initiativeSeam
}

func TestInitiativeWorldStatusSuite(t *testing.T) { suite.Run(t, new(InitiativeWorldStatusSuite)) }

// keenID is the world's status: +2 to initiative while held.
const keenID = "keen"

func (s *InitiativeWorldStatusSuite) SetupTest() {
	world := fixedWorldStatuses{"realm": {
		keenID: json.RawMessage(`{"name":"Keen","changes":[{"initiative":2}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`),
	}}
	mgr := &Manager{worldStatuses: world}
	alice := strikeFixtureFighter("alice")
	alice.Conditions = nil
	alice.Statuses = []status.Data{{ID: keenID}}
	skeleton, err := instantiate("skel-1", "dnd5e:monsters:skeleton", nil, nil)
	s.Require().NoError(err)
	skeleton.Statuses = append(skeleton.Statuses, status.Data{ID: keenID})
	data := &SessionData{World: "realm", NPCs: []monster.Data{*skeleton}}
	s.seam = initiativeSeam{sheets: sheetsBeside(standingSeam{
		ctx:    context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{"alice": alice}}),
		data:   data,
		kinds:  map[string]encounter.MemberKind{"alice": encounter.KindPlayer, "skel-1": encounter.KindMonster},
		facts:  newSheetFactsMemo(mgr.statusesGame),
	})}
}

// keenOf is the modifiers sourced by the world's Keen.
func keenOf(modifiers []initiative.Modifier) []initiative.Modifier {
	var out []initiative.Modifier
	for _, m := range modifiers {
		if m.Source.Ref != nil && *m.Source.Ref == *status.RefOf(keenID) {
			out = append(out, m)
		}
	}
	return out
}

func (s *InitiativeWorldStatusSuite) TestAWorldStatusAddsToAPlayersRoll() {
	modifiers, err := s.seam.initiativeModifiers("alice")
	s.Require().NoError(err)
	keen := keenOf(modifiers)
	s.Require().Len(keen, 1, "the world's status is counted once")
	s.Equal(2, keen[0].Amount)
	s.Equal("Keen", keen[0].Source.Name)
}

func (s *InitiativeWorldStatusSuite) TestAWorldStatusAddsToAMonstersRoll() {
	modifiers, err := s.seam.initiativeModifiers("skel-1")
	s.Require().NoError(err)
	keen := keenOf(modifiers)
	s.Require().Len(keen, 1, "the world's status is counted once")
	s.Equal(2, keen[0].Amount)
}
