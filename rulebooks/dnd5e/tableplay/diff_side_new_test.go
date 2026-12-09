// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"time"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// sideDeal and sideKeep make the verb the way the table is played now: the
// verb, then a nudge at the end of every wait, with no seat acting during one.
func sideDeal(in *tableplay.DealInput, at time.Time) (*tableplay.DealOutput, error) {
	in.At = at
	return playedDeal(ctx(), in)
}

func sideKeep(in *tableplay.KeepInput, at time.Time) (*tableplay.KeepOutput, error) {
	in.At = at
	return playedKeep(ctx(), in)
}

func sideLeave(in *tableplay.LeaveInput, at time.Time) (*tableplay.LeaveOutput, error) {
	in.At = at
	return playedLeave(ctx(), in)
}
