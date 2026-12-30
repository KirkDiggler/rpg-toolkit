// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package features provides D&D 5e class features implementation.
//
// A feature is described in one of two ways, or not yet at all. A feature
// that implements [Described] says what it does as one action description
// (Second Wind, Action Surge, Rage). A feature that implements
// [DescribesOptions] says it as several options, each with a stable key, a
// name and its own description (price and effect): the sheet lists a row per
// option under the one feature ref and compiles the option a caller names.
// Step of the Wind is the first, with two: "dash", a description that is only
// its price (a bonus action and 1 ki, banking its owner's speed in movement),
// and "disengage", which gives disengaging. The rogue's Cunning Action
// describes the same pair for a bonus action alone; one builder makes both
// features' pair (dashAndDisengage). A feature is never both, and either kind refuses its own Activate with
// [ErrUsedFromItsDescription]: it is used from its description, paid at the
// gate. A feature that implements [GivingFeature] is used through its own
// code and returns the status its use gives.
package features
