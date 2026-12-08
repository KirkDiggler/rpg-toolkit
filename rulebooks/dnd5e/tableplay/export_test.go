// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"

// RulesOf is the authored game of a table's settings, for the tests that play
// the game on the engine itself to reach a state no verb of the table can
// leave a sitting in (a ready hand with one seat in it).
func RulesOf(s Settings) (handplay.Rules, error) { return rulesOf(s) }
