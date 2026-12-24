// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

// SheetFacts is what the monster's stat block says for its held statuses'
// sheet questions ([status.ReadSheet], [status.RulebookSheet]), in one call:
// Sheet is the stat block's written armor class ([Monster.SheetAC]) and
// Numbers its own numbers ([Monster.Numbers]: no level and no class levels).
//
// Armored and Shield are false. A stat block names a number, not a loadout:
// whatever armor or shield the creature has is already inside Sheet, so a
// status adding for either would count it twice ([Monster.HasShieldEquipped]
// is the same answer). The sheet holds no game and asks no status. It reads
// the stat block only and cannot fail; the Numbers map is the caller's.
func (m *Monster) SheetFacts() status.SheetFacts {
	return status.SheetFacts{
		Shield:  m.HasShieldEquipped(),
		Sheet:   m.SheetAC().Total,
		Numbers: m.Numbers(),
	}
}
