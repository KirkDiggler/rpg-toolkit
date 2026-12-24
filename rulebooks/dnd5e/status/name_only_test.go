// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A STATUS THAT IS ONLY A NAME AND AN END (rpg-project#1653, rulings 34-36 on
// rpg-project#851): "there's no effect, it's just status". It is HELD on the
// sheet as a mark, with no changes, until the end its author wrote. "Drunk"
// is OUR placeholder, not the operator's content.
const drunkMark = `{"name":"Drunk (placeholder)","maintenance":[{"ends_on":"rest"}]}`

func (s *statusSuite) TestANameOnlyStatusCompilesToAHeldMark() {
	out, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(drunkMark)})
	s.Require().NoError(err)
	s.False(out.HoldsNothing, "a mark is held: it has a definition")
	s.Equal("drunk", out.DefinitionID)
	s.Equal("Drunk (placeholder)", out.Name)
	s.Equal(status.AgainRefused, out.Again, "a second giving of a mark is already held")
	s.Empty(out.WhenGiven)
	s.Contains(string(out.Library), `"ends-0"`, "it ends at the end its author wrote")
	s.NotContains(string(out.Library), `"change-0"`, "and changes nothing")
}

func (s *statusSuite) TestAMarkSaysWhatASecondGivingDoesWhenItWritesIt() {
	doc := `{"name":"Drunk (placeholder)","maintenance":[{"ends_on":"rest"}],"again":"starts over"}`
	out, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(doc)})
	s.Require().NoError(err)
	s.Equal(status.AgainStartsOver, out.Again)
}

// A mark needs an end by the rule a status with changes follows: a
// maintenance of at least one rule, "or the status would never end".
func (s *statusSuite) TestAMarkNeedsAnEndByTheRuleAStatusWithChangesFollows() {
	// positive first: the same document with its end compiles.
	_, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(drunkMark)})
	s.Require().NoError(err)
	s.refused(`{"name":"Drunk (placeholder)"}`, "a status that changes nothing needs an end: write maintenance, what ends it")
	s.refused(`{"name":"Drunk (placeholder)","maintenance":[]}`, "maintenance: needs at least one rule, or the status would never end")
}

// A mark says itself in words: it changes nothing, and it says its end.
func (s *statusSuite) TestAMarkSaysItselfInWords() {
	out, err := s.say("drunk", drunkMark)
	s.Require().NoError(err)
	s.Equal("Drunk (placeholder)", out.Name)
	s.Equal("Drunk (placeholder): changes nothing while it is held. It ends at the next rest. A second giving is refused while it is held.", out.Sentence)
}
