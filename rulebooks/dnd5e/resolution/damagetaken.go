// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// FollowUpOutcome is one save a held status asked for on damage or at turn end.
//
// It rides the outcome that ran the save, such as [StrikeOutcome], [CastOutcome]
// or [BoundaryOutcome], because the save happened inside that interaction.
//
// # It records the ROLL and not what the roll ended
//
// Endings are reported separately, including concentration breaks on
// [Output.ConcentrationBreaks]: a save can leave the status held, and a status
// can end without a save.
type FollowUpOutcome struct {
	// SaverID and Ability are who rolled and what they rolled, carried here
	// because [SaveOutcome] holds the roll and not the question. A saved beat
	// names both, and neither can be recovered from the result.
	SaverID string
	Ability abilities.Ability

	// Source is what asked for the save: its own name and, when known, its ref.
	Source encounter.SpellIdentity

	// Save is the check, whole — roll, total, DC and success.
	Save SaveOutcome

	// Cause is what provoked the check, as the follow-up that asked it said.
	// Its Trigger is what says whether the roll is a concentration check
	// ([dnd5eEvents.SaveTriggerConcentration]) or any other question a held
	// status asked: only the first is told as concentration.
	Cause dnd5eEvents.SaveCause
}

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
