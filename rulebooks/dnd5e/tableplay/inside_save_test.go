// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"errors"
)

// RollSave makes insideChecker a Checker. Lady's Favor asks no save.
func (c *insideChecker) RollSave(context.Context, *SaveAsk) (*Score, error) {
	return nil, errors.New("the dice table's test Checker rolls no save")
}

// with makes the work roll through this Checker: the test's host over the old seam.
func (w *work) with(c Checker) *work {
	l := w.host.(*legacyHost)
	l.checker = c

	return w
}
