// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

// rulebookGame is the rulebook's own game ([status.RulebookGame]), the one
// a test hands a call that needs no statuses of its own: every call is
// given a game, and a catalog giving names this one.
func rulebookGame() *status.Game { return status.RulebookGame() }
