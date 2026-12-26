// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const keptSiteStart = `{"name":"Kept blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"damaged"}`
const keptSiteDoc = keptSiteStart + `],"again":"refused"}`

func (s *statusSuite) TestReleasedKeptBySaysItselfWithTheFlagUnset() {
	doc := json.RawMessage(keptSiteDoc)
	below, err := status.Say(&status.SayInput{ID: "kept", Status: doc, AllowUnreleased: true})
	s.Require().NoError(err, "control: the same status reads back below the line")
	above, err := status.Say(&status.SayInput{ID: "kept", Status: doc})
	s.Require().NoError(err)
	s.Equal(below, above)
	s.Equal("Kept blessing: advantage on saving throws. It ends when its holder takes damage. It is kept up by the one who gave it: what ends it is its keeper's. A second giving is refused while it is held.", above.Sentence)
	s.Contains(above.Parts, status.SaidPart{Path: "kept_by", Text: "kept up by the one who gave it"})
	s.T().Log(above.Sentence)
}

func (s *statusSuite) TestReleasedKeptByStillRefusesInvalidStatusesAtItsPath() {
	const bad = `status: not a status this engine can run: `
	for _, tc := range []struct{ name, doc, says string }{
		{"no changes", `{"name":"Warm","kept_by":"giver","when_given":[{"heal":3}]}`,
			`kept_by: a status with no changes holds nothing, so there is nothing to keep up: remove kept_by`},
		{"not giver", `{"name":"B","kept_by":"owner","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
			`kept_by: "owner" is not one of: "giver"`},
	} {
		s.Run(tc.name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "kept", Status: json.RawMessage(tc.doc)})
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.ErrorIs(err, status.ErrBadStatus)
			s.Equal("kept_by", refusal.Path)
			s.Equal(bad+tc.says, err.Error())
		})
	}
}
