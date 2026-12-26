// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const heldStatus = `{"name":"Held",
 "changes":[{"cannot":["move"]}],
 "maintenance":[{"ends_on":"run"}],
 "again":"refused"}`

func (s *statusSuite) TestCompileRefusesUntilOutsideItsBounds() {
	for _, rounds := range []int{0, -1, 1001} {
		out, err := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{Rounds: rounds}})
		s.Nil(out)
		s.Require().Error(err)
		s.True(errors.Is(err, status.ErrBadStatus))
		s.Contains(err.Error(), "until.rounds must be a whole number of one or more, at most 1000")
	}
	for _, rounds := range []int{1, 1000} {
		_, err := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(heldStatus), Until: &status.Until{Rounds: rounds}})
		s.NoError(err)
	}
}

func (s *statusSuite) TestAStatusWithOnlyALapseStillNeedsItsOwnMaintenance() {
	bare := `{"name":"Held","changes":[{"cannot":["move"]}],"again":"refused"}`
	_, today := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(bare)})
	s.Require().Error(today)
	_, err := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(bare), Until: &status.Until{Rounds: 3}})
	s.Require().Error(err)
	s.Equal(today.Error(), err.Error())
	s.Contains(err.Error(), "the status has no maintenance")
}
