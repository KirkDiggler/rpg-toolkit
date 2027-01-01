// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A refusal that LISTS the allowed words or values lists only what a site may
// write when the caller does not work below the line (rpg-project#1698).

// refusalsThatList is each refusal sentence the compiler builds from the
// table's words or values, with one bad status that triggers it: the sentence
// a caller above the line gets lists the currently released words or values;
// the sentence below the line lists the whole table.
func refusalsThatList() []struct{ name, doc, released, whole string } {
	return []struct{ name, doc, released, whole string }{
		{"top unknown word", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"run"}],"again":"refused","lasts":"forever"}`,
			`status: not a status this engine can run: the status: unknown word lasts; one of: name, changes, maintenance, when_given, again, when_refused, kept_by, told, occupants, obscures`,
			`status: not a status this engine can run: the status: unknown word lasts; one of: name, changes, maintenance, when_given, again, when_refused, kept_by, told, occupants, obscures`},
		{"status not an object", `[]`,
			`status: not a status this engine can run: the status: must be an object of: name, changes, maintenance, when_given, again, when_refused, kept_by, told, occupants, obscures`,
			`status: not a status this engine can run: the status: must be an object of: name, changes, maintenance, when_given, again, when_refused, kept_by, told, occupants, obscures`},
		{"maintenance entry not an object", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":["x"],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0]: must be an object of: ends_on, ends_when_given, rounds_halve_when_given, ends_after_given, concentration, one_at_a_time, save_when`,
			`status: not a status this engine can run: maintenance[0]: must be an object of: ends_on, ends_when_given, turns_halve_when_given, rounds_halve_when_given, ends_after_given, concentration, one_at_a_time, save_when`},
		{"two rules in one entry", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"run","lasts":"rest"}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0]: one rule per entry; a rule is one of: ends_on, ends_when_given, rounds_halve_when_given, ends_after_given, concentration, one_at_a_time, save_when`,
			`status: not a status this engine can run: maintenance[0]: one rule per entry; a rule is one of: ends_on, ends_when_given, turns_halve_when_given, rounds_halve_when_given, ends_after_given, concentration, one_at_a_time, save_when`},
		{"unknown maintenance word", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"lasts":"run"}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].lasts: not a maintenance rule; one of: ends_on, ends_when_given, rounds_halve_when_given, ends_after_given, concentration, one_at_a_time, save_when`,
			`status: not a status this engine can run: maintenance[0].lasts: not a maintenance rule; one of: ends_on, ends_when_given, turns_halve_when_given, rounds_halve_when_given, ends_after_given, concentration, one_at_a_time, save_when`},
		{"after-given not an object", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"ends_after_given":"coffee"}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_after_given: must be an object of: status, rounds`,
			`status: not a status this engine can run: maintenance[0].ends_after_given: must be an object of: status, turns, rounds`},
		{"after-given unknown key", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"ends_after_given":{"status":"coffee","steps":4}}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_after_given.steps: not a word of ends_after_given; one of: status, rounds`,
			`status: not a status this engine can run: maintenance[0].ends_after_given.steps: not a word of ends_after_given; one of: status, turns, rounds`},
		{"ends_on unknown value", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"dawn"}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_on: "dawn" is not one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged", "doused"`,
			`status: not a status this engine can run: maintenance[0].ends_on: "dawn" is not one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged", "doused"`},
		{"ends_on not text", `{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":3}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_on: must be one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged", "doused"`,
			`status: not a status this engine can run: maintenance[0].ends_on: must be one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged", "doused"`},
		{"cannot unknown value", `{"name":"X","changes":[{"cannot":["fly"]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
			`status: not a status this engine can run: changes[0].cannot[0]: "fly" is not one of: "move", "act", "notice", "see", "speak"`,
			`status: not a status this engine can run: changes[0].cannot[0]: "fly" is not one of: "move", "act", "react", "notice", "see", "speak"`},
		{"cannot not a list", `{"name":"X","changes":[{"cannot":"move"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
			`status: not a status this engine can run: changes[0].cannot: must be a non-empty list of: "move", "act", "notice", "see", "speak"`,
			`status: not a status this engine can run: changes[0].cannot: must be a non-empty list of: "move", "act", "react", "notice", "see", "speak"`},
		{"cannot empty list", `{"name":"X","changes":[{"cannot":[]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
			`status: not a status this engine can run: changes[0].cannot: must be a non-empty list of: "move", "act", "notice", "see", "speak"`,
			`status: not a status this engine can run: changes[0].cannot: must be a non-empty list of: "move", "act", "react", "notice", "see", "speak"`},
	}
}

func (s *statusSuite) TestARefusalThatListsNamesOnlyTheReleasedWordsAboveTheLine() {
	for _, tc := range refusalsThatList() {
		s.Run(tc.name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "bad", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.released, err.Error())
		})
	}
}

func (s *statusSuite) TestTheSameRefusalNamesTheWholeTableBelowTheLine() {
	for _, tc := range refusalsThatList() {
		s.Run(tc.name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "bad", Status: json.RawMessage(tc.doc), AllowUnreleased: true})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.whole, err.Error())
		})
	}
}
