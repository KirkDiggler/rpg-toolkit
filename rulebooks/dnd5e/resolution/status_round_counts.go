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
//
// OutsideFight marks a beginning the host starts only for a member outside
// a fight ([status.Count] OutsideFight): for a member in a fight's turn
// order the host starts nothing, since that member's own turn ends the
// status. Whoever keeps world time knows which clock the member is on;
// resolution does not, and passes the mark through.
type StatusRoundCountChange struct {
	Member        string
	ApplicationID string
	CountName     string
	Rounds        int
	Numerator     int
	Denominator   int
	RoundDown     bool
	Cause         string
	OutsideFight  bool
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

// count carries a [status.Count] step s did under at, as a change on
// [Output.StatusRoundCountChanges] by {Member: the holder, ApplicationID: the
// status's link, CountName: n.Name}:
//
//   - a beginning asks the host for n.Rounds world rounds (Rounds, read after
//     [status.FillFor], so a RoundsFrom number has filled it);
//   - a halving (n.Halve) asks the host to halve the count it is running,
//     rounding down: Numerator 1, Denominator 2, RoundDown, and Cause the
//     status whose giving halved it (the event's "status" fact; the halving
//     status's own name on any other event). Halved to nothing, the host
//     sends back a Lapse with that Cause at once, and the boundary fires
//     Lapsed with halved yes ([boundaryMachine.hearLapse]).
//
// The host keeps the rounds, in or out of a fight, and sends back a [Lapse]
// by that holder, link and name; the boundary fires [status.Lapsed] at the
// status of that link.
//
// Errors: [ErrStepLimit]; a count on a status with no link, which no Lapse
// could name, or a beginning of no rounds ([ErrBadStep], naming the holder
// and status).
func (c *courier) count(s sourced, n status.Count, at courierEvent) error {
	if err := c.spend(s, at); err != nil {
		return err
	}
	if s.Link == "" {
		return fmt.Errorf("%w: %s's %s counts %q on %q, and a status with no link cannot be lapsed",
			ErrBadStep, s.Holder, s.Status, n.Name, at.Event.Subject)
	}
	change := StatusRoundCountChange{Member: s.Holder, ApplicationID: s.Link, CountName: n.Name}
	switch {
	case n.Halve:
		change.Numerator, change.Denominator, change.RoundDown = 1, 2, true
		change.Cause = s.Status
		if given, ok := at.Event.Facts[status.FacetStatus]; ok && given != "" {
			change.Cause = string(given)
		}
	case n.Rounds <= 0:
		return fmt.Errorf("%w: %s's %s counts %q for %d rounds", ErrBadStep, s.Holder, s.Status, n.Name, n.Rounds)
	default:
		change.Rounds, change.OutsideFight = n.Rounds, n.OutsideFight
	}
	c.cast.counts = append(c.cast.counts, change)
	return nil
}
