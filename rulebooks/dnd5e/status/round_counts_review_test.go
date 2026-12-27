// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func (s *statusSuite) TestRoundAfterGivenRefusesZeroAtTheRoundsKey() {
	doc := strings.Replace(drunkAfterRounds, `"rounds":4`, `"rounds":0`, 1)
	for _, allow := range []bool{false, true} {
		_, err := status.CompileStatus(&status.CompileInput{ID: "drunk", Status: json.RawMessage(doc), AllowUnreleased: allow})
		var refusal *status.Refusal
		s.Require().ErrorAs(err, &refusal)
		s.Equal("maintenance[1].ends_after_given.rounds", refusal.Path)
		s.EqualError(err, `status: not a status this engine can run: maintenance[1].ends_after_given.rounds: must be a whole number of one or more, at most 1000, such as 1 or 2`)
	}
}
