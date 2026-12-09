// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableStatuses is the session's side of a status a game gives: the table's
// Statuses seam, over the one road every status the session gives takes
// ([Manager.giveStatusGroup]).
//
// THE REFACTOR COMMIT'S STUB: it takes nothing yet. The next commits give it
// its tests and its body.
type tableStatuses struct {
	m     *Manager
	scope *writeScope
	table string
}

var _ tableplay.Statuses = &tableStatuses{}

// Give is the stub: every ask is refused.
func (s *tableStatuses) Give(context.Context, *tableplay.GiveStatus) error {
	return fmt.Errorf("the status is not given yet")
}

// tableSeams is every seam one table verb is handed, built once for the verb's
// scope: the dice, the check seam, the teller, the coin door and the status
// giver. A verb that plays guards takes all of them.
type tableSeams struct {
	dice     *diceSeam
	checker  *tableChecker
	teller   tableTeller
	door     *tableDoor
	statuses *tableStatuses
}

// tableSeamsFor builds the seams of one verb on one table.
func (m *Manager) tableSeamsFor(scope *writeScope, sheets sheetStore, held *pendingSheets, table string) *tableSeams {
	dice := &diceSeam{roller: m.dice}

	return &tableSeams{
		dice: dice,
		// THE CHECKER every verb that plays guards on takes: a guard's answer
		// watches or turns needs it (refused up front otherwise), and a guard's
		// watch or turn is rolled through it, as a player's is.
		checker: m.newTableChecker(scope, sheets, held, dice),
		// THE TELLER: each guard seat is told what a player in his seat would be
		// told, through his own machine (table_teller.go).
		teller: tableTeller{enc: scope.enc, dice: dice},
		// THE DOOR every verb takes: coin is paid at it, from the sheets this verb
		// holds, and lands only when the verb returns nil (table_door.go).
		door:     &tableDoor{scope: scope, sheets: sheets, held: held},
		statuses: &tableStatuses{m: m, scope: scope, table: table},
	}
}

// apply gives what the verb took, once it has returned nil. A nil giver gives
// nothing.
func (s *tableStatuses) apply(context.Context) error { return nil }
