// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A refusal that lists the change words a site may write now names the two,
// above the line and below it alike.
func (s *statusSuite) TestARefusalListingChangeWordsNamesTheReleasedSeenWords() {
	const doc = `{"name":"Test","changes":[{"inspiration":"checks"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`
	for name, tc := range map[string]struct {
		unreleased bool
		says       string
	}{
		"above the line": {false, "status: not a status this engine can run: changes[0].inspiration: not a change; a change is one of: advantage, disadvantage, resistance, damage, max_hit_points, initiative, cannot, body_does, drawn_on"},
		"below the line": {true, "status: not a status this engine can run: changes[0].inspiration: not a change; a change is one of: advantage, disadvantage, resistance, damage, max_hit_points, initiative, cannot, body_does, drawn_on, compelled"},
	} {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "t", Status: json.RawMessage(doc), AllowUnreleased: tc.unreleased})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}
