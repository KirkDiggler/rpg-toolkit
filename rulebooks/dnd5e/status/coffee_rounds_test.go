// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"

	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func (s *statusSuite) TestCoffeeRoundFormsCompileAndSayBelowTheLine() {
	for _, tc := range []struct {
		name, doc, library, words string
		until                     *status.Until
	}{
		{"after", drunkAfterRounds, `"after-given":{"kind":"end_after_given","params":{"given":"coffee","rounds":4}}`,
			"Drunk: disadvantage on saving throws. It ends at the next rest, or ends 4 rounds after its holder is given coffee. A second giving is ignored.", nil},
		{"halve", drunkHalvesRounds, `"lapse":{"kind":"lapse","params":{"halved_by":["coffee"]}}`,
			"Drunk: disadvantage on saving throws. It ends at the next rest. Each time its holder is given coffee, the rounds it has left are halved, an odd number rounding down, and with one left it ends. A second giving is ignored.", &status.Until{Rounds: 8}},
		{"no giver count", drunkHalvesRounds, drunkPlainLibrary,
			"Drunk: disadvantage on saving throws. It ends at the next rest. Each time its holder is given coffee, the rounds it has left are halved, an odd number rounding down, and with one left it ends. A second giving is ignored.", nil},
	} {
		s.Run(tc.name, func() {
			out, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(tc.doc), Until: tc.until, AllowUnreleased: true})
			s.Require().NoError(err)
			s.Contains(string(out.Library), tc.library)
			said, err := s.say("drunk", tc.doc)
			s.Require().NoError(err)
			s.Equal(tc.words, said.Sentence)
		})
	}
}

func (s *statusSuite) TestCoffeeRoundFormsAreRefusedAtTheirPaths() {
	const prefix = "status: not a status this engine can run: "
	const after = "maintenance[1].ends_after_given"
	const halve = "maintenance[1].rounds_halve_when_given"
	const either = ": write exactly one of turns and rounds"
	for _, tc := range []struct {
		name, doc, path, words string
		allow                  bool
	}{
		{"both units", strings.Replace(drunkAfterRounds, `"rounds":4`, `"rounds":4,"turns":4`, 1), after, either, true},
		{"neither unit", strings.Replace(drunkAfterRounds, `,"rounds":4`, "", 1), after, either, true},
		{"rounds outside bounds", strings.Replace(drunkAfterRounds, `"rounds":4`, `"rounds":1001`, 1), after + ".rounds", ": must be a whole number of one or more, at most 1000, such as 1 or 2", true},
		{"self halving", strings.Replace(drunkHalvesRounds, `"coffee"`, `"drunk"`, 1), halve, `: a status cannot wait to be given itself: "drunk" is this status's own id; a second giving of the same status is what again is for`, true},
		{"halving is held back", drunkHalvesRounds, halve, `: "rounds_halve_when_given" is built in the rules and not yet released to sites`, false},
		{"round count rides the parent hold", drunkAfterRounds, after, `: "ends_after_given" is built in the rules and not yet released to sites`, false},
	} {
		s.Run(tc.name, func() {
			_, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(tc.doc), AllowUnreleased: tc.allow})
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.Equal(tc.path, refusal.Path)
			s.Equal(prefix+tc.path+tc.words, err.Error())
		})
	}
}

func (s *statusSuite) TestRoundsAfterGivingSaysItsOwnEndingAndKeepsTheTurnReason() {
	for _, tc := range []struct{ reason, words string }{
		{"rounds_after_given_coffee", "its rounds after coffee ran out"},
		{"after_given_coffee", "its turns after coffee ran out"},
		{"given_coffee", "its holder was given coffee"},
	} {
		s.Run(tc.reason, func() {
			out, err := dndfx.SayEndReason(&dndfx.SayEndReasonInput{Reason: tc.reason})
			s.Require().NoError(err)
			s.True(out.Declared)
			s.Equal(tc.words, out.Words)
		})
	}
}
