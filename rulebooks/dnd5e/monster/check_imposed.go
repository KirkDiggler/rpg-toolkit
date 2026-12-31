// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// CheckImposed is what the monster's own gear imposes on check, as a
// character's sheet answers it (rpg-project#2043): nothing. A stat block
// has no loadout; whatever its gear does is already inside its authored
// numbers (its armour class, its skill bonuses), so it brings no
// disadvantage source of its own. It returns nil for every check.
func (m *Monster) CheckImposed(_ checks.Check) []dnd5eEvents.RollSource {
	return nil
}
