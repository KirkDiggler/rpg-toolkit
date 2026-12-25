// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status kept up by its giver (rpg-project#1696): `kept_by: giver` puts the
// giving's own record, with every ending the author wrote, on the one who gave
// it; the receiver holds only what it changes.

const (
	// keptBlessingDoc is Kathy's blessing: advantage on saving throws, kept up
	// by its giver; it ends at a rest, when it takes damage, or when dropped to zero.
	keptBlessingDoc = `{"name":"Kathy's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_on":"dropped to zero"}],"again":"refused"}`
)

func (s *statusSuite) TestKeptByIsRefusedByItsSentence() {
	_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "kathys-blessing", Status: json.RawMessage(keptBlessingDoc)})
	s.Require().NoError(err, "the same status with the word compiles")
	const bad = `status: not a status this engine can run: `
	for name, tc := range map[string]struct{ doc, says string }{
		"another value": {`{"name":"B","kept_by":"owner","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
			bad + `kept_by: "owner" is not one of: "giver"`},
		"a status that holds nothing": {`{"name":"Warm","kept_by":"giver","when_given":[{"heal":3}]}`,
			bad + `kept_by: a status with no changes holds nothing, so there is nothing to keep up: remove kept_by`},
	} {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "b", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

func (s *statusSuite) TestKeptByGiverSaysItself() {
	out, err := s.say("kathys-blessing", keptBlessingDoc)
	s.Require().NoError(err)
	s.Equal("Kathy's blessing: advantage on saving throws. It ends at the next rest, or ends when its holder takes damage, or ends when the holder drops to zero hit points. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "kept_by", Text: "kept up by the one who gave it"}, out.Parts[4])
}
