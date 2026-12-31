// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GrantFromStatus banks what a held status's grant step gives
// ([status.Grant]) on c's turn: the one door a grant reaches a character's
// sheet by. The courier that hears the step calls it on the holder's sheet
// (rpg-project#2013); this package does not decide when a grant is heard. A
// monster's sheet answers the same call by refusing (monster.Monster's
// GrantFromStatus), so the courier asks whichever sheet the holder has and
// never turns a read-only cast member back into a writer.
//
// It refuses, in words, and banks nothing: a nil character; a grant
// [status.Grant.Check] refuses (written in Go, past Decode); and a character
// with no turn (outside a fight), where banking would write nowhere and say
// nothing ([Character.BankCapacity] writes nothing on such a sheet).
//
// What it banks lasts the turn: the next turn's seed empties it.
func (c *Character) GrantFromStatus(grant status.Grant) error {
	if c == nil {
		return rpgerr.Newf(rpgerr.CodeNil, "no holder to grant %s to", grant.Words())
	}
	if err := grant.Check(); err != nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, err.Error())
	}
	if !c.InCombat() {
		return rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"%s has no turn to hold %s: a status grants capacity only on its holder's turn in a fight",
			c.GetName(), grant.Words())
	}
	for key, n := range grant.Capacity {
		c.BankCapacity(key, n)
	}
	return nil
}
