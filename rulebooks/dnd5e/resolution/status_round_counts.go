// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

// StatusRoundCountChange is what the rules said about one status's round count.
// Member holds the count (the giver for a giver-kept status); ApplicationID
// names the giving. When Rounds is positive, the caller arms CountName for that
// many rounds for that member and application.
// Otherwise the caller scales the giving's unnamed count by Numerator over
// Denominator, rounding down when RoundDown is set. If no rounds remain, the
// caller sends back a Lapse for that count with Cause. Resolution keeps no time.
type StatusRoundCountChange struct {
	Member        string
	ApplicationID string
	CountName     string
	Rounds        int
	Numerator     int
	Denominator   int
	RoundDown     bool
	Cause         string
}

// NextTurnAwaited records a status waiting for Member's next turn, announced
// when the status is attached or when the member's fight ends while it waits.
// The announcement itself arms nothing. A caller that keeps world time may
// count one round under ApplicationID and CountName, but only outside a fight;
// inside a fight the member's turn can end the wait.
type NextTurnAwaited struct {
	Member        string
	ApplicationID string
	CountName     string
}
