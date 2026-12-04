// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import "context"

// decisionKeep is the one decision a Decider is asked about in this package:
// how a guard keeps the dice it rolled.
const decisionKeep = "keep"

// WayAsk asks which way a seat plays the decision named.
type WayAsk struct {
	Member   string // the guard's seat
	Table    string // the table's id
	Decision string // "keep" in this slice
}

// Decider names the way a seat plays a decision. It returns a name only: the way reads the
// dice, inside tableplay. It must not roll, and it is asked before each guard
// roll. An error ends the verb with that error wrapped and changes nothing; a
// name no way answers to ends it with ErrUnknownWay before any die is rolled.
type Decider interface {
	Way(ctx context.Context, in *WayAsk) (Way, error)
}

// DefaultDecider answers best-two for every seat and every decision: how every
// guard has played since the table began.
type DefaultDecider struct{}

// Way answers WayBestTwo.
func (DefaultDecider) Way(context.Context, *WayAsk) (Way, error) { return WayBestTwo, nil }

// deciderOr is the decider a verb asks: the one it was given, or, for nil, the
// default decider.
func deciderOr(d Decider) Decider {
	if d == nil {
		return DefaultDecider{}
	}

	return d
}
