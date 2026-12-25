// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// SaveToTell is one rolled non-concentration follow-up in encounter's record
// shape, independent of whether the roll ended anything.
type SaveToTell struct {
	// Source names what asked the question.
	Source encounter.SpellIdentity
	// Save is the roll and its verdict.
	Save encounter.CastSave
	// Gates says the save decided whether the act after it happened: it
	// was asked before that act, where its result could stop it
	// (Sanctuary's ward, asked of an attacker before the swing or of a
	// caster before the spell reaches its target). A teller puts a gating
	// save before the act it gated, not after it. It is false for a save
	// that followed its act (a save against what a hit or a spell gave).
	Gates bool
}

// ConditionRemoval is a contest's THIRD consequence: the hold that ends when
// the save fails.
//
// # It names the OWNER and nothing else
//
// The children are the owner's to strip. A concentrating condition receiving a
// removal addressed to itself takes its own children off, with the reason that
// arrived, and publishes ONE ended fact naming every address that came off. So
// a delivery that published the children too would strip them before the owner
// received the removal, and the fact would come out naming none of them — the record
// would say a spell ended and took nothing with it.
//
// One publisher per fact, and the owner is the publisher of its own strip.
type ConditionRemoval struct {
	// Owner is the condition that asked for the check and ends with a failure.
	Owner dnd5eEvents.ConditionAddress

	// Reason is why, carried onto the removal fact and through it onto
	// everything the owner strips.
	Reason string
}
