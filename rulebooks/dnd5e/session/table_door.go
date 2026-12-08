// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableDoor is the session's side of every payment a table asks for: the
// table's Door over resolution.Pay and the verb's own pending sheets.
//
// THIS IS A STUB so the module compiles again after the pin move; the next
// commits give it its tests and its body.
type tableDoor struct {
	scope  *writeScope
	sheets sheetStore
	held   *pendingSheets
}

var _ tableplay.Door = &tableDoor{}

var errDoorNotBuilt = errors.New("session: the table's door is not built yet")

// CanPay is not built yet.
func (d *tableDoor) CanPay(context.Context, *tableplay.PayAsk) (bool, error) {
	return false, errDoorNotBuilt
}

// Pay is not built yet.
func (d *tableDoor) Pay(context.Context, *tableplay.PayAsk) (*tableplay.Paid, error) {
	return nil, errDoorNotBuilt
}

// Holds is not built yet.
func (d *tableDoor) Holds(context.Context, *tableplay.HoldsAsk) (*tableplay.Holdings, error) {
	return &tableplay.Holdings{}, nil
}
