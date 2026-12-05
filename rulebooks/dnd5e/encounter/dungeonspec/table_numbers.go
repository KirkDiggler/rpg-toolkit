// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

// TableNumbers is every number a table hands when it asks a guard how to play,
// by the name a `number:` condition reads (rpg-project#1569), sorted. It
// MIRRORS tableplay's HandedNumbers, the way [BuiltInWays] mirrors its ways:
// this module cannot import the rulebook that owns them, and a test in the
// session, which imports both, pins the two lists equal, so a number added on
// one side and missed on the other fails there. The name check applies to rows
// under the `table` key only: nothing hands numbers under another key today,
// and a `number:` row there compiles and is never true.
var TableNumbers = []string{"pot", "stake"}
