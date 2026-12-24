// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Use the current cast declaration as the giver's consumer. A linked
// spell's giving names its status by id and carries no opaque parameters or
// counterpart: who cast it and the casting's link are the courier's to fill,
// and a leftover source_id would ask the status for a hole it does not have.
// What the courier fills is all the status needs: it is given.
func (s *MaintenanceDeclarationsSuite) TestNamedCastDeliveryUsesCurrentOriginAndAddressBindings() {
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	for _, spell := range []spells.Spell{spells.Bless, spells.Bane} {
		s.Run(string(spell), func() {
			def := spells.CastDefinition(spells.CastDefinitionInput{Spell: spell, SpellSaveDC: 13})
			s.Require().NotNil(def)
			effect := def.Cast.Effects[0]
			s.Require().NotNil(effect.Status)
			s.Empty(effect.Parameters, "no opaque config rides with a status")
			s.Empty(effect.CounterpartKey, "the caster is the giver, filled by the courier")
			s.Empty(effect.Status.With)
			s.Equal(actions.CastRecipientTarget, effect.Recipient)

			out, err := game.Give(&status.GiveInput{ID: effect.Status.ID, With: map[string]any{status.GiverHole: "caster"}})
			s.Require().NoError(err)
			s.Equal(effect.Status.ID, out.Status.Name)
		})
	}
}
