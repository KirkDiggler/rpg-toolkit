// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GrantFromStatus is a held status's grant step ([status.Grant]) on a
// monster: refused, in words, and nothing banked. A monster's turn holds no
// capacity a status grants yet (rpg-project#2012 G1): nothing seeds a
// monster's turn and empties such a bank, and nothing a monster does spends
// it, so banking it would be a grant that lasts forever and is never used.
// The courier asks the holder's sheet, whichever it is, so a monster holding
// a granting status fails closed here rather than being skipped. It answers
// the character sheet's GrantFromStatus.
func (m *Monster) GrantFromStatus(grant status.Grant) error {
	if m == nil {
		return rpgerr.Newf(rpgerr.CodeNil, "no holder to grant %s to", grant.Words())
	}
	return rpgerr.Newf(rpgerr.CodeInvalidArgument,
		"%s's turn holds no capacity a status grants: only a character's does, so %s is not banked",
		m.Name(), grant.Words())
}
