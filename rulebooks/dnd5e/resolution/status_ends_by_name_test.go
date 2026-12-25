// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// What a status that ends is told as (rpg-project#1448, slice "a status ends by
// its own name"): the name its holder knows it by, once per holder.

// A condition of the rules is told exactly as before: Rage by its catalogue
// name, once.
func (s *GiveStatusTestSuite) TestRageEndingAtARestIsToldAsItWas() {
	fixtures := s.fixtures()
	saver := fixtures.saver(14)
	saver.Statuses = []status.Data{raging("rage-1")}

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: saver})
	s.Require().NoError(err)

	s.Require().Len(out.Ended, 1)
	s.Equal("Raging", out.Ended[0].Name)
	s.Equal(status.RefOf("raging").String(), out.Ended[0].Address.ConditionRef)
}
