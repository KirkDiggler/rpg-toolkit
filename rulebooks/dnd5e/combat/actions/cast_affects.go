// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions

import (
	"fmt"
	"slices"
	"strings"
)

// Sense is a way a recipient perceives the caster, named in
// [CastAffects.PerceivesCaster].
type Sense string

const (
	// SenseSight is seeing the caster: the encounter's live visibility,
	// which resolution already reads (its LiveWorld SeesWithin).
	SenseSight Sense = "sight"
	// SenseHearing is hearing the caster: whether a voice spoken at the
	// caster's cell reaches the recipient, by the encounter's sounds
	// (passive Perception against the voice's DC and the regions between).
	// The encounter computes it for a spoken line; resolution has no read
	// of it yet (rpg-project#1949 names the capability that will carry it).
	SenseHearing Sense = "hearing"
)

// senses are the Senses a cast may name.
var senses = []Sense{SenseSight, SenseHearing}

// CastAffects narrows whom a cast lands on among its recipients, the ones
// its caller names or its area catches: a recipient it does not affect is
// unaffected by all of it, as a creature out of its reach is. Nil on a
// profile affects every recipient.
//
// Both parts are requirements a resolver reads at the moment the cast
// lands; neither is a fact the caller supplies. Their users:
//
//   - CreatureTypes: the cleric's Turn Undead (undead), and the paladin's
//     Turn the Unholy (fiends and undead), its second user. A type is the
//     creature's own (monster.CreatureType), the word its sheet carries.
//   - PerceivesCaster: Turn Undead's "each undead that can see or hear
//     you", and Vicious Mockery's "if the target can hear you", its second
//     user. Any one sense listed is enough.
//
// A cast that heals also names the types it has no effect on
// (HealingExcludes), which is the other direction of CreatureTypes.
type CastAffects struct {
	// CreatureTypes is the creature types the cast affects, each the word
	// a sheet carries ("undead"). Empty affects every type.
	CreatureTypes []string `json:"creature_types,omitempty"`
	// PerceivesCaster is the senses by which a recipient must perceive
	// the caster to be affected, any one enough. Empty asks none.
	PerceivesCaster []Sense `json:"perceives_caster,omitempty"`
}

// Validate reports whether a narrows anything a resolver can read: at
// least one part; each type a lower-case word with no spaces, named once;
// each sense one of [SenseSight] and [SenseHearing], named once.
func (a CastAffects) Validate() error {
	if len(a.CreatureTypes) == 0 && len(a.PerceivesCaster) == 0 {
		return fmt.Errorf("cast affects names no creature type and no sense: leave it out to affect every recipient")
	}
	for i, kind := range a.CreatureTypes {
		if kind == "" || kind != strings.ToLower(kind) || strings.ContainsAny(kind, " \t") {
			return fmt.Errorf("cast affects creature type %q must be a lower-case word such as \"undead\"", kind)
		}
		if slices.Contains(a.CreatureTypes[:i], kind) {
			return fmt.Errorf("cast affects names creature type %q twice", kind)
		}
	}
	for i, sense := range a.PerceivesCaster {
		if !slices.Contains(senses, sense) {
			return fmt.Errorf("cast affects sense %q is not one of %q and %q", sense, SenseSight, SenseHearing)
		}
		if slices.Contains(a.PerceivesCaster[:i], sense) {
			return fmt.Errorf("cast affects names sense %q twice", sense)
		}
	}
	return nil
}

// Clone returns a copy whose lists are not a's.
func (a CastAffects) Clone() CastAffects {
	a.CreatureTypes = slices.Clone(a.CreatureTypes)
	a.PerceivesCaster = slices.Clone(a.PerceivesCaster)
	return a
}
