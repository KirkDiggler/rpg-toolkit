// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// body_does and drawn_on are released to sites (rpg-project#1720): written with
// the low-level flag UNSET, each compiles to exactly what it compiles to with it
// set, and Say says it.
func (s *statusSuite) TestBodyDoesAndDrawnOnAreReleasedToSites() {
	for name, tc := range map[string]struct{ id, doc, sentence string }{
		"body_does": {"tipsy", tipsyDoc, "Tipsy: disadvantage on saving throws; its body does drunken-sway. It ends at the next rest. A second giving is refused while it is held."},
		"drawn_on":  {"on-fire", onFireDoc, "On Fire: drawn on it: flames. It ends at the next rest. A second giving is refused while it is held."},
	} {
		s.Run(name, func() {
			below, err := status.Compile(&status.CompileInput{ID: tc.id, Status: json.RawMessage(tc.doc), AllowUnreleased: true})
			s.Require().NoError(err, "below the line it compiles")
			s.NotEmpty(below.Library)

			above, err := status.Compile(&status.CompileInput{ID: tc.id, Status: json.RawMessage(tc.doc)})
			s.Require().NoError(err, "above the line it compiles too")
			s.Equal(string(below.Library), string(above.Library))

			said, err := status.Say(&status.SayInput{ID: tc.id, Status: json.RawMessage(tc.doc)})
			s.Require().NoError(err)
			s.Equal(tc.sentence, said.Sentence)
		})
	}
}

// A refusal that lists the change words a site may write now names the two,
// above the line and below it alike.
func (s *statusSuite) TestARefusalListingChangeWordsNamesTheReleasedSeenWords() {
	const doc = `{"name":"Test","changes":[{"inspiration":"checks"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`
	for name, tc := range map[string]struct {
		unreleased bool
		says       string
	}{
		"above the line": {false, "status: not a status this engine can run: changes[0].inspiration: not a change; a change is one of: advantage, disadvantage, resistance, damage, max_hit_points, initiative, cannot, body_does, drawn_on"},
		"below the line": {true, "status: not a status this engine can run: changes[0].inspiration: not a change; a change is one of: advantage, disadvantage, resistance, damage, max_hit_points, initiative, cannot, body_does, drawn_on"},
	} {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{ID: "t", Status: json.RawMessage(doc), AllowUnreleased: tc.unreleased})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}
