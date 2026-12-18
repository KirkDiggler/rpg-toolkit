// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"encoding/json"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

const (
	// DodgingName is the display name of the rulebook's Dodging.
	DodgingName = "Dodging"
	// DodgingAppliesBecause is the sentence an attacker is told for why
	// Dodging puts disadvantage on an attack against its holder.
	DodgingAppliesBecause = "The target is dodging"
)

// dodgingParts is the rulebook's Dodging written in code from the parts an
// author's status compiles to, as Poisoned is: disadvantage on attacks against
// its holder, advantage on its holder's Dexterity saving throws, and an ending
// at its holder's next turn start and at a rest, each with its reason word.
// The keys are those of testdata/wished/dodging.json, which a test holds equal.
func dodgingParts() []dndfx.PartDeclaration {
	dex := &machine.Guard{Fact: &machine.FactLeaf{Name: dndfx.FactAbility, Op: machine.OpEq, Value: machine.StringScalar(string(abilities.DEX))}}
	return []dndfx.PartDeclaration{
		{Key: "harder-to-hit", Kind: dndfx.KindDisadvantage, Params: json.RawMessage(`{"on":"attack","side":"against_holder"}`), OnTerminal: generic.EndPart},
		{Key: "dex-saves", Kind: dndfx.KindAdvantage, Params: json.RawMessage(`{"on":"saving_throw"}`), When: dex, OnTerminal: generic.EndPart},
		{Key: "next-turn", Kind: dndfx.KindEndOn, Params: json.RawMessage(`{"beat":"turn_start","reason":"turn_start"}`), OnTerminal: generic.EndAttachment},
		{Key: "rest", Kind: dndfx.KindEndOn, Params: json.RawMessage(`{"beat":"rest","reason":"rest"}`), OnTerminal: generic.EndAttachment},
	}
}

// dodgingDescriptor is the registry's Dodging: one record kept by itself
// ([LinkedSelfKept]) holding [dodgingParts]. It bears on no action of its
// holder's own and is told for an attack against its holder from its part
// against its holder, saying [DodgingAppliesBecause] when that part applies.
// The Dodge ability gives it through [CreateFromRef]. It reads no sight; the
// 5e text's "an attacker you can see" is flagged for a ruling, not built.
var dodgingDescriptor = toldAsDeclared(
	selfKeptNamedDescriptor(refs.Conditions.Dodging(),
		Display{Name: DodgingName, Detail: "Attack rolls against a dodging creature have disadvantage, and it has advantage on Dexterity saving throws."},
		dodgingParts()),
	namedBearings{ownAction: notBearing, againstHolder: answersNow, appliesBecause: DodgingAppliesBecause},
)
