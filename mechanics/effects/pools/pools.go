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
type Resource struct {
	Max  int
	Have int
	From string
}

// Pool is resources by name. A Pool is a value to Apply: Apply returns a new
// one and leaves the old alone.
type Pool map[string]Resource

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
// outside 0 to its Max, or that sets From and also a non-zero Max or Have. A
// resource sized by From is not range checked: its size is not known until
// the giving. It returns nil when every resource is sound.
func (p Pool) Check() error {
	for _, name := range slices.Sorted(maps.Keys(p)) {
		r := p[name]
		if r.From != "" {
			if r.Max != 0 || r.Have != 0 {
				return fmt.Errorf("resource %q is sized by %q and also sets max %d and have %d; write one or the other", name, r.From, r.Max, r.Have)
			}
			continue
		}
		if r.Have < 0 || r.Have > r.Max {
			return fmt.Errorf("resource %q starts at %d, outside 0 to %d", name, r.Have, r.Max)
		}
	}
	return nil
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
// numbers are what an Amount's From names; a name missing from numbers is
// 0. p is left alone; a nil p is a pool with nothing in it.
func (p Pool) Apply(c Change, numbers map[string]int) (Pool, error) {
	if err := p.Declares(c); err != nil {
		return p, err
	}
	after := maps.Clone(p)
	for _, name := range slices.Sorted(maps.Keys(c.Drain)) {
		r := after[name]
		want := c.Drain[name].upTo(r.Have, numbers)
		if exact := c.Drain[name].N; exact > r.Have {
			return p, &Short{Name: name, Want: exact, Have: r.Have}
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
