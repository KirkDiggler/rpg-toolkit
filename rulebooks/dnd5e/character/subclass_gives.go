// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"

// SubclassGives is what the sheet's subclass has given, level by level up
// to its class level, each part in a player's words and marked whether it
// plays (rpg-project#2081). It is the same derivation the subclass offer
// carried before the pick ([choices.SubclassGives]), so the sheet and the
// choice screen cannot disagree. Nil for a sheet with no subclass.
func (c *Character) SubclassGives() []choices.Given {
	if c.subclassID == "" {
		return nil
	}
	var out []choices.Given
	for level := 1; level <= c.ClassLevel(c.classID); level++ {
		out = append(out, choices.SubclassGives(c.subclassID, level)...)
	}
	return out
}
