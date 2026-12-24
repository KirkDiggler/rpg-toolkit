// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The damage and save words are released to sites (rpg-project#1739): the
// ends_on value damaged and the words save_when, concentration and
// one_at_a_time compile and say themselves with the flag unset, exactly as they
// do with it set, and the rules each word carries still refuse by their
// sentences.

const (
	wailDoc = `{"name":"Wail","changes":[{"advantage":"saves"}],"maintenance":[{"save_when":{"on":"damaged","ability":"charisma","dc":"half the damage","ends_on":"failure"}},{"ends_on":"rest"}],"again":"refused"}`
	humDoc  = `{"name":"Hum","changes":[{"advantage":"saves"}],"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"refused"}`
)

// 1. EACH RELEASED WORD, WITH THE FLAG UNSET, COMPILES TO EXACTLY WHAT IT DOES
// WITH THE FLAG SET, AND SAYS ITSELF.
func (s *statusSuite) TestEachReleasedDamageAndSaveWordCompilesAndSaysTheSameWithTheFlagUnset() {
	for _, tc := range []struct {
		name, id, doc, sentence string
	}{
		{"ends_on damaged", "dazed", dazedDoc, "Dazed: disadvantage on attacks. It ends at the next rest, or ends when its holder takes damage. A second giving is refused while it is held."},
		{"save_when on damaged, half the damage", "wail", wailDoc, "Wail: advantage on saving throws. It ends at the next rest. When its holder takes damage, it asks its holder for a charisma saving throw against 10 or half the damage, the higher, and a failure ends it. A second giving is refused while it is held."},
		{"save_when on damaged, a number", "fear", fearDoc, "Fear: disadvantage on attacks. When its holder takes damage, it asks its holder for a wisdom saving throw against 12, and a success ends it. A second giving is refused while it is held."},
		{"save_when on turn ends, a number", "dread", dreadDoc, "Dread: disadvantage on saving throws. It ends at the next rest. When its holder's turn ends, it asks its holder for a wisdom saving throw against 13, and a failure ends it. A second giving is refused while it is held."},
		{"concentration", "focus", focusDoc, "Focus: advantage on saving throws. It ends when the one keeping it up takes damage and then fails a Constitution saving throw (10 or half the damage, the higher), or drops to zero hit points. A second giving is refused while it is held."},
		{"one_at_a_time", "hum", humDoc, "Hum: advantage on saving throws. It ends at the next rest. A new giving of the group song by the same keeper replaces it. A second giving is refused while it is held."},
	} {
		s.Run(tc.name, func() {
			below, err := status.Compile(&status.CompileInput{ID: tc.id, Status: json.RawMessage(tc.doc), AllowUnreleased: true})
			s.Require().NoError(err, "with the flag set it compiles")
			s.Require().NotEmpty(below.Library)
			above, err := status.Compile(&status.CompileInput{ID: tc.id, Status: json.RawMessage(tc.doc)})
			s.Require().NoError(err, "with the flag unset it compiles")
			s.Equal(string(below.Library), string(above.Library))

			said, err := status.Say(&status.SayInput{ID: tc.id, Status: json.RawMessage(tc.doc)})
			s.Require().NoError(err)
			s.Equal(tc.sentence, said.Sentence)
		})
	}
}

// 2. THE RULES EACH WORD ALREADY CARRIES HOLD WITH THE FLAG UNSET, EACH BY ITS
// SENTENCE.
func (s *statusSuite) TestTheRulesOfTheReleasedWordsHoldWithTheFlagUnset() {
	const bad = `status: not a status this engine can run: `
	doc := func(rules string) string {
		return `{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[` + rules + `],"again":"refused"}`
	}
	for name, tc := range map[string]struct{ ok, bad, says string }{
		"half the damage at a turn's end": {
			ok:   doc(`{"save_when":{"on":"damaged","ability":"wisdom","dc":"half the damage","ends_on":"failure"}}`),
			bad:  doc(`{"save_when":{"on":"turn ends","ability":"wisdom","dc":"half the damage","ends_on":"failure"}}`),
			says: bad + `maintenance[0].save_when.dc: half the damage is asked for only when on is damaged`},
		"a second concentration": {
			ok:   doc(`{"concentration":"constitution"}`),
			bad:  doc(`{"concentration":"constitution"},{"ends_on":"rest"},{"concentration":"constitution"}`),
			says: bad + `maintenance[2].concentration: concentration is already written at maintenance[0]; a status is kept up by concentration once`},
		"concentration with one_at_a_time": {
			ok:   doc(`{"one_at_a_time":"song"},{"ends_on":"rest"}`),
			bad:  doc(`{"concentration":"constitution"},{"one_at_a_time":"song"},{"ends_on":"rest"}`),
			says: bad + `maintenance[1].one_at_a_time: a status is one of one group, and concentration is written at maintenance[0]`},
		"save_when with a word missing": {
			ok:   doc(`{"save_when":{"on":"damaged","ability":"wisdom","dc":12,"ends_on":"success"}}`),
			bad:  doc(`{"save_when":{"on":"damaged","ability":"wisdom","dc":12}}`),
			says: bad + `maintenance[0].save_when.ends_on: is missing; write ends_on: <success or failure>`},
		"the old word hurt": {
			ok:   doc(`{"ends_on":"damaged"}`),
			bad:  doc(`{"ends_on":"hurt"}`),
			says: bad + `maintenance[0].ends_on: "hurt" is not one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged"`},
	} {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{ID: "focus", Status: json.RawMessage(tc.ok)})
			s.Require().NoError(err, "the same word written right compiles with the flag unset")
			_, err = status.Compile(&status.CompileInput{ID: "focus", Status: json.RawMessage(tc.bad)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}
