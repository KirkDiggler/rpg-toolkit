// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RefusesGivingSuite holds the one rule a door asks before it pays: a second
// giving of a status whose again is "refused" is refused while one is held,
// whoever gave it, in the status's words (rpg-project#1932).
type RefusesGivingSuite struct {
	suite.Suite
}

func TestRefusesGivingSuite(t *testing.T) { suite.Run(t, new(RefusesGivingSuite)) }

// siteGame is the rulebook's game with one site status, again written as
// again.
func (s *RefusesGivingSuite) siteGame(again string) *status.Game {
	doc := `{"name":"Well Fed","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"` + again + `"}`
	out, err := status.CompileStatus(&status.CompileInput{ID: "well-fed", Status: json.RawMessage(doc)})
	s.Require().NoError(err)
	game, err := status.RulebookGame().WithShapes(out.Statuses)
	s.Require().NoError(err)
	return game
}

func (s *RefusesGivingSuite) TestRagingHeldIsRefusedAsTheOldFeatureWas() {
	words, refused, err := status.RulebookGame().RefusesGiving([]status.Data{{ID: "raging"}}, "raging")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already raging", words)
}

func (s *RefusesGivingSuite) TestRecklessAttackHasItsOwnWords() {
	words, refused, err := status.RulebookGame().RefusesGiving([]status.Data{{ID: "reckless_attack"}}, "reckless_attack")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already attacking recklessly", words)
}

func (s *RefusesGivingSuite) TestNotHeldIsNotRefused() {
	_, refused, err := status.RulebookGame().RefusesGiving([]status.Data{{ID: "dodging"}}, "raging")
	s.Require().NoError(err)
	s.False(refused)
}

func (s *RefusesGivingSuite) TestAnotherGiversCopyIsHeldAll() {
	held := []status.Data{{ID: "raging", Link: "someone-else"}}
	_, refused, err := status.RulebookGame().RefusesGiving(held, "raging")
	s.Require().NoError(err)
	s.True(refused, "a refusal is by name, whoever gave the held one")
}

func (s *RefusesGivingSuite) TestEveryOtherAgainIsNotRefused() {
	for _, id := range []string{"dodging", "blessed", "guiding_bolt"} {
		_, refused, err := status.RulebookGame().RefusesGiving([]status.Data{{ID: id}}, id)
		s.Require().NoError(err, id)
		s.False(refused, "%s: a second giving is a giving", id)
	}
}

func (s *RefusesGivingSuite) TestASiteStatusIsRefusedByItsName() {
	words, refused, err := s.siteGame("refused").RefusesGiving([]status.Data{{ID: "well-fed"}}, "well-fed")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already holding Well Fed", words, "a title reads as written")
}

func (s *RefusesGivingSuite) TestASiteStatusThatStartsOverIsNotRefused() {
	_, refused, err := s.siteGame("starts over").RefusesGiving([]status.Data{{ID: "well-fed"}}, "well-fed")
	s.Require().NoError(err)
	s.False(refused)
}

func (s *RefusesGivingSuite) TestAnUnknownStatusIsAnError() {
	_, _, err := status.RulebookGame().RefusesGiving(nil, "no-such")
	s.Error(err, "not knowing is not 'not refused'")
}

func (s *RefusesGivingSuite) TestAgainOfReadsEachOfTheFour() {
	for word, leaf := range map[string]effects.Again{
		"refused": effects.Ignore, "starts over": effects.Replace, "stacks": effects.Stack, "one applies": effects.Overlap,
	} {
		again, err := s.siteGame(word).AgainOf("well-fed")
		s.Require().NoError(err, word)
		s.Equal(leaf, again, word)
	}
	again, err := status.RulebookGame().AgainOf("raging")
	s.Require().NoError(err)
	s.Equal(effects.Ignore, again)
	_, err = status.RulebookGame().AgainOf("no-such")
	s.Error(err)
}

