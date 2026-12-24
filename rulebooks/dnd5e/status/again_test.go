// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const startsOverLabel = "a second giving does what a first does, and its count of rounds starts over"

// Test 1: the compiled status says its answer; a status that holds nothing has
// none.
func (s *statusSuite) TestTheCompiledStatusSaysWhatASecondGivingDoes() {
	answer := func(doc string) status.Again {
		out, err := status.Compile(&status.CompileInput{ID: "well-fed", Status: json.RawMessage(doc)})
		s.Require().NoError(err)
		return out.Again
	}
	s.Equal(status.AgainStartsOver, answer(strings.Replace(cook, `"again":"refused"`, `"again":"starts over"`, 1)))
	s.Equal(status.AgainRefused, answer(cook))
	s.Empty(answer(march), "a status that holds nothing has no again; the reader answered above")
}

// Test 2: a value that is none of the four is refused, and the sentence
// names all four. "ignored" is no longer a word (rpg-project#1932).
func (s *statusSuite) TestAnAnswerThatIsNoneIsRefusedNamingAllFour() {
	for _, word := range []string{"sometimes", "ignored"} {
		doc := strings.Replace(cook, `"again":"refused"`, `"again":"`+word+`"`, 1)
		s.refused(doc, `again: "`+word+`" is not one of: "refused", "starts over", "stacks", "one applies"`)
	}
}

// Test 3: an again on a status with no changes is refused, whichever.
func (s *statusSuite) TestAnAgainOnAStatusWithNoChangesIsRefused() {
	for _, answer := range []string{"refused", "starts over", "stacks", "one applies"} {
		doc := `{"name":"M","when_given":[{"rounds":1}],"again":"` + answer + `"}`
		s.refused(doc, "again: a status with no changes holds nothing, so every giving does its when_given: remove again")
	}
}

// Test 4: the table lists again with four values, each label lower-case
// first, and the say text says the answer in the label's words.
func (s *statusSuite) TestTheTableListsBothAnswersAndTheSayTextSaysThem() {
	var again status.Word
	for _, w := range status.AllWords(&status.WordsInput{}).Words {
		if w.Word == "again" {
			again = w
		}
	}
	s.Require().Len(again.Values, 4)
	s.Equal("refused", again.Values[0].Word)
	s.Equal("a second giving is refused while it is held", again.Values[0].Label)
	s.Equal("starts over", again.Values[1].Word)
	s.Equal(startsOverLabel, again.Values[1].Label)
	s.Equal("stacks", again.Values[2].Word)
	s.Equal("a second giving is held beside the first, and both count", again.Values[2].Label)
	s.Equal("one applies", again.Values[3].Word)
	s.Equal("a second giving is held beside the first, and only the first given counts while it lasts", again.Values[3].Label)
	for _, v := range again.Values {
		s.Equal(strings.ToLower(v.Label[:1]), v.Label[:1], "%s label starts lower-case", v.Word)
	}

	out, err := s.say("well-fed", strings.Replace(cook, `"again":"refused"`, `"again":"starts over"`, 1))
	s.Require().NoError(err)
	s.Contains(out.Parts, status.SaidPart{Path: "again", Text: startsOverLabel})
	s.True(strings.HasSuffix(out.Sentence, "A"+startsOverLabel[1:]+"."), out.Sentence)
}

// Test 5: each of the four compiles to its leaf again on the statuses path,
// and the conditions library refuses the two it cannot carry.
func (s *statusSuite) TestEachAnswerIsItsLeafAgain() {
	for word, leaf := range map[string]effects.Again{
		"refused": effects.Ignore, "starts over": effects.Replace, "stacks": effects.Stack, "one applies": effects.Overlap,
	} {
		doc := strings.Replace(cook, `"again":"refused"`, `"again":"`+word+`"`, 1)
		out, err := status.CompileStatus(&status.CompileInput{ID: "well-fed", Status: json.RawMessage(doc)})
		s.Require().NoError(err, word)
		game, err := status.RulebookGame().WithShapes(out.Statuses)
		s.Require().NoError(err, word)
		again, err := game.AgainOf("well-fed")
		s.Require().NoError(err, word)
		s.Equal(leaf, again, word)
		_, err = status.Compile(&status.CompileInput{ID: "well-fed", Status: json.RawMessage(doc)})
		if word == "stacks" || word == "one applies" {
			s.ErrorIs(err, status.ErrStatusGap, word)
		} else {
			s.NoError(err, word)
		}
	}
}
