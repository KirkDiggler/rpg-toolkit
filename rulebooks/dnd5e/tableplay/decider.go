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

	// Numbers are the numbers in the open at the table at THIS ask, by name
	// (the Number* constants, [HandedNumbers]), in copper: what a guard can
	// see. A FRESH MAP PER ASK, so a decider that changes it changes nothing at
	// the table and nothing the next ask holds. Nothing here is another seat's
	// unshown dice or any purse.
	Numbers map[string]int
}

const (
	// NumberPot is the coins in the pot at the ask, in copper.
	NumberPot = "pot"
	// NumberStake is the table's stake per hand ([Settings.Stake]), in copper.
	NumberStake = "stake"
)

// HandedNumbers is every name the table hands a guard's decision, sorted: what
// a site's `number:` condition may name and have an answer.
func HandedNumbers() []string { return []string{NumberPot, NumberStake} }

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
