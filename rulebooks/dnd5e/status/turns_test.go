// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// today is the library text Compile gave for heldStatus BEFORE a giving could
// say turns, captured from origin/main 8a2be504: without an until, and with
// rounds 3.
const (
	todayPlain  = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"held":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Held"}},"parts":{"change-0":{"kind":"cannot","params":{"what":["move"]}},"ends-0":{"kind":"end_on","params":{"beat":"run_end","reason":"run_ended"}}}}`
	todayRounds = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"held":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"lapse","part":"lapse"}],"name":"Held"}},"parts":{"change-0":{"kind":"cannot","params":{"what":["move"]}},"ends-0":{"kind":"end_on","params":{"beat":"run_end","reason":"run_ended"}},"lapse":{"kind":"lapse"}}}`
)

// turnsRefusal is the one sentence a turns count outside its bounds is refused
// with, after the fixed prefix.
const turnsRefusal = "status: not a status this engine can run: until.turns must be a whole number of one or more, at most 1000"

func turns(n int) *int { return &n }

// endings reads a compiled library: each ending part's kind, in the order the
// definition lists them, and the parameter text of each duration part exactly
// as compiled.
func endings(s *statusSuite, library json.RawMessage) (kinds, params []string) {
	var doc struct {
		Definitions map[string]struct {
			Maintenance []struct{ Part string } `json:"maintenance"`
		} `json:"definitions"`
		Parts map[string]struct {
			Kind   string          `json:"kind"`
			Params json.RawMessage `json:"params"`
		} `json:"parts"`
	}
	s.Require().NoError(json.Unmarshal(library, &doc))
	for _, m := range doc.Definitions["held"].Maintenance {
		part := doc.Parts[m.Part]
		kinds = append(kinds, part.Kind)
		if part.Kind == "duration" {
			params = append(params, string(part.Params))
		}
	}
	return kinds, params
}

func (s *statusSuite) TestCompileWithTurnsAddsADurationPartWithTheCount() {
	out, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{Turns: turns(6)}})
	s.Require().NoError(err)
	kinds, params := endings(s, out.Library)
	s.Equal([]string{"end_on", "duration"}, kinds)
	// Exactly this, so there is no grace turn: skip_first is not there.
	s.Equal([]string{`{"turn_ends":6}`}, params)
}

func (s *statusSuite) TestCompileWithTurnsAndRoundsAddsBothParts() {
	out, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{Rounds: 3, Turns: turns(6)}})
	s.Require().NoError(err)
	kinds, params := endings(s, out.Library)
	s.Equal([]string{"end_on", "lapse", "duration"}, kinds)
	// Exactly this, so there is no grace turn: skip_first is not there.
	s.Equal([]string{`{"turn_ends":6}`}, params)
}

// THE ADDITIVE PIN: a giving that says no turns compiles to the text it did
// before turns existed.
func (s *statusSuite) TestCompileWithNoTurnsIsExactlyWhatItWasBefore() {
	plain, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus)})
	s.Require().NoError(err)
	s.Equal(todayPlain, string(plain.Library))
	rounds, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{Rounds: 3}})
	s.Require().NoError(err)
	s.Equal(todayRounds, string(rounds.Library))
}

func (s *statusSuite) TestCompileRefusesTurnsOutsideItsBoundsByItsSentence() {
	for _, n := range []int{1, 1000} {
		out, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{Turns: turns(n)}})
		s.Require().NoError(err)
		s.NotEmpty(out.Library)
	}
	for _, n := range []int{0, -1, 1001} {
		_, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{Turns: turns(n)}})
		s.Require().Error(err)
		s.True(errors.Is(err, status.ErrBadStatus))
		s.Equal(turnsRefusal, err.Error())
	}
}

// Rounds left at zero beside turns means rounds were not given; rounds left at
// zero alone is still refused, as it was.
func (s *statusSuite) TestCompileStillRefusesAnUntilThatSaysNothing() {
	_, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{}})
	s.Require().Error(err)
	s.Equal("status: not a status this engine can run: until.rounds must be a whole number of one or more, at most 1000", err.Error())
}

func (s *statusSuite) TestCompileRefusesTurnsOnAStatusThatHoldsNothingWithTheSentenceRoundsGets() {
	const march = `{"name":"Marched","when_given":[{"rounds":2}]}`
	_, byRounds := status.Compile(&status.CompileInput{ID: "marched", Status: json.RawMessage(march), Until: &status.Until{Rounds: 3}})
	s.Require().Error(byRounds)
	s.Equal("status: not a status this engine can run: until: a status with no changes holds nothing, so it has no time to last", byRounds.Error())
	_, byTurns := status.Compile(&status.CompileInput{ID: "marched", Status: json.RawMessage(march), Until: &status.Until{Turns: turns(3)}})
	s.Require().Error(byTurns)
	s.Equal(byRounds.Error(), byTurns.Error())
}
