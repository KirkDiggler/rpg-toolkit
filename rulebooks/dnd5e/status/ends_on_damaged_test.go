// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status that ends when its holder takes damage (rpg-project#1690): ends_on: damaged.

const (
	// dazedDoc is Dazed: disadvantage on attacks; it ends at a rest, or when its holder takes damage.
	dazedDoc = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"}],"again":"ignored"}`
	// dazedLibrary is the whole library Compile gives it.
	dazedLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"dazed":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"ends-1","part":"ends-1"}],"name":"Dazed"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"attack","side":"by_holder"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"ends-1":{"kind":"end_on","params":{"beat":"damage_received","reason":"damaged"}}}}`
	// dazedPlainDoc and dazedPlainLibrary are today's output for the same status without the word, by hand.
	dazedPlainDoc     = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	dazedPlainLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"dazed":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Dazed"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"attack","side":"by_holder"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

func (s *statusSuite) TestCompileWithEndsOnDamagedCarriesThePartOnTheDamageBeat() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(dazedDoc)})
	s.Require().NoError(err)
	s.Equal(dazedLibrary, string(out.Library))
}

func (s *statusSuite) TestAStatusWithNoEndsOnDamagedIsExactlyWhatItWasBefore() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(dazedPlainDoc)})
	s.Require().NoError(err)
	s.Equal(dazedPlainLibrary, string(out.Library))
}

// An unknown ends_on word is refused by its sentence, which lists damaged.
func (s *statusSuite) TestAnUnknownEndsOnWordIsRefusedAndTheSentenceListsDamaged() {
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(dazedDoc)})
	s.Require().NoError(err, "the same status with a word the table has compiles")
	_, err = status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(`{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"dawn"}],"again":"ignored"}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Equal(`status: not a status this engine can run: maintenance[0].ends_on: "dawn" is not one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged"`, err.Error())
}

func (s *statusSuite) TestEndsOnDamagedSaysItself() {
	out, err := s.say("dazed", dazedDoc)
	s.Require().NoError(err)
	s.Equal("Dazed: disadvantage on attacks. It ends at the next rest, or ends when its holder takes damage. A second giving is ignored.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[1]", Text: "ends when its holder takes damage"}, out.Parts[2])
}
