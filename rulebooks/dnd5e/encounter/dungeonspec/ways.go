// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

// BuiltInWays is every way of playing a game this build knows, as `play:`
// writes it (rpg-project#1560). It is SEALED HERE because this module cannot
// import the rulebook that owns the ways (tableplay.Ways): a test in the
// session, which imports both, pins the two lists equal, so a way added on one
// side and missed on the other fails there. When ways become authored on the
// game, the compiler also accepts that game's names.
var BuiltInWays = []string{"best-two", "careful", "reckless"}
