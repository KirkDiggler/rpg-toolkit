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
			says: bad + `maintenance[0].ends_on: "hurt" is not one of: "run", "rest", "fight starts", "fight ends", "relocated", "next turn", "dropped to zero", "damaged", "doused"`},
	} {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "focus", Status: json.RawMessage(tc.ok)})
			s.Require().NoError(err, "the same word written right compiles with the flag unset")
			_, err = status.CompileStatus(&status.CompileInput{ID: "focus", Status: json.RawMessage(tc.bad)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}
