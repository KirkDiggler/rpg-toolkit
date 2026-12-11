// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// An author's status can ask its keeper for a saving throw when something
// happens (rpg-project#1712): `save_when: { on, ability, dc, ends_on }` in
// maintenance, every field written, held back from sites.

const (
	// bardsSongDoc is Kathy's song: kept by its giver, one at a time in the group
	// song, a Charisma saving throw of 10 or half the damage when it takes damage, a failure
	// ends it, and it ends when dropped to zero.
	bardsSongDoc = `{"name":"Kathy's song","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"one_at_a_time":"song"},{"save_when":{"on":"damaged","ability":"charisma","dc":"half the damage","ends_on":"failure"}},{"ends_on":"dropped to zero"}],"again":"ignored"}`
	// fearDoc ends on a success when its holder takes damage (a Wisdom save of 12).
	fearDoc = `{"name":"Fear","changes":[{"disadvantage":"attacks"}],"maintenance":[{"save_when":{"on":"damaged","ability":"wisdom","dc":12,"ends_on":"success"}}],"again":"ignored"}`
	// fearLibrary is what Compile gives it.
	fearLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"fear":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"save-when","part":"save-when"}],"name":"Fear"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"attack","side":"by_holder"}},"save-when":{"kind":"end_on_save","params":{"ability":"wis","dc":12,"ends_on":"success","on":"damaged"}}}}`
	// dreadDoc asks at a turn's end and ends on a failure.
	dreadDoc = `{"name":"Dread","changes":[{"disadvantage":"saves"}],"maintenance":[{"save_when":{"on":"turn ends","ability":"wisdom","dc":13,"ends_on":"failure"}},{"ends_on":"rest"}],"again":"ignored"}`
)

// 5. THE WORD COMPILES TO THE PART THAT ASKS, by exact library text, for two combinations.
func (s *statusSuite) TestTheSaveWhenWordCompilesToTheAskingPart() {
	song, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-song", Status: json.RawMessage(bardsSongDoc)})
	s.Require().NoError(err)
	s.Equal(`{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-song":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"save-when","part":"save-when"},{"key":"ends-1","part":"ends-1"},{"key":"group","part":"group"},{"key":"empty","part":"empty"}],"name":"Kathy's song"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"empty":{"kind":"until_empty"},"ends-1":{"kind":"end_on","params":{"beat":"dropped_to_zero","reason":"dropped_to_zero"}},"group":{"kind":"one_at_a_time","params":{"group":"song"}},"save-when":{"kind":"end_on_save","params":{"ability":"cha","dc_from":"damage","ends_on":"failure","on":"damaged"}}}}`, string(song.Library))

	fear, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "fear", Status: json.RawMessage(fearDoc)})
	s.Require().NoError(err)
	s.Equal(fearLibrary, string(fear.Library))
}

// THE REFUSALS, each by its sentence.
func (s *statusSuite) TestTheSaveWhenWordIsRefusedByItsSentences() {
	const bad = `status: not a status this engine can run: `
	write := func(rules string) string {
		return `{"name":"Fear","changes":[{"disadvantage":"attacks"}],"maintenance":[` + rules + `],"again":"ignored"}`
	}
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "fear", Status: json.RawMessage(fearDoc)})
	s.Require().NoError(err, "the word with every field compiles")
	cases := map[string]struct {
		doc, says  string
		unreleased bool
	}{
		"held back from a site": {fearDoc, bad + `maintenance[0].save_when: "save_when" is built in the rules and not yet released to sites`, false},
		"no moment":             {write(`{"save_when":{"ability":"wisdom","dc":12,"ends_on":"success"}}`), bad + `maintenance[0].save_when.on: is missing; write on: <turn ends or damaged>`, true},
		"no ability":            {write(`{"save_when":{"on":"damaged","dc":12,"ends_on":"success"}}`), bad + `maintenance[0].save_when.ability: is missing; write ability: <an ability>`, true},
		"no difficulty":         {write(`{"save_when":{"on":"damaged","ability":"wisdom","ends_on":"success"}}`), bad + `maintenance[0].save_when.dc: is missing; write dc: <a number from 1 to 30, or half the damage>`, true},
		"no answer":             {write(`{"save_when":{"on":"damaged","ability":"wisdom","dc":12}}`), bad + `maintenance[0].save_when.ends_on: is missing; write ends_on: <success or failure>`, true},
		"half the damage at a turn's end": {write(`{"save_when":{"on":"turn ends","ability":"wisdom","dc":"half the damage","ends_on":"failure"}}`),
			bad + `maintenance[0].save_when.dc: half the damage is asked for only when on takes damage`, true},
		"a difficulty too high": {write(`{"save_when":{"on":"damaged","ability":"wisdom","dc":31,"ends_on":"success"}}`),
			bad + `maintenance[0].save_when.dc: must be a whole number from 1 to 30, or half the damage`, true},
		"an unknown moment": {write(`{"save_when":{"on":"sometimes","ability":"wisdom","dc":12,"ends_on":"success"}}`),
			bad + `maintenance[0].save_when.on: "sometimes" is not one of: "turn ends", "damaged"`, true},
		"written twice": {write(`{"save_when":{"on":"damaged","ability":"wisdom","dc":12,"ends_on":"success"}},{"save_when":{"on":"turn ends","ability":"wisdom","dc":12,"ends_on":"success"}}`),
			bad + `maintenance[1].save_when: save_when is already written at maintenance[0]; a status writes it once`, true},
	}
	for name, tc := range cases {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: tc.unreleased, ID: "fear", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// IT SAYS ITSELF, apart from the endings.
func (s *statusSuite) TestASaveWhenStatusSaysItself() {
	song, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "kathys-song", Status: json.RawMessage(bardsSongDoc)})
	s.Require().NoError(err)
	s.Equal("Kathy's song: advantage on saving throws. It ends when the holder drops to zero hit points. A new giving of the group song by the same keeper replaces it. When its holder takes damage, it asks its holder for a charisma saving throw against 10 or half the damage, the higher, and a failure ends it. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is ignored.", song.Sentence)

	fear, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "fear", Status: json.RawMessage(fearDoc)})
	s.Require().NoError(err)
	s.Equal("Fear: disadvantage on attacks. When its holder takes damage, it asks its holder for a wisdom saving throw against 12, and a success ends it. A second giving is ignored.", fear.Sentence)
}

// A TURN-END COMBINATION, asked at the end of the holder's turn, a failure ends it.
func (s *statusSuite) TestTheSaveWhenWordAtATurnsEndEndsOnAFailure() {
	dread, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "dread", Status: json.RawMessage(dreadDoc)})
	s.Require().NoError(err)
	s.Equal(`{"benefit_sets":{"changes":["change-0"]},"definitions":{"dread":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"save-when","part":"save-when"},{"key":"ends-1","part":"ends-1"}],"name":"Dread"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}},"ends-1":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"save-when":{"kind":"end_on_save","params":{"ability":"wis","dc":13,"ends_on":"failure","on":"turn_end"}}}}`, string(dread.Library))
}
