// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// writtenContestSeats is the contest scene the golden plays: written in keys, bob and the
// guards at it, a blessed seat.
func writtenContestSeats() contestSeats {
	return contestSeats{bob: true, guards: true, blessed: "bob"}
}
