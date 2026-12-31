// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// Described is a feature that can say what it does as an action description,
// compiled with its owner's numbers: [actions.Described], the one question a
// base combat action answers too. A feature without it carries no
// description yet, which is not a fault.
type Described interface {
	actions.Described
}

// DescribesOptions is a feature that can say what it does as several
// options, each its own action description compiled with its owner's numbers:
// Step of the Wind's Disengage. The sheet lists a row per option under the
// one feature ref and compiles the option a caller names. A feature is
// described one way: it implements Described or DescribesOptions, never both.
type DescribesOptions interface {
	Options(owner core.Entity) ([]Option, error)
}

// Option is one of a feature's options.
type Option struct {
	// Key names the option among its feature's: lower case and stable, an id
	// a caller selects by, never prose. "disengage".
	Key string
	// Name is what a player reads on the option's row: "Step of the Wind:
	// Disengage". The definition carries the same name.
	Name string
	// Definition is the option's price and effect, under the feature's ref.
	Definition *actions.Definition
}

// ErrUsedFromItsDescription is what a feature that carries a description
// answers when asked to activate itself: it is used from its description, not
// from its own code.
var ErrUsedFromItsDescription = errors.New(
	"this ability is used from its description: build the action with Definition and pay its cost at the gate")

var _ Described = (*SecondWind)(nil)
var _ Described = (*ActionSurge)(nil)
var _ Described = (*Rage)(nil)
var _ Described = (*Frenzy)(nil)
var _ DescribesOptions = (*StepOfTheWind)(nil)
