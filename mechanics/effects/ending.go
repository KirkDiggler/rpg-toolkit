// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

// Ending is one way a status ends by itself: on one of these events, when
// one of these facts holds (none means always). With Unless, it ends only
// if none of those events was heard since the last time this ending came
// up: "at the end of your turn, unless you attacked or were damaged since
// your last one". An Ending with Unless stores a mark under its Name, so
// Status.Check refuses one with no Name.
type Ending struct {
	// Name keys the mark an Unless ending keeps, so the mark survives the
	// ending moving in the list. Endings without Unless may stay unnamed.
	Name   string `json:"name"`
	On     []Subject
	When   []When
	Unless []Subject
	// Grace means the ending starts put off: Take sets its kept mark as the
	// status is given, so the first time it comes up it is put off without
	// the holder having heard an Unless event. Rage does not end at the end
	// of the turn it was entered on. Check refuses Grace without Unless.
	Grace bool `json:"grace,omitempty"`
	// Why is the reason a status ended by this ending reports, as Gone.Why
	// and as the Reason fact its own Ends effects read, such as "rested" or
	// "fight_ended". Empty means ByRule. Check refuses the leaf's other
	// reasons (Emptied, Ended, Replaced, Done), which mean something else.
	Why Value `json:"why,omitempty"`
}

// Gone is one status that ended: its name, its link, and why (one of the
// reason values Emptied, ByRule, Ended, Replaced, Done).
type Gone struct {
	Status, Link string
	Why          Value
}

// Why a status ended. Reason is the fact on the Ends event, so an effect on
// Ends can tell them apart, and the value is what Hear, Leave and Take
// report in a Gone.
const (
	// Reason is the facet that carries why a status ended on the Ends event.
	Reason Facet = "reason"
	// Emptied means a drain, an effect's or Pay's, left a resource named
	// in EndsWhenEmpty empty.
	Emptied Value = "emptied"
	// ByRule means one of the status's own Endings came up and it names no
	// Why of its own.
	ByRule Value = "rule"
	// Ended means something else ended it, through End or Leave.
	Ended Value = "ended"
	// Replaced means a status of its name with Again Replace was given.
	Replaced Value = "replaced"
	// Done means a fleeting status has done what it does on Taken.
	Done Value = "done"
)

// last is what c does as it ends: the dos of its effects on Ends whose When
// covers the reason. Nothing is drained or filled; the status is going.
func (c Status[D]) last(why Value) []D {
	var do []D
	for _, effect := range c.Effects {
		if effect.applies(Event{Subject: Ends, Facts: Facts{Reason: why}}) {
			do = append(do, effect.Do...)
		}
	}
	return do
}
