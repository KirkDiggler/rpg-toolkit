// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status whose turns are halved when its holder is given another, by name
// (rpg-project#1686). The author writes turns_halve_when_given: <id> in
// maintenance; it is not an ending, and it halves only the giver's count.

const (
	// drunkHalvesDoc is Drunk: disadvantage on saving throws; it ends at a rest,
	// and its turns halve when its holder is given a status this names.
	drunkHalvesDoc = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"turns_halve_when_given":"coffee"}],"again":"refused"}`
)

func (s *statusSuite) TestTurnsHalveSaysItself() {
	out, err := s.say("drunk", drunkHalvesDoc)
	s.Require().NoError(err)
	s.Equal("Drunk: disadvantage on saving throws. It ends at the next rest. Each time its holder is given a status this names, the turns it has left are halved, an odd number rounding down, and with one left it ends. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[1]", Text: "each time its holder is given a status this names, the turns it has left are halved, an odd number rounding down, and with one left it ends"}, out.Parts[2])
}
