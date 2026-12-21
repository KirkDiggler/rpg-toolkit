// Package mechanics is the leaf: on something, when it applies, an effect
// does something. This package says the "on" and the "when", as data.
//
// Mission: let a rulebook say "this applies to these events" without code.
// Goals: an event is a subject and its facts; matching is plain and the
// same for every rulebook. Anti-goals: no rulebook words, no effects, no
// rolling.
package mechanics

import "slices"

// Subject is what fired, from the holder's side: "attack" when the holder
// attacks, "attacked" when the holder is attacked. The rulebook names them.
type Subject string

// Facet is the name of one fact about an event: "ability", "reach".
type Facet string

// Value is what a facet holds: "str", "melee".
type Value string

// Facts describe one event: one value for each facet that applies.
type Facts map[Facet]Value

// Event is what fired: its subject and its facts.
type Event struct {
	Subject Subject
	Facts   Facts
}

// When is the facts an effect accepts: for each facet it names, the values
// it accepts. A facet it leaves out accepts any value; a facet named with no
// values accepts none.
type When map[Facet][]Value

// Covers reports whether facts have, for every facet w names, one of the
// values w accepts.
func (w When) Covers(facts Facts) bool {
	for f, vs := range w {
		if !slices.Contains(vs, facts[f]) {
			return false
		}
	}
	return true
}

// Target is what an effect is on: the subjects it listens to, and for each,
// when it applies. Several subjects are alternatives.
type Target map[Subject]When

// Covers reports whether e's subject is one t is on, and its facts apply.
func (t Target) Covers(e Event) bool {
	w, ok := t[e.Subject]
	return ok && w.Covers(e.Facts)
}

// Targets are alternatives: an effect aimed at them applies when any one
// covers the event, and applies once however many do. An empty list covers
// nothing.
type Targets []Target

// Covers reports whether any one of ts covers e.
func (ts Targets) Covers(e Event) bool {
	for _, t := range ts {
		if t.Covers(e) {
			return true
		}
	}
	return false
}
