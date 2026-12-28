// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Three stories of a held status its holder may throw off with a saving throw
// at the end of each of its own turns (rpg-project#1694). The bench stands in
// for the roll: it rolls the die the story gives, bare, and removes.

var conSave13 = status.UntilSave{Ability: "constitution", DC: 13}
