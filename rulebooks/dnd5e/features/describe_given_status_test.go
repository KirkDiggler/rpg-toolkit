// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A thing's given status is described from the game it is used in: its name
// and what it does are the game's, found by the id the thing carries.
type DescribeGivenStatusSuite struct {
	suite.Suite
}

func (s *DescribeGivenStatusSuite) describe(statuses *status.Game) error {
	_, err := s.describeIn(statuses)
	return err
}

func (s *DescribeGivenStatusSuite) describeIn(statuses *status.Game) (string, error) {
	d, err := features.DescribeFromRef(&features.DescribeFromRefInput{
		Ref:        *refs.Actions.Status(),
		Parameters: json.RawMessage(`{"id":"bulls-strength","until":{"rounds":10},"action":"bonus"}`),
		Giver:      dnd5eEvents.RollSource{Ref: &core.Ref{Module: "site", Type: "items", ID: "tonic"}, Name: "Bull's tonic", Label: "Bull's tonic", SourceID: "tonic-1"},
		Pools:      map[coreResources.ResourceKey]int{"tonic-1:charges": 1},
		Statuses:   statuses,
	})
	if err != nil {
		return "", err
	}
	return d.Name + ": " + d.Description, nil
}

func (s *DescribeGivenStatusSuite) TestItIsDescribedFromTheGame() {
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"bulls-strength": json.RawMessage(
		`{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	s.Require().NoError(err)
	said, err := s.describeIn(g)
	s.Require().NoError(err)
	s.Equal("Bull's strength: advantage on checks, only when the ability is strength, for 10 rounds", said)
}

func (s *DescribeGivenStatusSuite) TestWithNoGameOrAGameWithoutItItIsRefused() {
	s.Require().ErrorContains(s.describe(nil), "describing a status a thing gives needs the game it is given in")
	s.Require().Error(s.describe(status.RulebookGame()), "the rulebook alone has no bulls-strength")
}

func (s *DescribeGivenStatusSuite) TestStoredValuesCarryingABlockAreRefused() {
	err := features.ValidateParameters(&features.ValidateParametersInput{Ref: *refs.Actions.Status(),
		Parameters: json.RawMessage(`{"id":"bulls-strength","defined":{"name":"B"}}`)})
	s.Require().Error(err, "a given status names its id; the block is the game's")
}

func TestDescribeGivenStatusSuite(t *testing.T) {
	suite.Run(t, new(DescribeGivenStatusSuite))
}
