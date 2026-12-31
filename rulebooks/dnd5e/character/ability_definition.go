// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// AbilityDefinition compiles the description of an ability this character
// has, with the character's own numbers: a feature's, or a base combat
// action's that describes itself (the base Hide, rpg-project#2033). Both
// answer the one question, [actions.Described]. The features are asked
// first, then the combat abilities, and the first holder of the ref answers.
// A ref the character does not have, and an ability that carries no
// description yet, answer false and no error.
func (c *Character) AbilityDefinition(ref core.Ref) (*actions.Definition, bool, error) {
	for _, feature := range c.features {
		if held := feature.Ref(); held != nil && *held == ref {
			return describe(feature, c)
		}
	}
	for _, ability := range c.combatAbilities {
		if held := ability.Ref(); held != nil && *held == ref {
			return describe(ability, c)
		}
	}
	return nil, false, nil
}

// describe is held's description for owner, when held describes itself;
// false and no error when it carries none.
func describe(held any, owner core.Entity) (*actions.Definition, bool, error) {
	described, ok := held.(actions.Described)
	if !ok {
		return nil, false, nil
	}
	definition, err := described.Definition(owner)
	if err != nil {
		return nil, false, err
	}
	return definition, true, nil
}
