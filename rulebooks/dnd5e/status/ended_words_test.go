// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ended_words_test.go: an ending carries words for why it ended
// (rpg-project#2059), the way a refused step carries its Why. The words
// read after "<Title> ended: " for the holder and for anyone who saw it, so
// they speak of "its holder", never "you". The door is [status.Game.EndedWords].

type EndedWordsSuite struct {
	suite.Suite
	game *status.Game
}

func TestEndedWordsSuite(t *testing.T) { suite.Run(t, new(EndedWordsSuite)) }

func (s *EndedWordsSuite) SetupTest() { s.game = status.RulebookGame() }

// words is the game's words for st ending for why, failing on a refusal.
func (s *EndedWordsSuite) words(in *status.EndedWordsInput) string {
	out, err := s.game.EndedWords(in)
	s.Require().NoError(err)
	s.Require().NotNil(out)
	return out.Words
}

// TestFrenziedEndingWithItsRageSaysSo: Frenzied ends when nothing else
// carries its link (members_empty), and that is its rage ending, so it
// says so; another status ending for the same reason reads the generic
// line, which is not Frenzied's.
func (s *EndedWordsSuite) TestFrenziedEndingWithItsRageSaysSo() {
	frenzied := s.words(&status.EndedWordsInput{Status: "frenzied", Why: status.ReasonMembersEmpty})
	s.Equal("the rage it came with ended", frenzied)

	generic := s.words(&status.EndedWordsInput{Status: "concentrating", Why: status.ReasonMembersEmpty})
	s.NotEmpty(generic)
	s.NotEqual(frenzied, generic, "the override is Frenzied's alone")
	s.NotContains(generic, "members_empty", "never the id")
}

// TestAnOverrideIsForItsReasonOnly: Frenzied ending for another reason
// reads that reason's line, not its rage's.
func (s *EndedWordsSuite) TestAnOverrideIsForItsReasonOnly() {
	departed := s.words(&status.EndedWordsInput{Status: "frenzied", Why: status.ReasonDeparted})
	s.Equal(s.words(&status.EndedWordsInput{Status: "raging", Why: status.ReasonDeparted}), departed)
	s.NotEqual("the rage it came with ended", departed)
}

// TestTheWordsSpeakOfItsHolder: one form serves the holder and every
// observer, so no line says "you".
func (s *EndedWordsSuite) TestTheWordsSpeakOfItsHolder() {
	s.Equal("its holder rested", s.words(&status.EndedWordsInput{Status: "blessed", Why: status.ReasonRested}))
	s.Equal("its time ran out", s.words(&status.EndedWordsInput{Status: "blessed", Why: status.ReasonExpired}))
}

// TestAGivingsEndingNamesWhatWasGiven: a status a giving ended
// (ReasonGiven) is worded from the given status's own title, so no reader
// builds words from an id; with no giver said, it reads the plain line.
func (s *EndedWordsSuite) TestAGivingsEndingNamesWhatWasGiven() {
	s.Equal("Raging was given to its holder",
		s.words(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven, GivenBy: "raging"}))
	plain := s.words(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven})
	s.NotEmpty(plain)
	s.NotContains(plain, "Raging")
}

// TestAWorldStatusEndsWithTheTablesWords: an author's "ends_on: rest"
// compiles to the rested reason, so a world status's ending reads the same
// words as a rulebook status's; a world status given ends one too, named by
// its author's name.
func (s *EndedWordsSuite) TestAWorldStatusEndsWithTheTablesWords() {
	world, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"feasted": json.RawMessage(`{"name":"Feasted","changes":[{"advantage":"checks"}],` +
			`"maintenance":[{"ends_on":"rest"}],"again":"stacks"}`),
	})
	s.Require().NoError(err)
	s.game = world

	s.Equal("its holder rested", s.words(&status.EndedWordsInput{Status: "feasted", Why: status.ReasonRested}))
	s.Equal("Feasted was given to its holder",
		s.words(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven, GivenBy: "feasted"}))
}

// TestAnEndingWithoutWordsIsRefusedNeverTheId: a reason the rulebook has no
// words for fails loudly; nothing falls back to the id.
func (s *EndedWordsSuite) TestAnEndingWithoutWordsIsRefusedNeverTheId() {
	for name, in := range map[string]*status.EndedWordsInput{
		"an unknown reason":   {Status: "blessed", Why: "zapped"},
		"no reason":           {Status: "blessed"},
		"no status":           {Why: status.ReasonRested},
		"an unknown giver":    {Status: "dodging", Why: status.ReasonGiven, GivenBy: "no_such_status"},
		"a giver not a given": {Status: "dodging", Why: status.ReasonRested, GivenBy: "raging"},
	} {
		s.Run(name, func() {
			out, err := s.game.EndedWords(in)
			s.Require().Error(err)
			s.Nil(out)
		})
	}
	_, err := s.game.EndedWords(nil)
	s.Require().Error(err)
}
