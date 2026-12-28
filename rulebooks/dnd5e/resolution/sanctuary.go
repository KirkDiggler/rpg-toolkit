// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// WardOutcome records one Sanctuary ward that stopped a single-target attack
// or harmful spell cold, before any roll against the target: the attacker's
// own failed Wisdom save against the warding caster's spell save DC. See
// docs/ideas/cleric/plan.md's Sanctuary section for the full design — in
// particular why this lives in resolution rather than as a subscription on
// [conditions.SanctuaryCondition] itself.
type WardOutcome struct {
	// SourceID is the caster whose Sanctuary blocked this attempt.
	SourceID string

	// Ability is the ability the attacker's failed save was made with —
	// always Wisdom for Sanctuary today, but carried explicitly rather than
	// left for a caller to hardcode, the same reason every other saving
	// throw in this package names its own ability instead of leaving it
	// implicit.
	Ability abilities.Ability

	// Save is the attacker's failed saving throw, for the story.
	Save *saves.SavingThrowResult
}
