// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status that ends a number of its holder's turns AFTER its holder is given
// another, by name (rpg-project#1678). The author writes
// ends_after_given: { status: <id>, turns: <n> }.

const (
	// drunkAfterCoffeeDoc is Drunk: disadvantage on saving throws; it ends at a
	// rest, or 4 of its holder's turns after its holder is given a status this names.
	drunkAfterCoffeeDoc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}}],"again":"refused"}`
)

// The self-naming refusal is the sentence ends_when_given already has, made
// true of both words: it names the status, not the word.
func (s *statusSuite) TestTheSelfNamingSentenceIsTheSameForBothWords() {
	_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"cursed"}],"again":"refused"}`)})
	s.Require().Error(err)
	s.Equal(`status: not a status this engine can run: maintenance[0].ends_when_given: a status cannot wait to be given itself: "cursed" is this status's own id; a second giving of the same status is what again is for`, err.Error())
	_, err = status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_after_given":{"status":"cursed","turns":2}}],"again":"refused"}`)})
	s.Require().Error(err)
	s.Equal(`status: not a status this engine can run: maintenance[0].ends_after_given.status: a status cannot wait to be given itself: "cursed" is this status's own id; a second giving of the same status is what again is for`, err.Error())
}

// It says itself, in the table's words and in the part's own.
func (s *statusSuite) TestEndsAfterGivenSaysItself() {
	out, err := s.say("drunk", drunkAfterCoffeeDoc)
	s.Require().NoError(err)
	s.Equal("Drunk: disadvantage on saving throws. It ends at the next rest, or ends 4 of its holder's turns after its holder is given a status this names. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[1]", Text: "ends 4 of its holder's turns after its holder is given a status this names"}, out.Parts[2])
}
