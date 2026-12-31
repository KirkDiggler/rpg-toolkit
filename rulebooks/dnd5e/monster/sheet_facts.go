// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

// SheetFacts is what the monster's stat block says for its held statuses'
// sheet questions ([status.ReadSheet], [status.RulebookSheet]), in one call:
// Sheet is the stat block's written armor class ([Monster.SheetAC]) and
// Numbers its own numbers ([Monster.Numbers]: no level and no class levels).
//
// Armored is [status.Unsaid]: a stat block names a number, not a loadout,
// so whether armor is inside Sheet is not known, and a guessed no would let
// a status gated on unarmored (unarmored defense) add on top of armor
// already counted. Left unsaid, such a status depends and the read is
// refused naming it; a status that sets a base (mage armor) still reads.
// A status narrowed by armored is not given to a monster at all
// ([status.Holdable]).
// Shield is said from [Monster.HasShieldEquipped], which the monster does
// know; Speed is the stat block's walking speed only: a fly, swim, climb or
// burrow speed is not asked of the statuses and is not changed by them
// (exhaustion's speed 0 grounds the walk alone). The sheet saves no game: for these questions the caller that holds
// one asks ([Monster.ReadStatusesIn] is the runtime game the sheet's own
// limits are read in). It reads the stat
// block only and cannot fail; the Numbers map is the caller's.
func (m *Monster) SheetFacts() status.SheetFacts {
	return status.SheetFacts{
		Shield:  status.SaidOf(m.HasShieldEquipped()),
		Sheet:   m.SheetAC().Total,
		Speed:   m.Speed().Walk,
		Numbers: m.Numbers(),
	}
}
