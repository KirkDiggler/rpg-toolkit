// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status that ends when its holder is given another, by name
// (rpg-project#1675). The author writes the id they would write in
// `status: <id>`.

const (
	// cursedDoc is Cursed: it keeps its holder from moving, and the only thing
	// that lifts it is being given Kathy's blessing.
	cursedDoc = `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"kathys-blessing"}],"again":"refused"}`

	// cursedLibrary is the whole library Compile gives it.
	cursedLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"cursed":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Cursed"}},"parts":{"change-0":{"kind":"cannot","params":{"what":["move"]}},"ends-0":{"kind":"end_when_given","params":{"given":"kathys-blessing"}}}}`

	// cursedBesideLibrary is the same status that also ends at a rest, and is
	// given for three rounds: each ending beside the others.
	cursedBesideDoc = `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"},{"ends_when_given":"kathys-blessing"},{"ends_when_given":"a-priest"}],"again":"refused"}`
)

func (s *statusSuite) TestCompileWithEndsWhenGivenCarriesThePartWithTheName() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(cursedDoc)})
	s.Require().NoError(err)
	s.Equal(cursedLibrary, string(out.Library))
}

func (s *statusSuite) TestEndsWhenGivenStandsBesideEndsOnAndACountAndSeveralOfItself() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(cursedBesideDoc), Until: &status.Until{Rounds: 3, Turns: turns(6)}})
	s.Require().NoError(err)
	var doc struct {
		Definitions map[string]struct {
			Maintenance []struct{ Part string } `json:"maintenance"`
		} `json:"definitions"`
		Parts map[string]struct {
			Kind   string          `json:"kind"`
			Params json.RawMessage `json:"params"`
		} `json:"parts"`
	}
	s.Require().NoError(json.Unmarshal(out.Library, &doc))
	var got []string
	for _, m := range doc.Definitions["cursed"].Maintenance {
		part := doc.Parts[m.Part]
		got = append(got, m.Part+" "+part.Kind+" "+string(part.Params))
	}
	s.Equal([]string{
		`ends-0 end_on {"beat":"rest","reason":"rested"}`,
		`ends-1 end_when_given {"given":"kathys-blessing"}`,
		`ends-2 end_when_given {"given":"a-priest"}`,
		`lapse lapse `,
		`turns duration {"turn_ends":6}`,
	}, got)
}

// A status that only waits to be lifted is a mark with only this ending: it
// has the end the rule asks for.
func (s *statusSuite) TestAMarkWithOnlyEndsWhenGivenHasItsEnd() {
	const doc = `{"name":"Cursed","maintenance":[{"ends_when_given":"kathys-blessing"}]}`
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(doc)})
	s.Require().NoError(err)
	s.Equal("cursed", out.DefinitionID, "a mark with this ending is held, so it has a definition")
	s.Contains(string(out.Library), `"ends-0":{"kind":"end_when_given","params":{"given":"kathys-blessing"}}`)
}

// The name need not exist where the status is compiled: the one who lifts it
// may be in another encounter.
func (s *statusSuite) TestEndsWhenGivenNamesAStatusThatIsNotKnownHere() {
	const doc = `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"a-priest-in-another-castle"}],"again":"refused"}`
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(doc)})
	s.Require().NoError(err)
	s.Contains(string(out.Library), `"params":{"given":"a-priest-in-another-castle"}`)
}

func (s *statusSuite) TestEndsWhenGivenIsRefusedByItsSentence() {
	// the same status with a name compiles, so a refusal below is about the name.
	ok, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(cursedDoc)})
	s.Require().NoError(err)
	s.Require().NotNil(ok)
	s.Equal(cursedLibrary, string(ok.Library))
	for _, tc := range []struct{ name, doc, says string }{
		{"itself", `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"cursed"}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_when_given: a status cannot wait to be given itself: "cursed" is this status's own id; a second giving of the same status is what again is for`},
		{"empty", `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":""}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_when_given: must be non-empty text`},
		{"blank", `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"   "}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_when_given: must be non-empty text`},
		{"not text", `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":3}],"again":"refused"}`,
			`status: not a status this engine can run: maintenance[0].ends_when_given: must be non-empty text`},
	} {
		s.Run(tc.name, func() {
			out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Nil(out)
			s.Equal(tc.says, err.Error())
		})
	}
}

// It says itself, in the table's words and in the part's own.
func (s *statusSuite) TestEndsWhenGivenSaysItself() {
	out, err := s.say("cursed", cursedDoc)
	s.Require().NoError(err)
	s.Equal("Cursed: cannot move by its own will. It ends when its holder is given kathys-blessing. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[0]", Text: "ends when its holder is given kathys-blessing"}, out.Parts[1])
}

// The ones that came before are unmoved: a status with no ends_when_given
// compiles to the text it did before this word existed (todayPlain and
// todayRounds, pinned from before turns existed, are the bytes).
func (s *statusSuite) TestAStatusWithNoEndsWhenGivenIsExactlyWhatItWasBefore() {
	plain, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "held", Status: json.RawMessage(heldStatus)})
	s.Require().NoError(err)
	s.Equal(todayPlain, string(plain.Library))
}

// ends_when_given is released to sites (rpg-project#1730): written with the
// low-level flag UNSET, a status that waits to be lifted compiles to exactly
// what it compiles to with the flag set, and Say says it.
func (s *statusSuite) TestEndsWhenGivenIsReleasedToSites() {
	below, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "cursed", Status: json.RawMessage(cursedDoc)})
	s.Require().NoError(err, "below the line it compiles")
	s.Require().NotEmpty(below.Library)

	above, err := status.Compile(&status.CompileInput{ID: "cursed", Status: json.RawMessage(cursedDoc)})
	s.Require().NoError(err, "above the line it compiles too")
	s.Equal(string(below.Library), string(above.Library))
	s.Equal(cursedLibrary, string(above.Library))

	said, err := status.Say(&status.SayInput{ID: "cursed", Status: json.RawMessage(cursedDoc)})
	s.Require().NoError(err)
	s.Equal("Cursed: cannot move by its own will. It ends when its holder is given kathys-blessing. A second giving is refused while it is held.", said.Sentence)
}
