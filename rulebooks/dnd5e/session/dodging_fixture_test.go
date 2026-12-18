// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// newDodging is Dodging for member, made through the rules' door for a ref
// with the identity the Dodge ability gives it: a character's Dodge ability
// id is "<member>-dodge". It panics, as a fixture, if the rules refuse it.
func newDodging(member string) dnd5eEvents.ConditionBehavior {
	made, err := conditions.CreateFromRef(combatabilities.DodgingIdentity(member, member+"-dodge"))
	if err != nil {
		panic(err)
	}
	return made.Condition
}
