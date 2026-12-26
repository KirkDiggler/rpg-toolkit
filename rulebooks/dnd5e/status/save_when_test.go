// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// An author's status can ask its keeper for a saving throw when something
// happens (rpg-project#1712): `save_when: { on, ability, dc, ends_on }` in
// maintenance, every field written, released to sites.

const (
	// bardsSongDoc is Kathy's song: kept by its giver, one at a time in the group
	// song, a Charisma saving throw of 10 or half the damage when it takes damage, a failure
	// ends it, and it ends when dropped to zero.
	bardsSongDoc = `{"name":"Kathy's song","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"one_at_a_time":"song"},{"save_when":{"on":"damaged","ability":"charisma","dc":"half the damage","ends_on":"failure"}},{"ends_on":"dropped to zero"}],"again":"refused"}`
	// fearDoc ends on a success when its holder takes damage (a Wisdom save of 12).
	fearDoc = `{"name":"Fear","changes":[{"disadvantage":"attacks"}],"maintenance":[{"save_when":{"on":"damaged","ability":"wisdom","dc":12,"ends_on":"success"}}],"again":"refused"}`
)

// THE REFUSALS, each by its sentence.
func (s *statusSuite) TestTheSaveWhenWordIsRefusedByItsSentences() {
	const bad = `status: not a status this engine can run: `
	write := func(rules string) string {
		return `{"name":"Fear","changes":[{"disadvantage":"attacks"}],"maintenance":[` + rules + `],"again":"refused"}`
	}
	_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "fear", Status: json.RawMessage(fearDoc)})
	s.Require().NoError(err, "the word with every field compiles")
	cases := map[string]struct {
		doc, says  string
		unreleased bool
	}{
		"no moment":     {write(`{"save_when":{"ability":"wisdom","dc":12,"ends_on":"success"}}`), bad + `maintenance[0].save_when.on: is missing; write on: <turn ends or damaged>`, true},
		"no ability":    {write(`{"save_when":{"on":"damaged","dc":12,"ends_on":"success"}}`), bad + `maintenance[0].save_when.ability: is missing; write ability: <an ability>`, true},
		"no difficulty": {write(`{"save_when":{"on":"damaged","ability":"wisdom","ends_on":"success"}}`), bad + `maintenance[0].save_when.dc: is missing; write dc: <a number from 1 to 30, or half the damage>`, true},
		"no answer":     {write(`{"save_when":{"on":"damaged","ability":"wisdom","dc":12}}`), bad + `maintenance[0].save_when.ends_on: is missing; write ends_on: <success or failure>`, true},
		"half the damage at a turn's end": {write(`{"save_when":{"on":"turn ends","ability":"wisdom","dc":"half the damage","ends_on":"failure"}}`),
			bad + `maintenance[0].save_when.dc: half the damage is asked for only when on is damaged`, true},
		"a difficulty too high": {write(`{"save_when":{"on":"damaged","ability":"wisdom","dc":31,"ends_on":"success"}}`),
			bad + `maintenance[0].save_when.dc: must be a whole number from 1 to 30, or half the damage`, true},
		"an unknown moment": {write(`{"save_when":{"on":"sometimes","ability":"wisdom","dc":12,"ends_on":"success"}}`),
			bad + `maintenance[0].save_when.on: "sometimes" is not one of: "turn ends", "damaged"`, true},
		"written twice": {write(`{"save_when":{"on":"damaged","ability":"wisdom","dc":12,"ends_on":"success"}},{"save_when":{"on":"turn ends","ability":"wisdom","dc":12,"ends_on":"success"}}`),
			bad + `maintenance[1].save_when: save_when is already written at maintenance[0]; a status writes it once`, true},
	}
	for name, tc := range cases {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: tc.unreleased, ID: "fear", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// IT SAYS ITSELF, apart from the endings.
func (s *statusSuite) TestASaveWhenStatusSaysItself() {
	song, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "kathys-song", Status: json.RawMessage(bardsSongDoc)})
	s.Require().NoError(err)
	s.Equal("Kathy's song: advantage on saving throws. It ends when the holder drops to zero hit points. A new giving of the group song by the same keeper replaces it. When its holder takes damage, it asks its holder for a charisma saving throw against 10 or half the damage, the higher, and a failure ends it. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is refused while it is held.", song.Sentence)

	fear, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "fear", Status: json.RawMessage(fearDoc)})
	s.Require().NoError(err)
	s.Equal("Fear: disadvantage on attacks. When its holder takes damage, it asks its holder for a wisdom saving throw against 12, and a success ends it. A second giving is refused while it is held.", fear.Sentence)
}
