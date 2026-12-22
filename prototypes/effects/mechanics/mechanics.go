// Package mechanics is the leaf: on something, when it applies, at a cost,
// do something. A condition is its resources and a list of effects that say
// exactly that, as data.
//
// Mission: let a rulebook write its conditions as effects, without code.
// Goals: one effect shape (on, when, cost, do, gain), and an effect is the only
// thing that listens; resources a condition spends and refills; firing an
// event returns values and changes nothing.
// Anti-goals: no rulebook words, no idea of what an effect does, no rolling, no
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

// Event is what fired: its subject, its facts, and any numbers it carries,
// such as how much damage was taken.
type Event struct {
	Subject Subject
	Facts   Facts
	Numbers map[string]int
}

// When is the facts an effect accepts: for each facet it names, the values it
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
	Max       int
	Have      int  // what is left now
	WhenEmpty Else // End ends the condition once Have is 0
}

// Else is what happens when an effect applies but cannot pay its cost.
type Else string

const (
	// Skip is the default: the effect does nothing this time.
	Skip Else = ""
	// End ends the condition.
	End Else = "end"
)

// Effect says: on these events, when these facts hold, at this cost, do these
// things. D is whatever the rulebook's effects do; the leaf never looks inside
// one.
type Effect[D any] struct {
	On   []Subject      // the events it listens for; any one
	When []When         // alternatives; any one is enough, and none means always
	Need map[string]int // resources it must have, and does not spend
	Cost map[string]int // resources paid before anything is done
	// Drain spends a resource by a number the event carries, or all that is
	// left if that is less. It needs at least 1 left.
	Drain map[string]string
	Else  Else           // what happens when the cost cannot be paid
	Do    []D            // what it does
	Gain  map[string]int // resources added, up to their Max
}

// applies reports whether r is on e and one of its whens covers e's facts.
func (r Effect[D]) applies(e Event) bool {
	if !slices.Contains(r.On, e.Subject) {
		return false
	}
	return len(r.When) == 0 || slices.ContainsFunc(r.When, func(w When) bool { return w.Covers(e.Facts) })
}

// Condition is its resources and the effects that spend and refill them.
type Condition[D any] struct {
	Resources map[string]Resource
	Effects   []Effect[D]
}

// Check reports the first thing wrong with c: an effect that pays or gains a
// resource c does not declare, an unknown else, or a resource that starts
// outside 0 to its Max. A condition read from data is checked once, when it
// is loaded.
func (c Condition[D]) Check() error {
	for _, name := range slices.Sorted(maps.Keys(c.Resources)) {
		r := c.Resources[name]
		if r.Have < 0 || r.Have > r.Max {
			return fmt.Errorf("resource %q starts at %d, outside 0 to %d", name, r.Have, r.Max)
		}
		if r.WhenEmpty != Skip && r.WhenEmpty != End {
			return fmt.Errorf("resource %q: unknown when_empty %q", name, r.WhenEmpty)
		}
		if r.WhenEmpty == End && r.Have == 0 {
			return fmt.Errorf("resource %q ends the condition when empty, and starts empty", name)
		}
	}
	for i, r := range c.Effects {
		if r.Else != Skip && r.Else != End {
			return fmt.Errorf("effect %d: unknown else %q", i, r.Else)
		}
		for _, name := range slices.Sorted(maps.Keys(r.Cost)) {
			if _, ok := c.Resources[name]; !ok {
				return fmt.Errorf("effect %d pays %q, which is not a declared resource", i, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(r.Need)) {
			if _, ok := c.Resources[name]; !ok {
				return fmt.Errorf("effect %d needs %q, which is not a declared resource", i, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(r.Drain)) {
			if _, ok := c.Resources[name]; !ok {
				return fmt.Errorf("effect %d drains %q, which is not a declared resource", i, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(r.Gain)) {
			if _, ok := c.Resources[name]; !ok {
				return fmt.Errorf("effect %d gains %q, which is not a declared resource", i, name)
			}
		}
	}
	return nil
}

// Fire fires e at c. Each effect that applies and has what it needs pays its
// cost and its drain and does its things, in effect order, each paying from
// what the ones before it left; an effect that cannot pay does nothing, or ends
// the condition if its Else says so. Afterwards a resource that is empty
// ends the condition if its WhenEmpty says so. It returns what was done, the
// condition with its resources afterwards, and whether it ended. c is left
// alone.
func (c Condition[D]) Fire(e Event) (do []D, after Condition[D], ended bool) {
	have := maps.Clone(c.Resources)
	if have == nil {
		have = map[string]Resource{}
	}
	for _, effect := range c.Effects {
		if !effect.applies(e) {
			continue
		}
		if !canPay(have, effect.Cost) || !canPay(have, effect.Need) || !canDrain(have, effect.Drain) {
			ended = ended || effect.Else == End
			continue
		}
		for name, n := range effect.Cost {
			r := have[name]
			r.Have -= n
			have[name] = r
		}
		for name, number := range effect.Drain {
			r := have[name]
			r.Have -= min(r.Have, max(e.Numbers[number], 0))
			have[name] = r
		}
		do = append(do, effect.Do...)
		for name, n := range effect.Gain {
			r := have[name]
			r.Have = min(r.Have+n, r.Max)
			have[name] = r
		}
	}
	for _, r := range have {
		ended = ended || (r.WhenEmpty == End && r.Have == 0)
	}
	return do, Condition[D]{Resources: have, Effects: c.Effects}, ended
}

// canDrain reports whether every resource drain names has at least 1 left.
func canDrain(have map[string]Resource, drain map[string]string) bool {
	for name := range drain {
		if have[name].Have < 1 {
			return false
		}
	}
	return true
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
