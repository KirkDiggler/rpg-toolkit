// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// assertMaintenance is a concentration spell held for turns of its caster's
// turn ends: it gives concentrating, and spell_lasting with those turn ends,
// plus the casting turn's own end where grace skipped it.
func (s *CastContentSuite) assertMaintenance(p *actions.CastProfile, turns int, grace bool) {
	s.Require().NotNil(p.Concentrating)
	s.Equal(status.ConcentratingID, p.Concentrating.ID)
	s.Require().NotNil(p.Lasting)
	want := turns
	if grace {
		want++
	}
	s.Equal(map[string]any{status.NumberTurnEnds: want}, p.Lasting.With)
}
