// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// Subject is what fired, from the holder's side: "attack" when the holder
// attacks, "attacked" when the holder is attacked. The rulebook names them;
// the leaf names only Ends and Taken.
type Subject string

// Ends is one of the two subjects the leaf names: it fires at a status as that
// status ends, with the fact Reason saying why, so the status can do
// something on its way out.
const Ends Subject = "ends"

// Taken is the subject a status hears, alone, as Take gives it: what its
// effects on Taken do is returned by Take. The event carries no facts.
const Taken Subject = "taken"

// Facet is the name of one fact an event carries, such as "ability" or
// "reach". A When also reads a status's own resources by name as facets.
type Facet string

// Value is what a facet holds, such as "str" or "melee".
type Value string

// Facts are one value for each facet that applies to an event. A facet left
// out is unknown, not empty: a When that reads it Depends.
type Facts map[Facet]Value

// Event is what fired: its subject, its facts, and any numbers it carries,
// such as how much damage was taken, which an Amount's From reads.
type Event struct {
	Subject Subject
	Facts   Facts
	Numbers map[string]int
	// counts is how much there is of each of the status's own resources,
	// which the walk adds for a when to read.
	counts map[Facet]int
}

// When is the facts an effect accepts: for each facet it names, the values it
// accepts. A facet it leaves out accepts any value; a facet named with no
// values accepts none. An effect's list of Whens are alternatives: any one
// is enough.
type When map[Facet][]Value

// Empty and Some are two of the values a When can ask of one of the
// status's own resources, by the resource's name: "empty" is nothing left,
// "some" is more than nothing. A When can also ask an exact count ("3") or
// at least a count ("3+").
const (
	Empty Value = "empty"
	Some  Value = "some"
)

// Covers reports whether facts have, for every facet w names, one of the
// values w accepts. A facet missing from facts is not covered. It reads only
// facts, never a status's resource counts.
func (w When) Covers(facts Facts) bool {
	for f, vs := range w {
		if !slices.Contains(vs, facts[f]) {
			return false
		}
	}
	return true
}

// State is the answer to "would this effect apply?".
type State string

// The three answers an effect gives to an event. Depends means a fact that
// would decide it is missing from the event: nobody said.
const (
	// Applies means the effect is on the event, a When covers it, and its
	// pool can pay.
	Applies State = "applies"
	// DoesNotApply means a fact or count refused it, it was already done
	// since its OncePer event, an older overlapping status answers instead,
	// its From status is not held, or its pool is short.
	DoesNotApply State = "does not apply"
	// Depends means a fact a When names is missing from the event and no
	// alternative applies. The effect is never fired on a Depends.
	Depends State = "depends"
)

// judge is whether w accepts e, and why not if it does not. A facet with a
// count is met by "some" when the count is above nothing, by "empty" when
// it is nothing, by the count itself written as a number ("3"), and by "3+"
// when the count is at least that. One facet that is refused makes it
// DoesNotApply whatever is unknown. When w applies, the reason carries what
// it met: each facet it names with the value the event had, a count
// written as a number.
func (w When) judge(e Event) (State, reason) {
	state, why := Applies, reason{}
	var met Facts // made on the first facet met, so a refusal allocates none
	meet := func(f Facet, v Value) {
		if met == nil {
			met = make(Facts, len(w))
		}
		met[f] = v
	}
	for _, f := range slices.Sorted(maps.Keys(w)) {
		vs := w[f]
		if n, counted := e.counts[f]; counted {
			ok := slices.ContainsFunc(vs, func(v Value) bool {
				if least, ok := strings.CutSuffix(string(v), "+"); ok {
					at, err := strconv.Atoi(least)
					return err == nil && n >= at
				}
				return v == Value(strconv.Itoa(n)) || (v == Some && n > 0) || (v == Empty && n == 0)
			})
			if !ok {
				return DoesNotApply, reason{why: fmt.Sprintf("%s is %d, not %s", f, n, wanted(vs)), facet: f, got: Value(strconv.Itoa(n))}
			}
			meet(f, Value(strconv.Itoa(n)))
			continue
		}
		switch got, has := e.Facts[f]; {
		case !has:
			state, why = Depends, reason{why: fmt.Sprintf("%s is missing", f), facet: f}
		case !slices.Contains(vs, got):
			return DoesNotApply, reason{why: fmt.Sprintf("%s is %q, not %s", f, got, wanted(vs)), facet: f, got: got}
		default:
			meet(f, got)
		}
	}
	if state == Applies {
		why.met = met
	}
	return state, why
}

// reason is why an effect does not apply: the words, and the facet they are
// about with the value the event had, when a fact or count decided it.
type reason struct {
	why     string
	facet   Facet
	got     Value
	because Cause
	// met is what the matching alternative met, and alternative is its
	// index plus one; zero when no alternative matched or there are none.
	met         Facts
	alternative int
}

// Cause tags a Why that no When decided, so a rulebook can give it words
// without reading the leaf's sentence. It is empty when the effect applies
// and when a When decided (then Answer.Facet says what about).
type Cause string

// The causes no When decides, one per place the walk refuses an effect.
const (
	// CauseOverlap means an older status of the same name with Again
	// Overlap is held, and only the oldest answers.
	CauseOverlap Cause = "overlap"
	// CauseOncePer means the effect has already done its things since the
	// last of its OncePer events.
	CauseOncePer Cause = "once_per"
	// CauseFromNotHeld means the effect's From names a status the holder
	// does not hold.
	CauseFromNotHeld Cause = "from_not_held"
	// CauseShort means the pool it drains is short: an exact drain asks for
	// more than a resource has (pools.Short), including a resource the From
	// status does not declare, which has nothing.
	CauseShort Cause = "short"
)

// wanted is vs as words: "melee", or "str or dex".
func wanted(vs []Value) string {
	words := make([]string, len(vs))
	for i, v := range vs {
		words[i] = string(v)
	}
	return strings.Join(words, " or ")
}

// covers reports whether w accepts e for certain.
func (w When) covers(e Event) bool {
	state, _ := w.judge(e)
	return state == Applies
}

// judge is whether any of whens accepts e: Applies if one does, Depends if
// none does but one might, and otherwise the first one's reason. None at
// all always applies. When one applies, the first that does is the one
// reported: its index and what it met.
func judge(whens []When, e Event) (State, reason) {
	if len(whens) == 0 {
		return Applies, reason{}
	}
	state, why := DoesNotApply, reason{}
	for n, w := range whens {
		s, y := w.judge(e)
		switch {
		case s == Applies:
			return Applies, reason{met: y.met, alternative: n + 1}
		case s == Depends && state != Depends, n == 0:
			state, why = s, y
		}
	}
	return state, why
}

// withLevels is e with a count for each resource in pool, by its name: how
// much of it there is. An event's own fact of the same name gives way.
func withLevels(e Event, pool pools.Pool) Event {
	if len(pool) == 0 {
		return e
	}
	counts := maps.Clone(e.counts)
	if counts == nil {
		counts = map[Facet]int{}
	}
	for name, r := range pool {
		counts[Facet(name)] = r.Have
	}
	e.counts = counts
	return e
}
