// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// today is the library text Compile gave for heldStatus BEFORE a giving could
// say turns, captured from origin/main 8a2be504: without an until, and with
// rounds 3.

func turns(n int) *int { return &n }

// Rounds left at zero beside turns means rounds were not given; rounds left at
// zero alone is still refused, as it was.
func (s *statusSuite) TestCompileStillRefusesAnUntilThatSaysNothing() {
	_, err := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{}})
	s.Require().Error(err)
	s.Equal("status: not a status this engine can run: until.rounds must be a whole number of one or more, at most 1000", err.Error())
}

func (s *statusSuite) TestCompileRefusesTurnsOnAStatusThatHoldsNothingWithTheSentenceRoundsGets() {
	const march = `{"name":"Marched","when_given":[{"rounds":2}]}`
	_, byRounds := status.CompileStatus(&status.CompileInput{ID: "marched", Status: json.RawMessage(march), Until: &status.Until{Rounds: 3}})
	s.Require().Error(byRounds)
	s.Equal("status: not a status this engine can run: until: a status with no changes holds nothing, so it has no time to last", byRounds.Error())
	_, byTurns := status.CompileStatus(&status.CompileInput{ID: "marched", Status: json.RawMessage(march), Until: &status.Until{Turns: turns(3)}})
	s.Require().Error(byTurns)
	s.Equal(byRounds.Error(), byTurns.Error())
}
