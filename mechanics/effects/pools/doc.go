// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package pools holds a status's own counts: named resources, and one way to
// ask of them and change them.
//
// Mission: keep counts that are drained and filled, and nothing else.
//
// A Pool is resources by name. A Change says what moves: each Drain is taken,
// down to 0, and each Fill added, up to Max. Pool.Apply returns a new Pool
// and never changes its receiver. Draining an exact number that is not there
// takes nothing and returns a *Short, a typed error; the caller decides what
// that means. An Amount is a number, all of it, or a number the caller
// supplies by name; written as data it is a number, "all", or any other word,
// which names the number.
//
// The package knows no events, no rules, and no idea of why a count moves or
// of what follows when one is empty. Package effects decides when to ask it.
//
// This package is not mechanics/resources, which is a different, unchanged
// module; it is the pool the statuses-are-data leaf in package effects carries
// (docs/ideas/statuses-are-data).
package pools
