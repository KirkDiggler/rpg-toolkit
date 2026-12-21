// Package mechanics is the leaf: what an effect applies to, said as data.
//
// Mission: let a rulebook say "this applies to these rolls" without code.
// Goals: a target is named facts; matching is plain and the same for every
// rulebook. Anti-goals: no rulebook words, no effects, no rolling.
package mechanics

import "slices"

// Facet is the name of one fact about a roll: "roll", "reach", "ability".
// The rulebook names them.
type Facet string

// Value is what a facet holds: "damage", "melee", "str".
type Value string

// Facts describe the roll being made: one value for each facet that applies.
type Facts map[Facet]Value

// Target is what an effect applies to: for each facet it names, the values it
// accepts. A facet it leaves out accepts any value; a facet named with no
// values accepts none.
type Target map[Facet][]Value

// Covers reports whether the roll described by facts has, for every facet t
// names, one of the values t accepts.
func (t Target) Covers(facts Facts) bool {
	for f, vs := range t {
		if !slices.Contains(vs, facts[f]) {
			return false
		}
	}
	return true
}

// Targets are alternatives: an effect aimed at them applies when any one
// covers the roll, and applies once however many do. An empty list covers
// nothing.
type Targets []Target

// Covers reports whether any one of ts covers the roll described by facts.
func (ts Targets) Covers(facts Facts) bool {
	for _, t := range ts {
		if t.Covers(facts) {
			return true
		}
	}
	return false
}
