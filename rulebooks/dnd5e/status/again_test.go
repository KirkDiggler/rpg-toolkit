// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"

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
	s.Equal(status.AgainStartsOver, answer(strings.Replace(cook, `"again":"ignored"`, `"again":"starts over"`, 1)))
	s.Equal(status.AgainIgnored, answer(cook))
	s.Empty(answer(march), "a status that holds nothing has no again; the reader answered above")
}

// Test 2: a value that is neither is refused, and the sentence names both.
func (s *statusSuite) TestAnAnswerThatIsNeitherIsRefusedNamingBoth() {
	doc := strings.Replace(cook, `"again":"ignored"`, `"again":"sometimes"`, 1)
	s.refused(doc, `again: "sometimes" is not one of: "ignored", "starts over"`)
}

// Test 3: starts over on a status with no changes is refused as ignored is.
func (s *statusSuite) TestStartsOverOnAStatusWithNoChangesIsRefusedAsIgnoredIs() {
	for _, answer := range []string{"ignored", "starts over"} {
		doc := `{"name":"M","when_given":[{"rounds":1}],"again":"` + answer + `"}`
		s.refused(doc, "again: a status with no changes holds nothing, so every giving does its when_given: remove again")
	}
}

// Test 4: the table lists again with two values, each label lower-case first,
// and the say text says the answer in the label's words.
func (s *statusSuite) TestTheTableListsBothAnswersAndTheSayTextSaysThem() {
	var again status.Word
	for _, w := range status.AllWords(&status.WordsInput{}).Words {
		if w.Word == "again" {
			again = w
		}
	}
	s.Require().Len(again.Values, 2)
	s.Equal("ignored", again.Values[0].Word)
	s.Equal("a second giving is ignored", again.Values[0].Label)
	s.Equal("starts over", again.Values[1].Word)
	s.Equal(startsOverLabel, again.Values[1].Label)
	for _, v := range again.Values {
		s.Equal(strings.ToLower(v.Label[:1]), v.Label[:1], "%s label starts lower-case", v.Word)
	}

	out, err := s.say("well-fed", strings.Replace(cook, `"again":"ignored"`, `"again":"starts over"`, 1))
	s.Require().NoError(err)
	s.Contains(out.Parts, status.SaidPart{Path: "again", Text: startsOverLabel})
	s.True(strings.HasSuffix(out.Sentence, "A"+startsOverLabel[1:]+"."), out.Sentence)
}
