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
	// rest, or 4 of its holder's turns after its holder is given coffee.
	drunkAfterCoffeeDoc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}}],"again":"ignored"}`

	// drunkAfterCoffeeOnlyDoc is the same with the new word alone.
	drunkAfterCoffeeOnlyDoc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_after_given":{"status":"coffee","turns":4}}],"again":"ignored"}`

	// drunkAfterCoffeeOnlyLibrary is the whole library Compile gives it.
	drunkAfterCoffeeOnlyLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"drunk":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"after-given","part":"after-given"}],"name":"Drunk"}},"parts":{"after-given":{"kind":"end_after_given","params":{"given":"coffee","turns":4}},"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}}}}`

	// drunkPlainDoc and drunkPlainLibrary are today's output for a status that
	// does not use the new word: the bytes were written by hand before the word
	// existed.
	drunkPlainDoc     = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	drunkPlainLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"drunk":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Drunk"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

func (s *statusSuite) TestCompileWithEndsAfterGivenCarriesThePartWithTheNameAndTheNumber() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "drunk", Status: json.RawMessage(drunkAfterCoffeeOnlyDoc)})
	s.Require().NoError(err)
	s.Equal(drunkAfterCoffeeOnlyLibrary, string(out.Library))
}

func (s *statusSuite) TestEndsAfterGivenStandsBesideEveryOtherEnding() {
	const doc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_when_given":"a-priest"},{"ends_after_given":{"status":"coffee","turns":4}},{"ends_after_given":{"status":"tea","turns":2}}],"again":"ignored"}`
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "drunk", Status: json.RawMessage(doc), Until: &status.Until{Rounds: 3, Turns: turns(6)}})
	s.Require().NoError(err)
	var lib struct {
		Definitions map[string]struct {
			Maintenance []struct{ Part string } `json:"maintenance"`
		} `json:"definitions"`
		Parts map[string]struct {
			Kind   string          `json:"kind"`
			Params json.RawMessage `json:"params"`
		} `json:"parts"`
	}
	s.Require().NoError(json.Unmarshal(out.Library, &lib))
	var got []string
	for _, m := range lib.Definitions["drunk"].Maintenance {
		part := lib.Parts[m.Part]
		got = append(got, m.Part+" "+part.Kind+" "+string(part.Params))
	}
	s.Equal([]string{
		`ends-0 end_on {"beat":"rest","reason":"rested"}`,
		`ends-1 end_when_given {"given":"a-priest"}`,
		`after-given end_after_given {"given":"coffee","turns":4}`,
		`after-given-2 end_after_given {"given":"tea","turns":2}`,
		`lapse lapse `,
		`turns duration {"turn_ends":6}`,
	}, got)
}

// The name need not exist where the status is compiled.
func (s *statusSuite) TestEndsAfterGivenNamesAStatusThatIsNotKnownHere() {
	const doc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_after_given":{"status":"a-tavern-in-another-castle","turns":4}}],"again":"ignored"}`
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "drunk", Status: json.RawMessage(doc)})
	s.Require().NoError(err)
	s.Contains(string(out.Library), `"params":{"given":"a-tavern-in-another-castle","turns":4}`)
}

func (s *statusSuite) TestEndsAfterGivenIsRefusedByItsSentence() {
	// the same status with a name and a number compiles, so a refusal below is
	// about what differs.
	ok, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "drunk", Status: json.RawMessage(drunkAfterCoffeeOnlyDoc)})
	s.Require().NoError(err)
	s.Equal(drunkAfterCoffeeOnlyLibrary, string(ok.Library))
	with := func(word string) string {
		return `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_after_given":` + word + `}],"again":"ignored"}`
	}
	const at = `status: not a status this engine can run: maintenance[0].ends_after_given`
	for _, tc := range []struct{ name, doc, says string }{
		{"no turns", with(`{"status":"coffee","turns":0}`), at + `.turns: must be a whole number of one or more, at most 1000, such as 1 or 2`},
		{"too many turns", with(`{"status":"coffee","turns":1001}`), at + `.turns: must be a whole number of one or more, at most 1000, such as 1 or 2`},
		{"negative turns", with(`{"status":"coffee","turns":-3}`), at + `.turns: must be a whole number of one or more, at most 1000, such as 1 or 2`},
		{"turns not a number", with(`{"status":"coffee","turns":"four"}`), at + `.turns: must be a whole number of one or more, at most 1000, such as 1 or 2`},
		{"empty name", with(`{"status":"","turns":4}`), at + `.status: must be non-empty text`},
		{"blank name", with(`{"status":"   ","turns":4}`), at + `.status: must be non-empty text`},
		{"name not text", with(`{"status":3,"turns":4}`), at + `.status: must be non-empty text`},
		{"itself", with(`{"status":"drunk","turns":4}`),
			at + `.status: a status cannot wait to be given itself: "drunk" is this status's own id; a second giving of the same status is what again is for`},
		{"no name", with(`{"turns":4}`), at + `.status: is missing; write status: <the id of what it waits for>`},
		{"no turns written", with(`{"status":"coffee"}`), at + `.turns: is missing; write turns: <how many of its holder's turns>`},
		{"another word", with(`{"status":"coffee","turns":4,"rounds":2}`), at + `.rounds: not a word of ends_after_given; one of: status, turns`},
		{"not an object", with(`"coffee"`), at + `: must be an object of: status, turns`},
	} {
		s.Run(tc.name, func() {
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "drunk", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// The self-naming refusal is the sentence ends_when_given already has, made
// true of both words: it names the status, not the word.
func (s *statusSuite) TestTheSelfNamingSentenceIsTheSameForBothWords() {
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"cursed"}],"again":"ignored"}`)})
	s.Require().Error(err)
	s.Equal(`status: not a status this engine can run: maintenance[0].ends_when_given: a status cannot wait to be given itself: "cursed" is this status's own id; a second giving of the same status is what again is for`, err.Error())
	_, err = status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_after_given":{"status":"cursed","turns":2}}],"again":"ignored"}`)})
	s.Require().Error(err)
	s.Equal(`status: not a status this engine can run: maintenance[0].ends_after_given.status: a status cannot wait to be given itself: "cursed" is this status's own id; a second giving of the same status is what again is for`, err.Error())
}

// It says itself, in the table's words and in the part's own.
func (s *statusSuite) TestEndsAfterGivenSaysItself() {
	out, err := s.say("drunk", drunkAfterCoffeeDoc)
	s.Require().NoError(err)
	s.Equal("Drunk: disadvantage on saving throws. It ends at the next rest, or ends 4 of its holder's turns after its holder is given coffee. A second giving is ignored.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[1]", Text: "ends 4 of its holder's turns after its holder is given coffee"}, out.Parts[2])
}

// The ones that came before are unmoved: a status without the new word
// compiles to the bytes it did before the word existed.
func (s *statusSuite) TestAStatusWithNoEndsAfterGivenIsExactlyWhatItWasBefore() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "drunk", Status: json.RawMessage(drunkPlainDoc)})
	s.Require().NoError(err)
	s.Equal(drunkPlainLibrary, string(out.Library))
}
