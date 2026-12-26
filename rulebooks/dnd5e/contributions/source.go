// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package contributions

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Source identifies a rule-owned fact. Ref names canonical content when present;
// SourceID optionally names its contributing entity. Label describes a narrower
// role within a calculation, not a second identity or an executable predicate.
// This is the common identity behind both unresolved values and resolved traces.
//
// Origin is, for a fact a held status contributes, what that status's giving
// recorded it came from ([status.OriginOf]: a spell, feature or class ref, a
// prop, a member, a table or a place); the zero Origin when none was recorded
// or the fact is not a status's. Ref still names the status itself: Origin is
// a second fact beside it, never a replacement for it, and nothing maps one to
// the other. Its one tag leaves it out of the encoded form when it is zero, so
// a source with none recorded encodes byte for byte as it did before Origin.
type Source struct {
	Ref      *core.Ref
	Name     string
	Label    string
	SourceID string
	Origin   status.Origin `json:",omitzero"`
}

// CloneSource detaches reference storage while preserving all absence/provenance.
func CloneSource(source Source) Source {
	if source.Ref != nil {
		ref := *source.Ref
		source.Ref = &ref
	}
	return source
}

// DiceContribution is an unresolved homogeneous dice modification. Dice is
// unsigned notation; Subtract preserves the operator without rolling or negating
// that notation. SourceID names the contributing entity, not the recipient.
type DiceContribution struct {
	Source   Source
	Dice     string
	Subtract bool
}

// RollKind names the existing narrow roll-contribution consumer, not a cast DC
// or a prediction of the damage an attack will ultimately inflict.
type RollKind string

const (
	// RollKindAttack identifies an attack roll.
	RollKindAttack RollKind = "attack"
	// RollKindSavingThrow identifies a saving throw.
	RollKindSavingThrow RollKind = "saving_throw"
)
