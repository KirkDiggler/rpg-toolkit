// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SayNamesStatusesSuite holds the words a status is said in
// ([status.Game.SayGiven], [status.Say]) to the leak guard every other
// door keeps (rpg-project#2066): a status the words name by its id (a when
// asking target_holds, an ending or a halving when its holder is given
// another, the status ends_after_given waits for) is named by its title
// when a player is told of it, said as something not shown when no player
// is, and named by nothing when the game saying it does not have it.
type SayNamesStatusesSuite struct {
	suite.Suite
}

func TestSayNamesStatusesSuite(t *testing.T) { suite.Run(t, new(SayNamesStatusesSuite)) }

const (
	// markedDoc is a mark a player is told of, its author's name apart
	// from its id.
	markedDoc = `{"name":"Marked by the Hunt","maintenance":[{"ends_on":"rest"}]}`
	// stalkingDoc asks the told mark.
	stalkingDoc = `{"name":"Stalking","changes":[{"damage":1,"when":{"target_holds":"marked"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// wardedDoc ends when its holder is given the quiet mark, halves its
	// rounds when given the told one, and ends rounds after it is given
	// the quiet one.
	wardedDoc = `{"name":"Warded","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"ends_when_given":"hunted"},{"rounds_halve_when_given":"marked"},{"ends_after_given":{"status":"hunted","rounds":2}}],"again":"refused"}`
	// countedDoc halves its turns when its holder is given the quiet mark.
	countedDoc = `{"name":"Counted","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"ends_on":"rest"},{"turns_halve_when_given":"hunted"}],"again":"refused"}`
)

// game is the rulebook's game with words as a world's list.
func (s *SayNamesStatusesSuite) game(words map[string]string) *status.Game {
	list := map[string]json.RawMessage{}
	for id, doc := range words {
		list[id] = json.RawMessage(doc)
	}
	g, err := status.RulebookGame().WithWorld(list)
	s.Require().NoError(err)
	return g
}

// all is every word said: the sentence and each part.
func all(said *status.SayOutput) string {
	texts := []string{said.Sentence}
	for _, part := range said.Parts {
		texts = append(texts, part.Text)
	}
	return strings.Join(texts, "\n")
}

// Catches the words a hunter is shown naming the quiet mark her status
// asks of the target: the authored Hunting, said with the world's game,
// says the mark as something about the target she is not shown, in its
// sentence and in its part.
func (s *SayNamesStatusesSuite) TestHuntingSaysTheQuietMarkAsNotShown() {
	g := s.game(map[string]string{"hunted": huntedDoc, "hunting": huntingDoc})
	said, err := g.SayGiven("hunting")
	s.Require().NoError(err)
	words := all(said)
	s.NotContains(strings.ToLower(words), "hunted", words)
	s.Contains(said.Parts[0].Text, "something about the target you are not shown", words)
	s.Contains(said.Sentence, "something about the target you are not shown", words)
}

// Catches a told status asked by its id: Stalking names the mark by its
// author's name, as a sheet shows it.
func (s *SayNamesStatusesSuite) TestATargetHoldsOnAToldStatusNamesItsTitle() {
	g := s.game(map[string]string{"marked": markedDoc, "stalking": stalkingDoc})
	said, err := g.SayGiven("stalking")
	s.Require().NoError(err)
	s.Contains(said.Parts[0].Text, "only against a target under Marked by the Hunt", all(said))
	s.NotContains(all(said), "under marked", all(said))
}

// Catches a rulebook status asked by its id said by its id: Opportunist
// names poisoned by its title, said with or without a world.
func (s *SayNamesStatusesSuite) TestARulebookStatusAskedIsNamedByItsTitle() {
	g := s.game(map[string]string{"opportunist": opportunistDoc})
	said, err := g.SayGiven("opportunist")
	s.Require().NoError(err)
	s.Contains(said.Parts[0].Text, "only against a target under Poisoned", all(said))
	alone, err := status.Say(&status.SayInput{ID: "opportunist", Status: json.RawMessage(opportunistDoc)})
	s.Require().NoError(err)
	s.Equal(said.Parts[0].Text, alone.Parts[0].Text, "the rulebook's game has poisoned")
}

// Catches the endings and the halvings naming the quiet mark: Warded,
// said with the world's game, says the quiet mark as not shown and the
// told mark by its title; Counted's halving the same.
func (s *SayNamesStatusesSuite) TestEndingsAndHalvingsNameAQuietStatusNowhere() {
	g := s.game(map[string]string{"hunted": huntedDoc, "marked": markedDoc, "warded": wardedDoc})
	warded, err := g.SayGiven("warded")
	s.Require().NoError(err)
	// turns_halve_when_given is not released to sites, so Counted is said
	// below the line, with the same game.
	counted, err := status.Say(&status.SayInput{ID: "counted", Status: json.RawMessage(countedDoc), AllowUnreleased: true, Game: g})
	s.Require().NoError(err)
	for _, said := range []*status.SayOutput{warded, counted} {
		words := all(said)
		s.NotContains(strings.ToLower(words), "hunted", words)
		s.Contains(words, "given something you are not shown", words)
	}
	said, err := g.SayGiven("warded")
	s.Require().NoError(err)
	s.Contains(all(said), "each time its holder is given Marked by the Hunt", all(said))
}

// Catches words said without the world's list naming a world status by
// its id: Say alone is said with the rulebook's game, which has no
// hunted, so the words name no status there, quiet or not.
func (s *SayNamesStatusesSuite) TestSaidWithoutTheWorldAWorldStatusIsUnnamed() {
	for id, doc := range map[string]string{"hunting": huntingDoc, "warded": wardedDoc, "stalking": stalkingDoc} {
		said, err := status.Say(&status.SayInput{ID: id, Status: json.RawMessage(doc)})
		s.Require().NoError(err, id)
		words := strings.ToLower(all(said))
		for _, named := range []string{"hunted", "marked"} {
			s.NotContains(words, named, "%s: %s", id, words)
		}
	}
	said, err := status.Say(&status.SayInput{ID: "hunting", Status: json.RawMessage(huntingDoc)})
	s.Require().NoError(err)
	s.Contains(said.Parts[0].Text, "only against a target under a status this asks about")
}

// Catches a caller's world game not reaching the words: Say given the
// world's game says them as SayGiven does.
func (s *SayNamesStatusesSuite) TestSayWithAGameSaysAsTheGameHasIt() {
	g := s.game(map[string]string{"marked": markedDoc, "stalking": stalkingDoc})
	said, err := status.Say(&status.SayInput{ID: "stalking", Status: json.RawMessage(stalkingDoc), Game: g})
	s.Require().NoError(err)
	given, err := g.SayGiven("stalking")
	s.Require().NoError(err)
	s.Equal(given, said)
}
