// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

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

// count carries a [status.Count] step s did under at: it asks the host for
// n.Rounds world rounds for s's status, appended to
// [Output.StatusRoundCountChanges] as {Member: the holder, ApplicationID: the
// status's link, CountName: n.Name, Rounds}. The host keeps the rounds, in or
// out of a fight, and sends back a [Lapse] by that holder, link and name; the
// boundary fires [status.Lapsed] at the status of that link
// ([boundaryMachine.lapse]). Rounds is read after [status.FillFor], so a
// RoundsFrom number has filled it.
//
// GAP: a count only begins here. Scaling a count (the change's Numerator,
// Denominator, RoundDown and Cause) waits for a Count that says so (a Halve)
// in the status words at a later pin; nothing on this path writes them.
//
// Errors: [ErrStepLimit]; a count on a status with no link, which no Lapse
// could name, or one of no rounds ([ErrBadStep], naming the holder and status).
func (c *courier) count(s sourced, n status.Count, at courierEvent) error {
	if err := c.spend(s, at); err != nil {
		return err
	}
	if s.Link == "" {
		return fmt.Errorf("%w: %s's %s counts %q on %q, and a status with no link cannot be lapsed",
			ErrBadStep, s.Holder, s.Status, n.Name, at.Event.Subject)
	}
	if n.Rounds <= 0 {
		return fmt.Errorf("%w: %s's %s counts %q for %d rounds", ErrBadStep, s.Holder, s.Status, n.Name, n.Rounds)
	}
	c.cast.counts = append(c.cast.counts, StatusRoundCountChange{
		Member: s.Holder, ApplicationID: s.Link, CountName: n.Name, Rounds: n.Rounds,
	})
	return nil
}
