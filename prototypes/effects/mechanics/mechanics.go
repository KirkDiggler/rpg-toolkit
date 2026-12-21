// Package mechanics is the leaf: on something, when it applies, do
// something. A condition is a store and a list of rules that say exactly
// that, as data.
//
// Mission: let a rulebook write its conditions as rules, without code.
// Goals: one rule shape (on, when, do); a store a condition reads and
// writes; firing an event returns values and changes nothing.
// Anti-goals: no rulebook words, no idea of what a rule does, no rolling, no
// bus, no saving.
package mechanics

import (
	"fmt"
	"maps"
	"slices"
)

// Subject is what fired, from the holder's side: "attack" when the holder
// attacks, "attacked" when the holder is attacked. The rulebook names them.
type Subject string

// Facet is the name of one fact: "ability", "reach".
type Facet string

// Value is what a facet holds: "str", "melee".
type Value string

// Facts are one value for each facet that applies. An event carries facts,
// and a condition's store is facts too.
type Facts map[Facet]Value

// Event is what fired: its subject and its facts.
type Event struct {
	Subject Subject
	Facts   Facts
}

// When is the facts a rule accepts: for each facet it names, the values it
// accepts. A facet it leaves out accepts any value; a facet named with no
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

// Rule says: on these events, when these facts hold, do these things. D is
// whatever the rulebook's rules do; the leaf never looks inside one.
type Rule[D any] struct {
	On   []Subject // the events it listens for; any one
	When []When    // alternatives; any one is enough, and none means always
	Do   []D       // what it does
	Set  Facts     // what it writes to the condition's store
	End  bool      // whether the condition ends
}

// applies reports whether r is on e and one of its whens covers facts.
func (r Rule[D]) applies(e Event, facts Facts) bool {
	if !slices.Contains(r.On, e.Subject) {
		return false
	}
	return len(r.When) == 0 || slices.ContainsFunc(r.When, func(w When) bool { return w.Covers(facts) })
}

// Condition is a store and the rules that read and write it.
type Condition[D any] struct {
	Store Facts
	Rules []Rule[D]
}

// Check reports the first rule that sets a name the store does not declare.
// A condition read from data is checked once, when it is loaded.
func (c Condition[D]) Check() error {
	for i, r := range c.Rules {
		for _, name := range slices.Sorted(maps.Keys(r.Set)) {
			if _, ok := c.Store[name]; !ok {
				return fmt.Errorf("rule %d sets %q, which the store does not declare", i, name)
			}
		}
	}
	return nil
}

// Fire asks every rule about e. A when is checked against e's facts beside
// the store as it was before e, so rule order does not change who applies;
// where both name a facet, the event's value is the one read. It returns
// what the applying rules do, in rule order, the condition with its store
// after their sets, and whether one of them ended it. c is left alone.
func (c Condition[D]) Fire(e Event) (do []D, after Condition[D], ended bool) {
	facts := maps.Clone(c.Store)
	if facts == nil {
		facts = Facts{}
	}
	maps.Copy(facts, e.Facts)

	after = Condition[D]{Store: maps.Clone(c.Store), Rules: c.Rules}
	for _, r := range c.Rules {
		if !r.applies(e, facts) {
			continue
		}
		do = append(do, r.Do...)
		if after.Store == nil && len(r.Set) > 0 {
			after.Store = Facts{}
		}
		maps.Copy(after.Store, r.Set)
		ended = ended || r.End
	}
	return do, after, ended
}

// Held is the conditions one creature holds.
type Held[D any] []Condition[D]

// Fire fires e at every condition held. It returns everything they do, and
// what is held afterwards: each condition with its new store, without the
// ones that ended. A condition that ends still does what its rules said.
func (h Held[D]) Fire(e Event) ([]D, Held[D]) {
	var do []D
	after := make(Held[D], 0, len(h))
	for _, c := range h {
		d, next, ended := c.Fire(e)
		do = append(do, d...)
		if !ended {
			after = append(after, next)
		}
	}
	return do, after
}
