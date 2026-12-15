// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"encoding/json"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

const (
	// PoisonedName is the display name of the rulebook's Poisoned.
	PoisonedName = "Poisoned"
	// PoisonedCure is the name Poisoned waits for: it ends when its holder is
	// given a status or condition with this id. Poisoned reacts to the giving; the cure
	// does not have to name Poisoned.
	PoisonedCure = "antidote"
)

// poisonedParts is the rulebook's Poisoned written in code from the parts an
// author's status compiles to, as Blessed is: disadvantage on the attacks its
// holder makes, disadvantage on its holder's ability checks, and an ending
// when its holder is given the cure. It holds no length: how long it lasts is
// its giver's to say, in the giving's coordinator parts. It does not end at a
// rest by itself, and it puts nothing on saving throws.
func poisonedParts() []dndfx.PartDeclaration {
	return []dndfx.PartDeclaration{
		{Key: "attacks", Kind: dndfx.KindDisadvantage, Params: json.RawMessage(`{"on":"attack","side":"by_holder"}`), OnTerminal: generic.EndPart},
		{Key: "checks", Kind: dndfx.KindDisadvantage, Params: json.RawMessage(`{"on":"ability_check"}`), OnTerminal: generic.EndPart},
		{Key: "cure", Kind: dndfx.KindEndWhenGiven, Params: json.RawMessage(`{"given":"` + PoisonedCure + `"}`), OnTerminal: generic.EndAttachment},
	}
}

var poisonedDescriptor = namedLinkedDescriptor(refs.Conditions.Poisoned(),
	Display{Name: PoisonedName, Detail: "Disadvantage on attack rolls and ability checks."},
	poisonedParts())
