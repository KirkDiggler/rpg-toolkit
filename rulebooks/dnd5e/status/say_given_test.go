// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SayGiven says a status by its id in the game: a world status from its
// author's words, a rulebook status by its title and detail.
type SayGivenSuite struct {
	suite.Suite
}

const bullsWords = `{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

func (s *SayGivenSuite) TestAWorldStatusIsSaidFromItsAuthorsWords() {
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"bulls-strength": json.RawMessage(bullsWords)})
	s.Require().NoError(err)

	said, err := g.SayGiven("bulls-strength")
	s.Require().NoError(err)
	want, err := status.Say(&status.SayInput{ID: "bulls-strength", Status: json.RawMessage(bullsWords)})
	s.Require().NoError(err)
	s.Equal(want, said)
	s.Equal("Bull's strength", said.Name)
	s.NotEmpty(said.Parts)
}

func (s *SayGivenSuite) TestARulebookStatusIsSaidByItsTitleAndDetail() {
	said, err := status.RulebookGame().SayGiven(status.ConcentratingID)
	s.Require().NoError(err)
	s.Equal("Concentrating", said.Name)
	s.Contains(said.Sentence, "Keeping a spell up.")
	s.Empty(said.Parts, "a rulebook status has no author's rows")
}

func (s *SayGivenSuite) TestAnIDTheGameDoesNotHaveIsRefused() {
	_, err := status.RulebookGame().SayGiven("bulls-strength")
	s.Require().Error(err)
}

func TestSayGivenSuite(t *testing.T) {
	suite.Run(t, new(SayGivenSuite))
}
