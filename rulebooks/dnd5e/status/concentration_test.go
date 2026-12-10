// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// An author's status can be kept by concentration (rpg-project#1708):
// `concentration: constitution` in maintenance compiles to the existing
// concentration part, and is held back from sites.

const (
	// concentrationBlessingDoc is Kathy's blessing: advantage on saving throws,
	// kept by its giver, kept by concentration, ending at a rest.
	concentrationBlessingDoc = `{"name":"Kathy's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"},{"ends_on":"rest"}],"again":"ignored"}`
	// concentrationBlessingLibrary is the whole library Compile gives it: the
	// concentration part with no parameters, then the rest, then the part every
	// kept giving carries.
	concentrationBlessingLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-blessing":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"concentration","part":"concentration"},{"key":"ends-1","part":"ends-1"},{"key":"empty","part":"empty"}],"name":"Kathy's blessing"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"concentration":{"kind":"concentration"},"empty":{"kind":"until_empty"},"ends-1":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
	// focusDoc is a status its receiver keeps up on itself: no giver is named.
	focusDoc     = `{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"}],"again":"ignored"}`
	focusLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"focus":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"concentration","part":"concentration"}],"name":"Focus"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"concentration":{"kind":"concentration"}}}`
	// plainBlessingDoc is the blessing without the word, and its library is what
	// Compile gave it before the word existed.
	plainBlessingDoc     = `{"name":"Kathy's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	plainBlessingLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-blessing":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"empty","part":"empty"}],"name":"Kathy's blessing"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"empty":{"kind":"until_empty"},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
	// markDoc is a name only, kept up by concentration.
	markDoc     = `{"name":"Watched","kept_by":"giver","maintenance":[{"concentration":"constitution"}]}`
	markLibrary = `{"definitions":{"watched":{"coordinator":"user","maintenance":[{"key":"concentration","part":"concentration"},{"key":"empty","part":"empty"}],"name":"Watched"}},"parts":{"concentration":{"kind":"concentration"},"empty":{"kind":"until_empty"}}}`
	// besideDoc has every other kind of ending beside concentration.
	besideDoc     = `{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"concentration":"constitution"}],"again":"ignored"}`
	besideLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"focus":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"concentration","part":"concentration"},{"key":"lapse","part":"lapse"},{"key":"turns","part":"turns"},{"key":"save","part":"save"}],"name":"Focus"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"concentration":{"kind":"concentration"},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"lapse":{"kind":"lapse"},"save":{"kind":"end_on_save","params":{"ability":"wis","dc":13}},"turns":{"kind":"duration","params":{"turn_ends":4}}}}`
)

// 1. THE WORD COMPILES TO THE ONE CONCENTRATION PART: kept by its giver, the
// giving's own record is the giver's; written alone, it is the receiver's.
func (s *statusSuite) TestTheConcentrationWordCompilesToTheConcentrationPart() {
	for name, tc := range map[string]struct{ id, doc, library string }{
		"kept by its giver":    {"kathys-blessing", concentrationBlessingDoc, concentrationBlessingLibrary},
		"kept by its receiver": {"focus", focusDoc, focusLibrary},
		"a name only":          {"watched", markDoc, markLibrary},
	} {
		s.Run(name, func() {
			out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: tc.id, Status: json.RawMessage(tc.doc)})
			s.Require().NoError(err)
			s.Equal(tc.library, string(out.Library))
		})
	}
}

// 1b. BESIDE EVERY OTHER ENDING, and a status without the word compiles to what
// it did before it. (The pure Compile: a plain blessing's library has the same
// parts as the first test's with the word taken out.)
func (s *statusSuite) TestTheConcentrationWordSitsBesideTheOtherEndings() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "focus", Status: json.RawMessage(besideDoc),
		Until: &status.Until{Rounds: 3, Turns: turns(4), Save: &status.UntilSave{Ability: "wisdom", DC: 13}}})
	s.Require().NoError(err)
	s.Equal(besideLibrary, string(out.Library))

	plain, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(plainBlessingDoc)})
	s.Require().NoError(err)
	s.Equal(plainBlessingLibrary, string(plain.Library))
}

// 2. THE REFUSALS, EACH BY ITS SENTENCE.
func (s *statusSuite) TestTheConcentrationWordIsRefusedByItsSentences() {
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "focus", Status: json.RawMessage(focusDoc)})
	s.Require().NoError(err, "the same word, written once with its one value, compiles")
	const bad = `status: not a status this engine can run: `
	cases := map[string]struct {
		doc, says  string
		unreleased bool
	}{
		"held back from a site": {focusDoc, bad + `maintenance[0].concentration: "concentration" is built in the rules and not yet released to sites`, false},
		"another save": {`{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"wisdom"}],"again":"ignored"}`,
			bad + `maintenance[0].concentration: "wisdom" is not one of: "constitution"`, true},
		"not a word": {`{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":3}],"again":"ignored"}`,
			bad + `maintenance[0].concentration: must be one of: "constitution"`, true},
		"written twice": {`{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"},{"ends_on":"rest"},{"concentration":"constitution"}],"again":"ignored"}`,
			bad + `maintenance[2].concentration: concentration is already written at maintenance[0]; a status is kept up by concentration once`, true},
	}
	for name, tc := range cases {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: tc.unreleased, ID: "focus", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// 3. IT SAYS ITSELF, with the words of the word.
func (s *statusSuite) TestAStatusKeptByConcentrationSaysItself() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(concentrationBlessingDoc)})
	s.Require().NoError(err)
	s.Equal("Kathy's blessing: advantage on saving throws. It ends when the one keeping it up is hurt and then fails a Constitution saving throw (10 or half the damage, the higher), or drops to zero hit points, or ends at the next rest. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is ignored.", said.Sentence)
}
