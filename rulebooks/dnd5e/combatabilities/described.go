// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combatabilities

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// A base combat action that describes itself ([actions.Described]) is used
// from its description: the sheet's AbilityDefinition answers for it, as it
// does for a described feature, and a runner resolves the description. Hide
// is the first (rpg-project#2033); each other base action joins by
// implementing Definition, and its old Activate stays until its own deletion.
var _ actions.Described = (*Hide)(nil)

// Definition is the base Hide's description: one action, giving
// [HideGiving], hidden on its user only through [HideCheck]. It is the same
// body as every Hide at another price (Cunning Action's, a bonus action).
// owner is not read: Hide's description carries no number of its owner's.
//
// Errors: none today; a description that does not validate is an error.
func (h *Hide) Definition(_ core.Entity) (*actions.Definition, error) {
	return describedAs(h, HideGiving())
}

// describedAs is a base action's description from the action itself: its
// ref, name and words, its action type as its whole price (one of that
// slot), and effect as its body. A base action whose description is a
// status on someone is this one call with its giving
// ([actions.GivesStatus.StatusGiven]).
//
// Errors: a description that does not validate.
func describedAs(ability CombatAbility, effect actions.EffectProfile) (*actions.Definition, error) {
	definition := &actions.Definition{
		Ref:         *ability.Ref(),
		Name:        ability.Name(),
		Description: ability.Description(),
		Cost: &dnd5eCombat.SpendProfile{
			Slots: map[coreCombat.ActionType]int{ability.ActionType(): 1},
		},
		Effect: &effect,
	}
	if err := definition.Validate(); err != nil {
		return nil, rpgerr.Wrapf(err, "%s description is invalid", ability.Name())
	}
	return definition, nil
}
