// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status its keeper keeps one of (rpg-project#1711): `one_at_a_time: <group>`
// in maintenance compiles to the part that claims the group, and is held back.

const (
	// songDoc is Kathy's song: advantage on saving throws, kept by its giver, one
	// at a time in the group song, ending at a rest.
	songDoc     = `{"name":"Kathy's song","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"ignored"}`
	songLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-song":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"group","part":"group"},{"key":"empty","part":"empty"}],"name":"Kathy's song"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"empty":{"kind":"until_empty"},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},"group":{"kind":"one_at_a_time","params":{"group":"song"}}}}`
	// plainSongDoc is the same without the word.
	plainSongDoc     = `{"name":"Kathy's song","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	plainSongLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kathys-song":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"empty","part":"empty"}],"name":"Kathy's song"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"empty":{"kind":"until_empty"},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

// 5. THE WORD COMPILES TO THE PART THAT CLAIMS THE GROUP; without it, today's output.
func (s *statusSuite) TestTheOneAtATimeWordCompilesToTheGroupPart() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-song", Status: json.RawMessage(songDoc)})
	s.Require().NoError(err)
	s.Equal(songLibrary, string(out.Library))

	plain, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-song", Status: json.RawMessage(plainSongDoc)})
	s.Require().NoError(err)
	s.Equal(plainSongLibrary, string(plain.Library))
}

// IT IS NOT AN ENDING: a status that writes only the word has none.
func (s *statusSuite) TestTheOneAtATimeWordIsNotAnEnding() {
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-song", Status: json.RawMessage(songDoc)})
	s.Require().NoError(err, "with an ending beside it, it compiles")

	_, err = status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "kathys-song",
		Status: json.RawMessage(`{"name":"Kathy's song","changes":[{"advantage":"saves"}],"maintenance":[{"one_at_a_time":"song"}],"again":"ignored"}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Equal(`status: not a status this engine can run: maintenance: needs at least one rule, or the status would never end`, err.Error())
}

// THE REFUSALS, each by its sentence.
func (s *statusSuite) TestTheOneAtATimeWordIsRefusedByItsSentences() {
	const bad = `status: not a status this engine can run: `
	write := func(rules string) string {
		return `{"name":"Focus","changes":[{"advantage":"saves"}],"maintenance":[` + rules + `],"again":"ignored"}`
	}
	cases := map[string]struct {
		doc, says  string
		unreleased bool
	}{
		"held back from a site": {write(`{"one_at_a_time":"song"},{"ends_on":"rest"}`), bad + `maintenance[0].one_at_a_time: "one_at_a_time" is built in the rules and not yet released to sites`, false},
		"a blank name":          {write(`{"one_at_a_time":""},{"ends_on":"rest"}`), bad + `maintenance[0].one_at_a_time: must be non-empty text`, true},
		"capitals":              {write(`{"one_at_a_time":"Song"},{"ends_on":"rest"}`), bad + `maintenance[0].one_at_a_time: a group is named by a short id of lowercase letters, digits and hyphens, not "Song"`, true},
		"not text":              {write(`{"one_at_a_time":3},{"ends_on":"rest"}`), bad + `maintenance[0].one_at_a_time: must be non-empty text`, true},
		"concentration":         {write(`{"one_at_a_time":"concentration"},{"ends_on":"rest"}`), bad + `maintenance[0].one_at_a_time: the group "concentration" is joined by the concentration word, not by naming it`, true},
		"written twice":         {write(`{"one_at_a_time":"song"},{"ends_on":"rest"},{"one_at_a_time":"dance"}`), bad + `maintenance[2].one_at_a_time: one_at_a_time is already written at maintenance[0]; a status is one of one group`, true},
		"with concentration":    {write(`{"concentration":"constitution"},{"one_at_a_time":"song"}`), bad + `maintenance[1].one_at_a_time: a status is one of one group, and concentration is written at maintenance[0]`, true},
		"concentration after":   {write(`{"one_at_a_time":"song"},{"concentration":"constitution"}`), bad + `maintenance[1].concentration: a status is one of one group, and one_at_a_time is written at maintenance[0]`, true},
	}
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "focus", Status: json.RawMessage(write(`{"one_at_a_time":"song"},{"ends_on":"rest"}`))})
	s.Require().NoError(err, "the word, written once with a short id, compiles")
	for name, tc := range cases {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: tc.unreleased, ID: "focus", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// IT SAYS ITSELF, apart from the endings.
func (s *statusSuite) TestASongSaysItsGroup() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "kathys-song", Status: json.RawMessage(songDoc)})
	s.Require().NoError(err)
	s.Equal("Kathy's song: advantage on saving throws. It ends at the next rest. A new giving of the group song by the same keeper replaces it. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is ignored.", said.Sentence)
}
