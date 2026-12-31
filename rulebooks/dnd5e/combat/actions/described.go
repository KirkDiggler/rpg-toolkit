// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions

import "github.com/KirkDiggler/rpg-toolkit/core"

// Described is anything a character uses that can say what it does as an
// action description, compiled with its owner's numbers: a class feature
// (Second Wind, Rage) or a base combat action (Hide). Whoever holds one asks
// it here, whatever owns it, so a description is one question with one
// answer; the sheet's AbilityDefinition is that question. One that does not
// implement it carries no description yet, which is not a fault.
//
// Errors are the describer's own: an owner it cannot read its numbers from,
// or a description that does not validate.
type Described interface {
	Definition(owner core.Entity) (*Definition, error)
}
