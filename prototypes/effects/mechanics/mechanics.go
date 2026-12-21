// Package mechanics is the leaf: on something, when it applies, at a cost,
// do something. A condition is its resources and a list of rules that say
// exactly that, as data.
//
// Mission: let a rulebook write its conditions as rules, without code.
// Goals: one rule shape (on, when, cost, do, gain); resources a condition
// spends and refills; firing an event returns values and changes nothing.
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

// Facts are one value for each facet that applies. An event carries them.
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

// Resource is a count a condition keeps: uses left, or a mark that something
// happened. It never goes below 0 or above Max.
type Resource struct {
	Max     int
	Have    int       // what is left now
	Refresh []Subject // the events that fill it back to Max
}

// Else is what happens when a rule applies but cannot pay its cost.
type Else string

const (
	// Skip is the default: the rule does nothing this time.
	Skip Else = ""
	// End ends the condition.
	End Else = "end"
)

// Rule says: on these events, when these facts hold, at this cost, do these
// things. D is whatever the rulebook's rules do; the leaf never looks inside
// one.
type Rule[D any] struct {
	On   []Subject      // the events it listens for; any one
	When []When         // alternatives; any one is enough, and none means always
	Cost map[string]int // resources paid before anything is done
	Else Else           // what happens when the cost cannot be paid
	Do   []D            // what it does
	Gain map[string]int // resources added, up to their Max
}

// applies reports whether r is on e and one of its whens covers e's facts.
func (r Rule[D]) applies(e Event) bool {
	if !slices.Contains(r.On, e.Subject) {
		return false
	}
	return len(r.When) == 0 || slices.ContainsFunc(r.When, func(w When) bool { return w.Covers(e.Facts) })
}

// Condition is its resources and the rules that spend and refill them.
type Condition[D any] struct {
	Resources map[string]Resource
	Rules     []Rule[D]
}

// Check reports the first thing wrong with c: a rule that pays or gains a
// resource c does not declare, an unknown else, or a resource that starts
// outside 0 to its Max. A condition read from data is checked once, when it
// is loaded.
func (c Condition[D]) Check() error {
	for _, name := range slices.Sorted(maps.Keys(c.Resources)) {
		if r := c.Resources[name]; r.Have < 0 || r.Have > r.Max {
			return fmt.Errorf("resource %q starts at %d, outside 0 to %d", name, r.Have, r.Max)
		}
	}
	for i, r := range c.Rules {
		if r.Else != Skip && r.Else != End {
			return fmt.Errorf("rule %d: unknown else %q", i, r.Else)
		}
		for _, name := range slices.Sorted(maps.Keys(r.Cost)) {
			if _, ok := c.Resources[name]; !ok {
				return fmt.Errorf("rule %d pays %q, which is not a declared resource", i, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(r.Gain)) {
			if _, ok := c.Resources[name]; !ok {
				return fmt.Errorf("rule %d gains %q, which is not a declared resource", i, name)
			}
		}
	}
	return nil
}

// Fire fires e at c. First the resources e refreshes are filled. Then each
// rule that applies pays its cost and does its things, in rule order, each
// paying from what the ones before it left; a rule that cannot pay does
// nothing, or ends the condition if its Else says so. It returns what was
// done, the condition with its resources afterwards, and whether it ended.
// c is left alone.
func (c Condition[D]) Fire(e Event) (do []D, after Condition[D], ended bool) {
	have := maps.Clone(c.Resources)
	if have == nil {
		have = map[string]Resource{}
	}
	for name, r := range have {
		if slices.Contains(r.Refresh, e.Subject) {
			r.Have = r.Max
			have[name] = r
		}
	}
	for _, rule := range c.Rules {
		if !rule.applies(e) {
			continue
		}
		if !canPay(have, rule.Cost) {
			ended = ended || rule.Else == End
			continue
		}
		for name, n := range rule.Cost {
			r := have[name]
			r.Have -= n
			have[name] = r
		}
		do = append(do, rule.Do...)
		for name, n := range rule.Gain {
			r := have[name]
			r.Have = min(r.Have+n, r.Max)
			have[name] = r
		}
	}
	return do, Condition[D]{Resources: have, Rules: c.Rules}, ended
}

// canPay reports whether have holds every amount cost asks for.
func canPay(have map[string]Resource, cost map[string]int) bool {
	for name, n := range cost {
		if have[name].Have < n {
			return false
		}
	}
	return true
}

// Held is the conditions one creature holds.
type Held[D any] []Condition[D]

// Fire fires e at every condition held. It returns everything they do, and
// what is held afterwards: each condition with its resources as they are
// now, without the ones that ended.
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
