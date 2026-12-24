// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The ids of the rulebook statuses (status.Rulebook) the casts in this
// catalogue give. A cast gives them by id; the rulebook holds what each does.
const (
	statusBlessed         = "blessed"
	statusBaned           = "baned"
	statusShieldOfFaith   = "shield_of_faith"
	statusFaerieFire      = "faerie_fire"
	statusDivineFavor     = "divine_favor"
	statusGuided          = "guided"
	statusResistance      = "resistance"
	statusBladeWard       = "blade_ward"
	statusTrueStrike      = "true_strike"
	statusViciousMockery  = "vicious_mockery"
	statusGuidingBolt     = "guiding_bolt"
	statusShillelagh      = "shillelagh"
	statusSanctuary       = "sanctuary"
	statusSanctuaryImmune = "sanctuary_immune"
	statusCommanded       = "commanded"
)

// concentrationAbility is the ability a caster saves with to keep
// concentrating: Constitution, as 5e has it for every spell.
const concentrationAbility = abilities.CON

// give is one cast effect that gives the rulebook status id to recipient,
// with the numbers the description knows. Who gave it and the casting's link
// are filled by whoever gives it.
func give(recipient actions.CastRecipient, id string, with map[string]any) actions.CastEffect {
	return actions.CastEffect{Recipient: recipient, Status: &actions.StatusGiving{ID: id, With: with}}
}

// concentrate is a concentration spell's givings: its own, in order, then
// concentrating on its caster, saved with [concentrationAbility]. Each is
// given under the casting's link, so concentrating, as it ends, ends every
// one of them (status.ConcentratingID); an IndependentDuration giving keeps
// its own count and is given under no link.
func concentrate(effects ...actions.CastEffect) []actions.CastEffect {
	return append(effects, give(actions.CastRecipientCaster, status.ConcentratingID,
		map[string]any{status.AbilityHole: string(concentrationAbility)}))
}
