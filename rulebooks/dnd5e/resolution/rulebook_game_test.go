// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

// rulebookGame is the rulebook's own game ([status.RulebookGame]), the one
// a test hands a call that needs no statuses of its own: every call is
// given a game, and a catalog giving names this one.
func rulebookGame() *status.Game { return status.RulebookGame() }

// heldBaneConcentration is a caster keeping Bane up as the statuses path
// saves it: concentrating under the casting's link, given what the
// rulebook requires of it.
func heldBaneConcentration() []status.Data {
	return []status.Data{{ID: status.ConcentratingID, Link: "bane-1", With: map[string]any{
		"link": "bane-1", "ability": "con",
		status.ConcentratingSpellRef: "dnd5e:spells:bane", status.ConcentratingSpellName: "Bane",
	}}}
}

// banedBy is the rulebook's baned as a holder keeps it from caster's Bane:
// under the cast's link, with the caster as its giver.
func banedBy(caster string) status.Data {
	return status.Data{ID: "baned", Link: caster + ":bane", With: map[string]any{status.GiverHole: caster}}
}
