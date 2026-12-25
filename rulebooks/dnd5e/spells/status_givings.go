// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The ids of the rulebook statuses (status.Rulebook) the casts in this
// catalogue give, each beside the condition it replaces until the root
// module stops giving conditions. A cast gives them by id; the rulebook
// holds what each does.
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

// The shillelagh status's holes: the hand ("slot") and the item in it
// ("item") the enchantment is on, and the caster's spellcasting ability.
const (
	shillelaghSlot    = "slot"
	shillelaghItem    = "item"
	shillelaghAbility = "ability"
)

// concentrationAbility is the ability a caster saves with to keep
// concentrating: Constitution, as 5e has it for every spell.
const concentrationAbility = abilities.CON

// rulebookStatus is the giving of the rulebook status id, with the numbers
// the description knows. Who gave it and the casting's link are filled by
// whoever gives it.
func rulebookStatus(id string, with map[string]any) *actions.StatusGiving {
	return &actions.StatusGiving{ID: id, With: with}
}

// concentrating is a concentration spell's last giving: the rulebook's
// concentrating ([status.ConcentratingID]) on its caster, saved with
// [concentrationAbility], under the casting's link, which the courier fills
// with the link the spell's own statuses are given under. [CastDefinition]
// adds the spell's ref and name ([status.ConcentratingSpellRef],
// [status.ConcentratingSpellName]).
func concentrating() *actions.StatusGiving {
	return rulebookStatus(status.ConcentratingID, map[string]any{status.AbilityHole: string(concentrationAbility)})
}

// lastingInput is a maintained spell's duration: its count of the caster's
// turn ends, and whether the casting turn's own end is skipped.
type lastingInput struct {
	turnEnds  int
	skipFirst bool
}

// lasting is a maintained spell's giving of the rulebook's spell_lasting
// ([status.SpellLastingID]) to its caster, under the casting's link, with
// the spell's duration as [status.NumberTurnEnds]: its count of the
// caster's turn ends, plus the casting turn's end when the count skipped it, since spell_lasting counts it as blade ward does
// (bless's ten become 11; true strike's two stay two).
func lasting(in lastingInput) *actions.StatusGiving {
	turnEnds := in.turnEnds
	if in.skipFirst {
		turnEnds++
	}
	return rulebookStatus(status.SpellLastingID, map[string]any{status.NumberTurnEnds: turnEnds})
}

// commandWords is what each of Command's options writes into the commanded
// status: its word.
func commandWords() map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, word := range []string{CommandWordApproach, CommandWordFlee, CommandWordGrovel} {
		out[word] = map[string]any{CommandWordParameter: word}
	}
	return out
}
