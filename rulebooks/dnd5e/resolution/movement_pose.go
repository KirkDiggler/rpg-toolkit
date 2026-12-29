// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// frozenReaction is what a stored reactor answers on a resumed step.
type frozenReaction struct {
	Definition combatActions.Definition `json:"definition"`
	Answer     ReactionAnswer           `json:"answer"`
}

// storedReactionAttacks answers a resumed step from what was frozen: every
// reactor not stored answers [ReactionNone].
type storedReactionAttacks map[string]frozenReaction

// AttackFor implements [ReactionAttacks] over the frozen answers.
func (a storedReactionAttacks) AttackFor(id string) (combatActions.Definition, ReactionAnswer) {
	r, ok := a[id]
	if !ok {
		return combatActions.Definition{}, ReactionNone
	}
	return r.Definition, r.Answer
}
