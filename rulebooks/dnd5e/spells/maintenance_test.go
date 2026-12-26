// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// assertMaintenance is a concentration spell held for rounds on its
// caster's clock: it gives concentrating, and spell_lasting with those
// rounds, nothing added for the casting turn.
func (s *CastContentSuite) assertMaintenance(p *actions.CastProfile, rounds int) {
	s.Require().NotNil(p.Concentrating)
	s.Equal(status.ConcentratingID, p.Concentrating.ID)
	s.Require().NotNil(p.Lasting)
	s.Equal(map[string]any{status.NumberRounds: rounds}, p.Lasting.With)
}
