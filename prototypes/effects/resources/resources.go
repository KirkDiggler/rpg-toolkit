// Package resources is a leaf: named counts, and one way to ask of them and
// change them.
//
// Mission: keep counts that are required, drained and filled, and nothing
// else.
// Goals: one Change says what is required and what moves; applying it
// returns a new Pool and changes nothing; an amount is a number, all of it,
// or a number the caller supplies by name.
// Anti-goals: no events, no rules, no idea of why a count moves or of what
// follows when one is empty.
package resources

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// Resource is a count that never goes below 0 or above Max.
type Resource struct {
	Max  int
	Have int // what is left now
}

// Pool is resources by name.
type Pool map[string]Resource

// Amount is how much to drain or fill: N, or all of it, or the number the
// caller supplies under the name From. Written as data it is a number,
// "all", or any other word, which is taken as From.
type Amount struct {
	N    int
	All  bool
	From string
}

// UnmarshalJSON reads a number, "all", or a name. It fails on anything else.
func (a *Amount) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &a.N); err == nil {
		return nil
	}
	var word string
	if err := json.Unmarshal(data, &word); err != nil {
		return fmt.Errorf("an amount is a number, \"all\" or a name, not %s", data)
	}
	a.All, a.From = word == "all", ""
	if !a.All {
		a.From = word
	}
	return nil
}

// upTo is the amount as a number no larger than limit and no smaller than 0.
func (a Amount) upTo(limit int, numbers map[string]int) int {
	n := a.N
	switch {
	case a.All:
		n = limit
	case a.From != "":
		n = numbers[a.From]
	}
	return max(0, min(n, limit))
}

// Change is one thing asked of a pool: every Require must be there, then
// each Drain is taken and each Fill added.
type Change struct {
	Require map[string]int    // must have at least this much; not spent
	Drain   map[string]Amount // taken, down to 0
	Fill    map[string]Amount // added, up to Max
}

// Check reports the first resource that starts outside 0 to its Max.
func (p Pool) Check() error {
	for _, name := range slices.Sorted(maps.Keys(p)) {
		if r := p[name]; r.Have < 0 || r.Have > r.Max {
			return fmt.Errorf("resource %q starts at %d, outside 0 to %d", name, r.Have, r.Max)
		}
	}
	return nil
}

// Declares reports the first name c uses that p does not hold: what it
// requires first, then what it drains, then what it fills.
func (p Pool) Declares(c Change) error {
	uses := []struct {
		verb  string
		names []string
	}{
		{"requires", slices.Sorted(maps.Keys(c.Require))},
		{"drains", slices.Sorted(maps.Keys(c.Drain))},
		{"fills", slices.Sorted(maps.Keys(c.Fill))},
	}
	for _, use := range uses {
		for _, name := range use.names {
			if _, ok := p[name]; !ok {
				return fmt.Errorf("%s %q, which is not a declared resource", use.verb, name)
			}
		}
	}
	return nil
}

// Apply applies c. If something c requires is not there it returns p and
// false. Otherwise it returns a new pool, drained and filled, and true.
// numbers are what an Amount's From names. p is left alone.
func (p Pool) Apply(c Change, numbers map[string]int) (Pool, bool) {
	for name, n := range c.Require {
		if p[name].Have < n {
			return p, false
		}
	}
	after := maps.Clone(p)
	for name, amount := range c.Drain {
		r := after[name]
		r.Have -= amount.upTo(r.Have, numbers)
		after[name] = r
	}
	for name, amount := range c.Fill {
		r := after[name]
		r.Have += amount.upTo(r.Max-r.Have, numbers)
		after[name] = r
	}
	return after, true
}
