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
// takes nothing and returns a *Short, a typed error; a Change naming a
// resource the pool does not hold takes nothing and returns an *Undeclared.
// The caller decides what each means. An Amount is a number, all of it, or a
// number the caller supplies by name. The package holds Go values and reads
// no data: how a pool is written is the rulebook's business.
//
// A resource may carry refill lines (Refill): on the event named On, fill by
// Fill. Pool.Raised is the pool told that an event was raised; it returns a
// new Pool with each resource that has a line on that event filled, up to
// Max, and leaves every other resource as it was. An event is only a name
// here: the package does not know what any event means, one event never
// stands for another, and the pool keeps no subscription. It listens only by
// being told. Pool.Check refuses a line with no event, a line whose amount
// sets more than one of N, All and From or a negative N, and two lines on one
// resource for the same event.
//
// The package knows no rules, and no idea of why a count moves or of what
// follows when one is empty. Package effects decides when to ask it, and the
// caller decides which events to raise.
//
// This package is not mechanics/resources, which is a different, unchanged
// module; it is the pool the statuses-are-data leaf in package effects carries
// (docs/ideas/statuses-are-data).
package pools
