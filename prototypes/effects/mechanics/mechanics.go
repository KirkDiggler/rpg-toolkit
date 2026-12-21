// Package mechanics is the leaf: what an effect applies to, said as data.
//
// Mission: let a rulebook say "this applies to these rolls" without code.
// Goals: a target is named facts; matching is plain and the same for every
// rulebook. Anti-goals: no rulebook words, no effects, no rolling.
package mechanics

// Facet is the name of one fact about a roll: "roll", "reach", "ability".
// The rulebook names them.
type Facet string

// Value is what a facet holds: "damage", "melee", "str".
type Value string

// Target is the facts an effect applies to. A facet the target leaves out
// matches any value.
type Target map[Facet]Value

// Covers reports whether roll, the roll being made described in full, has
// every fact t names.
func (t Target) Covers(roll Target) bool {
	for f, v := range t {
		if roll[f] != v {
			return false
		}
	}
	return true
}
