// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// What a status takes away beyond moving (rpg-project#1692): cannot: [act],
// [notice], [speak] and all four.

const (
	// sleeperDoc takes away all four things; it ends at a rest.
	sleeperDoc = `{"name":"Asleep","changes":[{"cannot":["move","act","notice","speak"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)

func (s *statusSuite) cannotDoc(what string) string {
	return `{"name":"Asleep","changes":[{"cannot":` + what + `}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
}

func (s *statusSuite) TestCannotIsRefusedByItsSentenceNowListingFourThings() {
	_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "asleep", Status: json.RawMessage(sleeperDoc)})
	s.Require().NoError(err, "the same word with the four things compiles")
	for name, tc := range map[string]struct{ what, says string }{
		"unknown": {`["fly"]`, `status: not a status this engine can run: changes[0].cannot[0]: "fly" is not one of: "move", "act", "react", "notice", "see", "speak"`},
		"twice":   {`["speak","speak"]`, `status: not a status this engine can run: changes[0].cannot[1]: "speak" is listed twice`},
	} {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "asleep", Status: json.RawMessage(s.cannotDoc(tc.what))})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

func (s *statusSuite) TestCannotAllFourSaysItself() {
	out, err := s.say("asleep", sleeperDoc)
	s.Require().NoError(err)
	s.Equal("Asleep: cannot move by its own will and cannot act and notices nothing and cannot speak. It ends at the next rest. A second giving is refused while it is held.", out.Sentence)
}
