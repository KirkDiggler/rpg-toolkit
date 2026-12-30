// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pools

import (
	"fmt"
	"maps"
	"slices"
)

// Resource is a count that never goes below 0 or above Max. Have is what is
// left now.
//
// From, when set, names a number the giving supplies: Max and Have are that
// number. The leaf carries From and never reads it. The layer that gives a
// status resolves it, filling Max and Have and clearing From, before the
// status is held; a held status never has From set, and package effects
// refuses to hold one that does (Pool.Unresolved).
//
// Refills are the resource's refill lines: each fills it when the pool is
// told its event was raised (Pool.Raised). A resource with none never
// refills by an event.
type Resource struct {
	Max     int
	Have    int
	From    string
	Refills []Refill
}

// Refill is one refill line: when the event named On is raised, fill by
// Fill, up to Max. An event is only a name here; the package does not know
// what any event means, and one event never stands for another.
type Refill struct {
	On   string
	Fill Amount
}

// Pool is resources by name. A Pool is a value to Apply and Raise: Apply and
// Raised return a new one and leave the old alone.
type Pool map[string]Resource

// clone is p with each resource's Refills copied, so the copy shares no
// slice with p. A nil p clones to nil.
func (p Pool) clone() Pool {
	c := maps.Clone(p)
	for name, r := range c {
		r.Refills = slices.Clone(r.Refills)
		c[name] = r
	}
	return c
}

// Amount is how much to drain or fill: exactly N, or all of it, or up to the
// number the caller supplies under the name From. Draining exactly N from a
// resource with less, and draining or filling a resource the pool does not
// hold, are the things that can fail. How an amount is written as data is
// the rulebook's business; the leaf holds Go values.
type Amount struct {
	N    int
	All  bool
	From string
}

// asked is the amount as a number, where all of it is all.
func (a Amount) asked(all int, numbers map[string]int) int {
	switch {
	case a.All:
		return all
	case a.From != "":
		return max(0, numbers[a.From])
	}
	return max(0, a.N)
}

// upTo is the amount as a number no larger than limit.
func (a Amount) upTo(limit int, numbers map[string]int) int {
	return min(a.asked(limit, numbers), limit)
}

// Change is one thing asked of a pool: each Drain is taken, down to 0, and
// each Fill added, up to Max, by resource name.
type Change struct {
	Drain map[string]Amount
	Fill  map[string]Amount
}

// Short is the error for draining an exact number from a resource that has
// less: Name had Have and Want was asked. Use errors.As to find it.
type Short struct {
	Name string
	Want int
	Have int
}

// Error says which resource was short, what it had and what was wanted.
func (s *Short) Error() string {
	return fmt.Sprintf("%q has %d, and %d was wanted", s.Name, s.Have, s.Want)
}

// Undeclared is the error for a Change that drains or fills a resource the
// pool does not hold: Verb is "drains" or "fills". Use errors.As to find it.
type Undeclared struct {
	Verb string
	Name string
}

// Error says what was asked of which resource the pool does not hold.
func (u *Undeclared) Error() string {
	return fmt.Sprintf("%s %q, which is not a declared resource", u.Verb, u.Name)
}

// Check reports the first resource, by name in sorted order, that starts
// outside 0 to its Max, that sets From and also a non-zero Max or Have, or
// that carries a bad refill line: one that names no event, one whose amount
// sets more than one of N, All and From or sets a negative N, or a second
// line on the same event. A resource sized by From is not range checked: its
// size is not known until the giving. It returns nil when every resource is
// sound.
func (p Pool) Check() error {
	for _, name := range slices.Sorted(maps.Keys(p)) {
		r := p[name]
		if r.From != "" {
			if r.Max != 0 || r.Have != 0 {
				return fmt.Errorf("resource %q is sized by %q and also sets max %d and have %d; write one or the other", name, r.From, r.Max, r.Have)
			}
		} else if r.Have < 0 || r.Have > r.Max {
			return fmt.Errorf("resource %q starts at %d, outside 0 to %d", name, r.Have, r.Max)
		}
		if err := checkRefills(name, r.Refills); err != nil {
			return err
		}
	}
	return nil
}

