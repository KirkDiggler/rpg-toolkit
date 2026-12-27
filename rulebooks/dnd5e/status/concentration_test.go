// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// An author's status can be kept by concentration (rpg-project#1708):
// `concentration: constitution` in maintenance compiles to the existing
// concentration part, and is released to sites.

const (
	// concentrationBlessingDoc is Kathy's blessing: advantage on saving throws,
	// kept by its giver, kept by concentration, ending at a rest.
	concentrationBlessingDoc = `{"name":"Kathy's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"},{"ends_on":"rest"}],"again":"refused"}`
	// focusDoc is a status its receiver keeps up on itself: no giver is named.
	focusDoc     = `{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"}],"again":"refused"}`
	focusLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"focus":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"concentration","part":"concentration"}],"name":"Focus"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"concentration":{"kind":"concentration"}}}`
	// plainBlessingDoc is the blessing without the word, and its library is what
	// Compile gave it before the word existed.
	plainBlessingDoc     = `{"name":"Kathy's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	plainBlessingLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-blessing":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"empty","part":"empty"}],"name":"Kathy's blessing"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"empty":{"kind":"until_empty"},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

// 2. THE REFUSALS, EACH BY ITS SENTENCE.
func (s *statusSuite) TestTheConcentrationWordIsRefusedByItsSentences() {
	_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "focus", Status: json.RawMessage(focusDoc)})
	s.Require().NoError(err, "the same word, written once with its one value, compiles")
	const bad = `status: not a status this engine can run: `
	cases := map[string]struct {
		doc, says  string
		unreleased bool
	}{
		"another save": {`{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"luck"}],"again":"refused"}`,
			bad + `maintenance[0].concentration: "luck" is not one of: "strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"`, true},
		"not a word": {`{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":3}],"again":"refused"}`,
			bad + `maintenance[0].concentration: must be one of: "strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"`, true},
		"written twice": {`{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"},{"ends_on":"rest"},{"concentration":"constitution"}],"again":"refused"}`,
			bad + `maintenance[2].concentration: concentration is already written at maintenance[0]; a status is kept up by concentration once`, true},
	}
	for name, tc := range cases {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: tc.unreleased, ID: "focus", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// 3. IT SAYS ITSELF, with the words of the word.
func (s *statusSuite) TestAStatusKeptByConcentrationSaysItself() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(concentrationBlessingDoc)})
	s.Require().NoError(err)
	s.Equal("Kathy's blessing: advantage on saving throws. It ends when the one keeping it up takes damage and then fails a Constitution saving throw (10 or half the damage, the higher), or drops to zero hit points, or ends at the next rest. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is refused while it is held.", said.Sentence)
}

const (
	// prayerDoc is a prayer Kathy keeps up for Alice by concentration on a Wisdom
	// saving throw.
	prayerDoc = `{"name":"Kathy's prayer","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"wisdom"},{"ends_on":"rest"}],"again":"refused"}`
)

// IT SAYS THE SAVE it asks for.
func (s *statusSuite) TestAPrayerSaysItsWisdomSave() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "kathys-prayer", Status: json.RawMessage(prayerDoc)})
	s.Require().NoError(err)
	s.Equal("Kathy's prayer: advantage on saving throws. It ends when the one keeping it up takes damage and then fails a Wisdom saving throw (10 or half the damage, the higher), or drops to zero hit points, or ends at the next rest. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is refused while it is held.", said.Sentence)
}
