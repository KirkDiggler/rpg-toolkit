// Package resources is a leaf: named counts, and one way to ask of them and
// change them.
//
// Mission: keep counts that are drained and filled, and nothing else.
// Goals: one Change says what moves; applying it returns a new Pool and
// changes nothing; draining an exact number that is not there says so with a
// typed error, and the caller decides what that means; an amount is a number, all of it,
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

// Amount is how much to drain or fill: exactly N, or all of it, or up to the
// number the caller supplies under the name From. Draining exactly N from a
// resource with less is the one thing that can fail. Written as data it is a number,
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

// Change is one thing asked of a pool: each Drain is taken and each Fill
// added.
type Change struct {
	Drain map[string]Amount // taken, down to 0
	Fill  map[string]Amount // added, up to Max
}

// Short is the error for draining an exact number from a resource that has
// less.
type Short struct {
	Name string
	Want int
	Have int
}

// Error says what was short.
func (s *Short) Error() string {
	return fmt.Sprintf("%q has %d, and %d was wanted", s.Name, s.Have, s.Want)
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
// drains first, then what it fills.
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
				return fmt.Errorf("%s %q, which is not a declared resource", use.verb, name)
			}
		}
	}
	return nil
}

// Apply applies c and returns a new pool, drained and filled. Draining all,
// or a named number, takes what is there, down to 0. Draining an exact
// number from a resource with less takes nothing: Apply returns p and a
// *Short, and the caller decides what that means. numbers are
// what an Amount's From names. p is left alone.
func (p Pool) Apply(c Change, numbers map[string]int) (Pool, error) {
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
