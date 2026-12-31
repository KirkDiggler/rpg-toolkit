// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status that ends when its holder is given another, by name
// (rpg-project#1675). The author writes the id they would write in
// `status: <id>`.

const (
	// cursedDoc is Cursed: it keeps its holder from moving, and the only thing
	// that lifts it is being given Kathy's blessing.
	cursedDoc = `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"kathys-blessing"}],"again":"refused"}`
)

// It says itself, in the table's words and in the part's own.
func (s *statusSuite) TestEndsWhenGivenSaysItself() {
	out, err := s.say("cursed", cursedDoc)
	s.Require().NoError(err)
	s.Equal("Cursed: cannot move by its own will. It ends when its holder is given a status this names. A second giving is refused while it is held.", out.Sentence)
	s.Equal(status.SaidPart{Path: "maintenance[0]", Text: "ends when its holder is given a status this names"}, out.Parts[1])
}
