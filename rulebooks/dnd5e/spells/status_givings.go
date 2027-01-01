// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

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

// lasting is a maintained spell's giving of the rulebook's spell_lasting
// ([status.SpellLastingID]) to its caster, under the casting's link, with
// the spell's time in rounds as [status.NumberRounds] (one minute is ten
// rounds): a count on the caster's clock, a fight's rounds in a fight and
// the world's in free roam.
func lasting(rounds int) *actions.StatusGiving {
	return rulebookStatus(status.SpellLastingID, map[string]any{status.NumberRounds: rounds})
}

// commandWords is what each of Command's options writes into the commanded
// status: its word.
func commandWords() map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, word := range []string{CommandWordApproach, CommandWordFlee, CommandWordGrovel} {
		with := map[string]any{CommandWordParameter: word}
		for hole, v := range commandCompulsions[word] {
			with[hole] = string(v)
		}
		out[word] = with
	}
	return out
}

// commandCompulsions is each of Command's words as the data of its
// compulsion ([status.Compelled], rpg-project#1949 call 21b), written into
// the commanded status's holes by the option chosen:
//
//   - approach: toward the caster, walking, standing when it can get no
//     nearer ("moves toward you by the shortest and most direct route,
//     ending its turn if it moves within 5 feet of you").
//   - flee: away from the caster, DASHING, standing when it can get no
//     farther. 2014 says "moves away from you by the fastest available
//     means": on its own turn with its action free, that is a Dash, the
//     same reading turned's data takes, and 2014 is the primary reading.
//     Nothing reads Pace yet, so nothing fires differently today; once the
//     driver reads the data, a fled creature Dashes. It is an open item
//     (rpg-project ideas/when-things-fire/design.md, under Open: "Command
//     flee and Dash"); if Kirk rules a walk, it is one word of data here.
//   - grovel: no way at all: it is an act (it falls prone and ends its
//     turn), which resolution carries out by its word. The data cannot say
//     it, because falling prone is no walk: its holes are empty.
var commandCompulsions = map[string]map[string]effects.Value{
	CommandWordApproach: {CommandDirectionParameter: status.CompelToward, CommandPaceParameter: status.PaceWalk, CommandCorneredParameter: status.CorneredStand},
	CommandWordFlee:     {CommandDirectionParameter: status.CompelAway, CommandPaceParameter: status.PaceDash, CommandCorneredParameter: status.CorneredStand},
	CommandWordGrovel:   {CommandDirectionParameter: "", CommandPaceParameter: "", CommandCorneredParameter: ""},
}
