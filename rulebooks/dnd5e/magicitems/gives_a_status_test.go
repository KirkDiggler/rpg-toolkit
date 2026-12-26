// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package magicitems_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// An item names the status it gives by id, and the game it is used in has
// it: the item carries the id, never the status's block.
type GivesAStatusSuite struct {
	suite.Suite
	game *status.Game
}

const tonicItem = `{"name":"Bull's tonic","charges":{"max":1},"lets":[{"give":{"status":"bulls-strength","until":{"rounds":10}},"cost":{"charges":1,"action":"bonus"}}]}`

func (s *GivesAStatusSuite) SetupTest() {
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"bulls-strength": json.RawMessage(
		`{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	s.Require().NoError(err)
	s.game = g
}

func (s *GivesAStatusSuite) TestTheItemNamesTheStatusByIDInItsGame() {
	out, err := magicitems.Compile(&magicitems.CompileInput{ID: "tonic", Authored: json.RawMessage(tonicItem), Statuses: s.game})
	s.Require().NoError(err)
	grant := out.Description.Grants["status"]
	s.Equal(*refs.Actions.Status(), grant.Ability)
	s.JSONEq(`{"id":"bulls-strength","until":{"rounds":10},"action":"bonus"}`, string(grant.Parameters))
}

func (s *GivesAStatusSuite) TestAnItemThatGivesAStatusWithNoGameIsRefused() {
	_, err := magicitems.Compile(&magicitems.CompileInput{ID: "tonic", Authored: json.RawMessage(tonicItem)})
	s.Require().Error(err)
	s.Equal("item \"tonic\": lets[0] `give.status` is \"bulls-strength\" and no game was given to find it in", err.Error())
}

func (s *GivesAStatusSuite) TestAnItemNamingAStatusItsGameLacksIsRefused() {
	_, err := magicitems.Compile(&magicitems.CompileInput{ID: "tonic", Authored: json.RawMessage(tonicItem), Statuses: status.RulebookGame()})
	s.Require().Error(err)
	s.Contains(err.Error(), "`give.status` is \"bulls-strength\", which is not a status of the game")
}

func TestGivesAStatusSuite(t *testing.T) {
	suite.Run(t, new(GivesAStatusSuite))
}
