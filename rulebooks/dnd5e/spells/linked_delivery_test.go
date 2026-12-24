// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells_test

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// The linked delivery a cast's condition took binds the current origin and
// address. No cast declares a condition since the flip; the legacy delivery
// (conditions.PrepareApplication) still compiles for resolution's old path,
// so its binding is held here on the spells' own condition refs, with no
// parameters, as the declarations last gave them.
func (s *MaintenanceDeclarationsSuite) TestNamedCastDeliveryUsesCurrentOriginAndAddressBindings() {
	for spell, ref := range map[spells.Spell]*core.Ref{spells.Bless: refs.Conditions.Blessed(), spells.Bane: refs.Conditions.Baned()} {
		s.Run(string(spell), func() {
			def := spells.CastDefinition(spells.CastDefinitionInput{Spell: spell, SpellSaveDC: 13})
			s.Require().NotNil(def)
			prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: "cast-1", CoordinatorID: "caster", Origin: dndevents.ConditionOrigin{Ref: def.Ref, EntityID: "caster"},
				Existing: []conditions.ParticipantConditions{{MemberID: "caster"}, {MemberID: "target"}}, Spec: conditions.ApplicationSpec{Name: def.Name, CoordinatorParts: def.Cast.Maintenance,
					Recipients: []conditions.RecipientSpec{{MemberID: "target", Ref: ref.String(), AddressSourceID: "caster", Lifetime: conditions.LifetimeShared}}}})
			s.Require().NoError(err)
			candidate, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
			s.Require().NoError(err)
			s.Equal("caster", candidate.Candidate.Address.SourceID)
			origin := candidate.Condition.(dndevents.ConditionOriginProvider).ConditionOrigin()
			s.Equal(def.Ref, origin.Ref)
			s.Equal("caster", origin.EntityID)
		})
	}
}