// checkRefills reports the first bad line of the resource name, in the order
// the lines are written.
func checkRefills(name string, lines []Refill) error {
	seen := map[string]bool{}
	for _, line := range lines {
		switch {
		case line.On == "":
			return fmt.Errorf("resource %q has a refill line that names no event", name)
		case line.Fill.sets() > 1:
			return fmt.Errorf("resource %q refills on %q by an amount that sets more than one of n, all and from", name, line.On)
		case line.Fill.N < 0:
			return fmt.Errorf("resource %q refills on %q by %d, a negative number", name, line.On, line.Fill.N)
		case seen[line.On]:
			return fmt.Errorf("resource %q has two refill lines on %q", name, line.On)
		}
		seen[line.On] = true
	}
	return nil
}

// sets is how many of N, All and From the amount sets.
func (a Amount) sets() int {
	n := 0
	for _, set := range []bool{a.N != 0, a.All, a.From != ""} {
		if set {
			n++
		}
	}
	return n
}

// Unresolved reports the first resource, by name in sorted order, whose From
// is still set: its size was never filled from the giving. A pool about to be
// held must have none. It returns nil when every resource is resolved.
func (p Pool) Unresolved() error {
	for _, name := range slices.Sorted(maps.Keys(p)) {
		if from := p[name].From; from != "" {
			return fmt.Errorf("resource %q is still sized by %q: the giver fills its max and have before the status is held", name, from)
		}
	}
	return nil
}

// Declares reports the first name c uses that p does not hold, as an
// *Undeclared: what it drains first, then what it fills, each in sorted
// order. It returns nil when p holds every name c uses.
func (p Pool) Declares(c Change) error {
	uses := []struct {
		verb  string
		names []string
	}{
		{"drains", slices.Sorted(maps.Keys(c.Drain))},
		{"fills", slices.Sorted(maps.Keys(c.Fill))},
	}
	for _, use := range uses {
		for _, name := range use.names {
			if _, ok := p[name]; !ok {
				return &Undeclared{Verb: use.verb, Name: name}
			}
		}
	}
	return nil
}

// Apply applies c and returns a new pool, drained and filled. Draining all,
// or a named number, takes what is there, down to 0. Draining an exact
// number from a resource with less takes nothing: Apply returns p unchanged
// and a *Short, and the caller decides what that means. A Change that names
// a resource p does not hold takes nothing either: Apply returns p unchanged
// and an *Undeclared, and never adds the resource. Filling adds up to Max.
// numbers are what an Amount's From names; a name missing from numbers, or a
// negative number, is 0. p is left alone; a nil p is a pool with nothing in
// it. The pool
// returned, refused or not, is a copy whose resources' Refills are copied
// too: writing to it never writes to p.
func (p Pool) Apply(c Change, numbers map[string]int) (Pool, error) {
	if err := p.Declares(c); err != nil {
		return p.clone(), err
	}
	after := p.clone()
	for _, name := range slices.Sorted(maps.Keys(c.Drain)) {
		r := after[name]
		want := c.Drain[name].upTo(r.Have, numbers)
		if exact := c.Drain[name].N; exact > r.Have {
			return p.clone(), &Short{Name: name, Want: exact, Have: r.Have}
		}
		r.Have -= want
		after[name] = r
	}
	for name, amount := range c.Fill {
		r := after[name]
		r.Have += amount.upTo(r.Max-r.Have, numbers)
		after[name] = r
	}
	return after, nil
}

// Raised is the pool told that the event named event was raised: a new pool
// in which each resource with a refill line on event is filled by that
// line's amount, up to Max, as Apply fills. A resource with no line on event
// is unchanged, so an event no resource listens for returns a pool equal to
// p. A resource still sized by From has Max 0, so it fills nothing and keeps
// its From. The pool keeps no subscription: it listens only by being told.
// numbers are what an Amount's From names; a name missing from numbers, or a
// negative number, is 0. p is left alone; the pool returned is a copy whose resources' Refills are
// copied too, and a nil p returns nil. Check refuses two lines on one event;
// on a pool Check would refuse, the first such line is the one that fills.
func (p Pool) Raised(event string, numbers map[string]int) Pool {
	after := p.clone()
	for name, r := range after {
		for _, line := range r.Refills {
			if line.On == event {
				r.Have += line.Fill.upTo(r.Max-r.Have, numbers)
				after[name] = r
				break
			}
		}
	}
	return after
}
