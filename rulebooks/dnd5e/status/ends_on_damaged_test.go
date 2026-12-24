// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status that ends when its holder takes damage (rpg-project#1690): ends_on: damaged.

const (
	// dazedDoc is Dazed: disadvantage on attacks; it ends at a rest, or when its holder takes damage.
	dazedDoc = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"}],"again":"refused"}`
	// dazedLibrary is the whole library Compile gives it.
	dazedLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"dazed":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"ends-1","part":"ends-1"}],"name":"Dazed"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"attack","side":"by_holder"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"ends-1":{"kind":"end_on","params":{"beat":"damage_received","reason":"damaged"}}}}`
	// dazedPlainDoc and dazedPlainLibrary are today's output for the same status without the word, by hand.
	dazedPlainDoc     = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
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
	_, err = status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(`{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"dawn"}],"again":"refused"}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Equal(`status: not a status this engine can run: maintenance[0].ends_on: "dawn" is not one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged"`, err.Error())
}

func (s *statusSuite) TestEndsOnDamagedSaysItself() {
	out, err := s.say("dazed", dazedDoc)
	s.Require().NoError(err)
	s.Equal("Dazed: disadvantage on attacks. It ends at the next rest, or ends when its holder takes damage. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[1]", Text: "ends when its holder takes damage"}, out.Parts[2])
}

// The old word is no word: an author who writes it is refused as for any value
// the table does not have, and the sentence lists the values it does.
func (s *statusSuite) TestTheOldWordHurtIsRefusedLikeAnyUnknownValue() {
	const withWord = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_on":%q}],"again":"refused"}`
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(fmt.Sprintf(withWord, "damaged"))})
	s.Require().NoError(err, "the new word compiles with the flag set")
	_, err = status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(fmt.Sprintf(withWord, "hurt"))})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Equal(`status: not a status this engine can run: maintenance[1].ends_on: "hurt" is not one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged"`, err.Error())

	const saveWhen = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"save_when":{"on":%q,"ability":"wisdom","dc":13,"ends_on":"success"}}],"again":"refused"}`
	_, err = status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(fmt.Sprintf(saveWhen, "damaged"))})
	s.Require().NoError(err, "the new word compiles in save_when")
	_, err = status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dazed", Status: json.RawMessage(fmt.Sprintf(saveWhen, "hurt"))})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Equal(`status: not a status this engine can run: maintenance[0].save_when.on: "hurt" is not one of: "turn ends", "damaged"`, err.Error())
}
