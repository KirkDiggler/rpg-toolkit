// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"

// SheetFacts is what the monster's stat block says about it, in one call:
// the facts the courier and session's status reads give a held status beside
// its sheet armor class and hit points. See [contributions.SheetFacts] for
// each field.
//
// A stat block names an armor class, not a loadout, so Armored and the hands
// are unknown, never a definite no; Shield is a known false
// ([Monster.HasShieldEquipped]); SpellSaveDC is zero, as nothing here casts;
// Numbers holds no class levels and no level ([Monster.Numbers]).
//
// It reads the stat block only, so it cannot fail. Each call returns new
// values the caller may change.
func (m *Monster) SheetFacts() contributions.SheetFacts {
	return contributions.SheetFacts{
		Shield:       contributions.Known(m.HasShieldEquipped()),
		ArmorClass:   m.SheetAC().Total,
		Numbers:      m.Numbers(),
		HitPoints:    m.GetHitPoints(),
		MaxHitPoints: m.GetMaxHitPoints(),
	}
}