// immune is a creature's saved statuses holding the cooldown Sanctuary
// leaves, as a cast gives it.
func (s *RefusesGivingSuite) immune() []status.Data {
	data, err := status.ToData(given(s.T(), status.RulebookGame(), "sanctuary_immune", map[string]any{"giver": "cleric-a"}))
	s.Require().NoError(err)
	return []status.Data{data}
}

// A held status that stops a giving refuses it before anything is paid,
// as the old cast's RecipientBlockedBy did: sanctuary_immune stops a
// sanctuary, in the cooldown's words.
func (s *RefusesGivingSuite) TestAHeldStatusThatStopsTheGivingRefusesIt() {
	words, refused, err := status.RulebookGame().RefusesGiving(s.immune(), "sanctuary")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("cannot receive another Sanctuary yet", words)
}

// The cooldown refuses another of itself in the same words: its again is
// "refused".
func (s *RefusesGivingSuite) TestTheCooldownRefusesItselfInTheSameWords() {
	words, refused, err := status.RulebookGame().RefusesGiving(s.immune(), "sanctuary_immune")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("cannot receive another Sanctuary yet", words)
}

// The cooldown stops only a sanctuary: another giving to its holder is
// not refused.
func (s *RefusesGivingSuite) TestTheCooldownRefusesOnlyWhatItStops() {
	_, refused, err := status.RulebookGame().RefusesGiving(s.immune(), "blessed")
	s.Require().NoError(err)
	s.False(refused)
}

// A creature without the cooldown is not refused a sanctuary.
func (s *RefusesGivingSuite) TestNoCooldownNoRefusal() {
	_, refused, err := status.RulebookGame().RefusesGiving([]status.Data{{ID: "dodging"}}, "sanctuary")
	s.Require().NoError(err)
	s.False(refused)
}

// A held status that could stop the giving and does not load is an
// error: not knowing is not "not refused".
func (s *RefusesGivingSuite) TestAStopperThatDoesNotLoadIsAnError() {
	_, _, err := status.RulebookGame().RefusesGiving([]status.Data{{ID: "sanctuary_immune", Have: map[string]int{"nonsense": 1}}}, "sanctuary")
	s.Require().Error(err)
	s.Contains(err.Error(), "sanctuary_immune")
}

// A giving of a status on no list is refused as Game.Give refuses it: in
// the world list's words and as ErrNotInGame, so a host checking the
// sentinel tells the player it is not in this world. It is so whether or
// not the creature holds anything, and in a world whose list lacks it.
func (s *RefusesGivingSuite) TestAStatusOnNoListIsNotInTheGame() {
	for name, game := range map[string]*status.Game{"rulebook": status.RulebookGame(), "a world without it": s.siteGame("refused")} {
		for _, held := range [][]status.Data{nil, {{ID: "dodging"}}} {
			_, refused, err := game.RefusesGiving(held, "toughened")
			s.Require().Error(err, name)
			s.False(refused, name)
			s.True(errors.Is(err, status.ErrNotInGame), name)
			s.Equal(`status: no status called "toughened" on the world's list`, err.Error(), name)
		}
	}
}

// TestAnUntitledShapeIsRefusedInWords: a world shape with no title is
// named in words made from its id, never by the id itself.
func (s *RefusesGivingSuite) TestAnUntitledShapeIsRefusedInWords() {
	game, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{
		"giant_grip": json.RawMessage(`{"again": "ignore", "effects": [{"on": ["weapon"], "do": [{"kind": "use", "dice": "1d10"}]}]}`),
	})
	s.Require().NoError(err)
	words, refused, err := game.RefusesGiving([]status.Data{{ID: "giant_grip"}}, "giant_grip")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already holding Giant Grip", words)

	said, err := game.SayGiven("giant_grip")
	s.Require().NoError(err)
	s.Equal("Giant Grip", said.Name, "said the same way to one who gives it")
	ended, err := game.EndedWords(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven, GivenBy: "giant_grip"})
	s.Require().NoError(err)
	s.Equal("Giant Grip was given to its holder", ended.Words, "and in an ending it caused")
}
