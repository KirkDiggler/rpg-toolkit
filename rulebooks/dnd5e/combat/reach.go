// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

// DefaultMeleeReach is the default melee reach for most combatants in grid units.
// In D&D 5e with 5ft squares, this is 1 unit (5 feet).
// Reach weapons extend this to 2 units (10 feet).
//
// It outlived movement.go, which rpg-project#319 Phase 6 deleted around it,
// and the opportunity-attack condition that once named it as a compile-time
// witness went with the conditions package in #3136. The courier reads it:
// a move that leaves a holder's reach is one that starts within it and ends
// beyond it.
const DefaultMeleeReach = 1.0
