// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func drunkKeptByGiver(doc string) string {
	return strings.Replace(doc, `"name":"Drunk",`, `"name":"Drunk","kept_by":"giver",`, 1)
}

func (s *statusSuite) TestReleasedRoundCountsCompileTheSameWithTheFlagUnset() {
	count := &status.Until{Rounds: 8}
	for _, tc := range []struct {
		name, doc string
		until     *status.Until
		kept      bool
	}{
		{"after coffee", drunkAfterRounds, nil, false},
		{"halves on coffee", drunkHalvesRounds, count, false},
		{"both", drunkBothRounds, count, false},
		{"kept after coffee", drunkKeptByGiver(drunkAfterRounds), nil, true},
		{"kept halves on coffee", drunkKeptByGiver(drunkHalvesRounds), count, true},
		{"kept both", drunkKeptByGiver(drunkBothRounds), count, true},
	} {
		s.Run(tc.name, func() {
			doc := json.RawMessage(tc.doc)
			below, err := status.Compile(&status.CompileInput{ID: "drunk", Status: doc, Until: tc.until, AllowUnreleased: true})
			s.Require().NoError(err, "control: the same status compiles below the line")
			above, err := status.Compile(&status.CompileInput{ID: "drunk", Status: doc, Until: tc.until})
			s.Require().NoError(err, "a site can write this status with the flag unset")
			s.Equal(below, above)
			s.Equal(tc.kept, above.KeptByGiver)
		})
	}
}

func (s *statusSuite) TestReleasedRoundCountsSayBothWordsWithTheFlagUnset() {
	doc := json.RawMessage(drunkBothRounds)
	below, err := status.Say(&status.SayInput{ID: "drunk", Status: doc, AllowUnreleased: true})
	s.Require().NoError(err, "control: the same status reads back below the line")
	above, err := status.Say(&status.SayInput{ID: "drunk", Status: doc})
	s.Require().NoError(err)
	s.Equal(below, above)
	s.Equal("Drunk: disadvantage on saving throws; disadvantage on attacks. It ends at the next rest, or ends 4 rounds after its holder is given coffee. Each time its holder is given coffee, the rounds it has left are halved, an odd number rounding down, and with one left it ends. A second giving is refused while it is held.", above.Sentence)
	s.T().Log(above.Sentence)
}

func (s *statusSuite) TestSiteRoundCountsStillRefuseTurnsAndRequireRounds() {
	const after = "maintenance[1].ends_after_given"
	const unitAdvice = ": write rounds, a whole number from 1 to 1000, such as rounds: 4"
	const prefix = "status: not a status this engine can run: "
	for _, tc := range []struct{ name, doc, path, words string }{
		{"turns key stays held", drunkAfterCoffee, after + ".turns", `: "turns" is built in the rules and not yet released to sites`},
		{"turn halving stays held", drunkHalvesDoc, "maintenance[1].turns_halve_when_given", `: "turns_halve_when_given" is built in the rules and not yet released to sites`},
		{"both keys", strings.Replace(drunkAfterRounds, `"rounds":4`, `"rounds":4,"turns":4`, 1), after, unitAdvice},
		{"neither key", strings.Replace(drunkAfterRounds, `,"rounds":4`, "", 1), after, unitAdvice},
	} {
		s.Run(tc.name, func() {
			doc := json.RawMessage(tc.doc)
			_, err := status.Compile(&status.CompileInput{ID: "drunk", Status: doc})
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.path, refusal.Path)
			s.Equal(prefix+tc.path+tc.words, err.Error())
			_, sayErr := status.Say(&status.SayInput{ID: "drunk", Status: doc})
			s.EqualError(sayErr, prefix+tc.path+tc.words)
			s.T().Log(err)
		})
	}
}

func (s *statusSuite) TestReleasedRoundCountWordsOfferOnlyTheSiteShape() {
	var offered []status.Word
	for _, word := range status.Words(&status.WordsInput{}).Words {
		if word.Place == status.PlaceEndsAfterGiven || (word.Place == status.PlaceMaintenance &&
			(word.Word == "ends_after_given" || word.Word == "rounds_halve_when_given" || word.Word == "turns_halve_when_given")) {
			offered = append(offered, word)
		}
	}
	s.Equal([]status.Word{
		{Word: "rounds_halve_when_given", Place: status.PlaceMaintenance, WrittenIn: status.PlaceMaintenance, Shape: status.ShapeText,
			Label: "each time its holder is given {value}, the rounds it has left are halved, an odd number rounding down, and with one left it ends"},
		{Word: "ends_after_given", Place: status.PlaceMaintenance, WrittenIn: status.PlaceMaintenance, Shape: status.ShapeEntries, Holds: status.PlaceEndsAfterGiven,
			Label: "ends {rounds} rounds after its holder is given {status}"},
		{Word: "status", Place: status.PlaceEndsAfterGiven, WrittenIn: status.PlaceEndsAfterGiven, Shape: status.ShapeText,
			Label: "the id of the status it waits for"},
		{Word: "rounds", Place: status.PlaceEndsAfterGiven, WrittenIn: status.PlaceEndsAfterGiven, Shape: status.ShapePositiveWholeNumber, Bounds: &status.Bounds{Min: 1, Max: 1000},
			Label: "how many rounds of the world pass once it is given"},
	}, offered)
}
