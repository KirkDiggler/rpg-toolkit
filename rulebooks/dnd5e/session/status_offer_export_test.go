// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/play/interrupt"
)

// ReactRowsForTest is the REACT rows a member's open windows compile to
// ([reactDeclaration]), read without the rest of Afford. A statuses-only
// run's Afford preview rows are session-plan P5's, so a test of a window on
// the statuses path reads its row from here.
func (m *Manager) ReactRowsForTest(ctx context.Context, sessionID, member string) ([]Declaration, error) {
	data, err := m.loadSessionData(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	ledger, err := interrupt.LoadLedger(data.Windows)
	if err != nil {
		return nil, err
	}
	open, err := ledger.Open()
	if err != nil {
		return nil, err
	}
	var rows []Declaration
	for _, window := range open {
		if string(window.Audience) != member {
			continue
		}
		row, err := reactDeclaration(sessionID, member, window)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}
