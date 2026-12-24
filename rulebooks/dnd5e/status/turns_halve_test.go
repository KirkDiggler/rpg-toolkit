// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status whose turns are halved when its holder is given another, by name
// (rpg-project#1686). The author writes turns_halve_when_given: <id> in
// maintenance; it is not an ending, and it halves only the giver's count.

const (
	// drunkHalvesDoc is Drunk: disadvantage on saving throws; it ends at a rest,
	// and its turns halve when its holder is given coffee.
	drunkHalvesDoc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"turns_halve_when_given":"coffee"}],"again":"refused"}`

	// drunkHalvesLibrary is the whole library Compile gives it when it is given
	// for 8 of its holder's turns.
	drunkHalvesLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"drunk":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"turns","part":"turns"}],"name":"Drunk"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"turns":{"kind":"duration","params":{"halved_by":["coffee"],"turn_ends":8}}}}`

	// drunkTurns8Library is today's library for the plain Drunk given for 8
	// turns: written by hand, byte for byte, before the word existed.
	drunkTurns8Library = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"drunk":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"turns","part":"turns"}],"name":"Drunk"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"turns":{"kind":"duration","params":{"turn_ends":8}}}}`
)

func (s *statusSuite) compileHalves(doc string, until *status.Until) (*status.CompileOutput, error) {
	return status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "drunk", Status: json.RawMessage(doc), Until: until})
}

func (s *statusSuite) TestCompileWithTurnsHalveAndACountCarriesTheNameOnTheCount() {
	out, err := s.compileHalves(drunkHalvesDoc, &status.Until{Turns: turns(8)})
	s.Require().NoError(err)
	s.Equal(drunkHalvesLibrary, string(out.Library))
}

// Without a count of turns there is nothing to halve: not refused, and exactly
// what the status would be without the word.
func (s *statusSuite) TestCompileWithTurnsHalveAndNoCountIsWhatItWouldBeWithoutTheWord() {
	out, err := s.compileHalves(drunkHalvesDoc, nil)
	s.Require().NoError(err)
	s.Equal(drunkPlainLibrary, string(out.Library))
}

// Additive, byte for byte: the same status without the word, with a count of turns.
func (s *statusSuite) TestAStatusWithNoTurnsHalveAndACountIsExactlyWhatItWasBefore() {
	out, err := s.compileHalves(drunkPlainDoc, &status.Until{Turns: turns(8)})
	s.Require().NoError(err)
	s.Equal(drunkTurns8Library, string(out.Library))
}

func (s *statusSuite) TestTurnsHalveCanBeWrittenForSeveralNamesBesideEveryEnding() {
	const doc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"turns_halve_when_given":"coffee"},{"ends_on":"rest"},{"ends_when_given":"a-priest"},{"ends_after_given":{"status":"tea","turns":4}},{"turns_halve_when_given":"a-tavern-in-another-castle"}],"again":"refused"}`
	out, err := s.compileHalves(doc, &status.Until{Turns: turns(8)})
	s.Require().NoError(err)
	var lib struct {
		Parts map[string]struct {
			Params json.RawMessage `json:"params"`
		} `json:"parts"`
	}
	s.Require().NoError(json.Unmarshal(out.Library, &lib))
	s.Equal(`{"halved_by":["coffee","a-tavern-in-another-castle"],"turn_ends":8}`, string(lib.Parts["turns"].Params))
	s.Equal(`{"given":"tea","turns":4}`, string(lib.Parts["after-given"].Params), "the count an ends_after_given keeps is not touched")
}

func (s *statusSuite) TestTurnsHalveIsRefusedByItsSentence() {
	ok, err := s.compileHalves(drunkHalvesDoc, &status.Until{Turns: turns(8)})
	s.Require().NoError(err)
	s.Equal(drunkHalvesLibrary, string(ok.Library))
	with := func(rules string) string {
		return `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[` + rules + `],"again":"refused"}`
	}
	const bad = `status: not a status this engine can run: `
	for _, tc := range []struct{ name, doc, says string }{
		{"empty name", with(`{"ends_on":"rest"},{"turns_halve_when_given":""}`), bad + `maintenance[1].turns_halve_when_given: must be non-empty text`},
		{"blank name", with(`{"ends_on":"rest"},{"turns_halve_when_given":"  "}`), bad + `maintenance[1].turns_halve_when_given: must be non-empty text`},
		{"itself", with(`{"ends_on":"rest"},{"turns_halve_when_given":"drunk"}`),
			bad + `maintenance[1].turns_halve_when_given: a status cannot wait to be given itself: "drunk" is this status's own id; a second giving of the same status is what again is for`},
		{"the same name twice", with(`{"ends_on":"rest"},{"turns_halve_when_given":"coffee"},{"turns_halve_when_given":"coffee"}`),
			bad + `maintenance[2].turns_halve_when_given: "coffee" is already written at maintenance[1]; write each name once`},
		{"its only maintenance", with(`{"turns_halve_when_given":"coffee"}`), bad + `maintenance: needs at least one rule, or the status would never end`},
	} {
		s.Run(tc.name, func() {
			_, err := s.compileHalves(tc.doc, &status.Until{Turns: turns(8)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

func (s *statusSuite) TestTurnsHalveSaysItself() {
	out, err := s.say("drunk", drunkHalvesDoc)
	s.Require().NoError(err)
	s.Equal("Drunk: disadvantage on saving throws. It ends at the next rest. Each time its holder is given coffee, the turns it has left are halved, an odd number rounding down, and with one left it ends. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[1]", Text: "each time its holder is given coffee, the turns it has left are halved, an odd number rounding down, and with one left it ends"}, out.Parts[2])
}
