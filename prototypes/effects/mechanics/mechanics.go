// Package mechanics is the leaf: on something, when it applies, do something. A status is a pool of resources and a
// list of effects that say exactly that, as data. The counting is the
// resources package's; this one only decides when to ask it.
//
// Mission: let a rulebook write its statuses as effects, without code.
// Goals: one effect shape (on, when, drain, fill, do), and an effect
// is the only thing that listens; firing an
// event returns values and changes nothing.
// Anti-goals: no rulebook words, no idea of what an effect does, no rolling, no
// bus, no saving.
package mechanics

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resources"
)

// Subject is what fired, from the holder's side: "attack" when the holder
// attacks, "attacked" when the holder is attacked. The rulebook names them.
type Subject string

// Ends is the one subject the leaf names: it fires at a status as that
// status ends, so the status can do something on its way out.
const Ends Subject = "ends"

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
	// counts is how much there is of each of the status's own resources,
	// which Fire adds for a when to read.
	counts map[Facet]int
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

// State is the answer to "would this effect apply?".
type State string

// The three answers. Depends means a fact that would decide it is missing
// from the event: nobody said.
const (
	Applies      State = "applies"
	DoesNotApply State = "does not apply"
	Depends      State = "depends"
)

// judge is whether w accepts e, and why not if it does not. A facet with a
// count is met by "some" when the count is above nothing, by "empty" when
// it is nothing, by the count itself written as a number ("3"), and by "3+"
// when the count is at least that. One facet that is refused makes it
// DoesNotApply whatever is unknown.
func (w When) judge(e Event) (State, string) {
	state, why := Applies, ""
	for _, f := range slices.Sorted(maps.Keys(w)) {
		vs := w[f]
		if n, counted := e.counts[f]; counted {
			met := slices.ContainsFunc(vs, func(v Value) bool {
				if least, ok := strings.CutSuffix(string(v), "+"); ok {
					at, err := strconv.Atoi(least)
					return err == nil && n >= at
				}
				return v == Value(strconv.Itoa(n)) || (v == Some && n > 0) || (v == Empty && n == 0)
			})
			if !met {
				return DoesNotApply, fmt.Sprintf("%s is %d, not %s", f, n, wanted(vs))
			}
			continue
		}
		switch got, has := e.Facts[f]; {
		case !has:
			state, why = Depends, fmt.Sprintf("%s is missing", f)
		case !slices.Contains(vs, got):
			return DoesNotApply, fmt.Sprintf("%s is %q, not %s", f, got, wanted(vs))
		}
	}
	return state, why
}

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
// all always applies.
func judge(whens []When, e Event) (State, string) {
	if len(whens) == 0 {
		return Applies, ""
	}
	state, why := DoesNotApply, ""
	for n, w := range whens {
		s, y := w.judge(e)
		switch {
		case s == Applies:
			return Applies, ""
		case s == Depends && state != Depends, n == 0:
			state, why = s, y
		}
	}
	return state, why
}

// Answer is what one effect says to an event: whether it applies, why not
// if it does not, and what it does or would do.
type Answer[D any] struct {
	Status string
	Effect int
	State  State
	Why    string
	Do     []D
}

// Effect says: on these events, when these facts hold, drain and fill these
// resources and do these things. If a resource it drains is short it does
// nothing. D is
// whatever the rulebook's effects do; the leaf never looks inside one.
type Effect[D any] struct {
	On   []Subject // the events it listens for; any one
	When []When    // alternatives; any one is enough, and none means always
	// From names another status the holder has. The effect then drains,
	// fills and reads that status's pool, not its own. Empty means its own.
	From             string
	resources.Change     // what it drains and fills
	Do               []D // what it does
	// OncePer names an event. The effect then does its things at most once
	// between one of those events and the next: once per turn is OncePer
	// "turn_start". Empty means every time.
	OncePer Subject
}

// Ending is one way a status ends by itself: on one of these events, when
// these facts hold. With Unless, it ends only if none of those events was
// heard since the last time this ending came up: "at the end of your turn,
// unless you attacked or were damaged since your last one".
type Ending struct {
	On     []Subject
	When   []When
	Unless []Subject
}

// applies reports whether r is on e and one of its whens covers e's facts.
func (r Effect[D]) applies(e Event) bool {
	state, _ := judge(r.When, e)
	return slices.Contains(r.On, e.Subject) && state == Applies
}

// Status is a pool of resources and the effects that use it. It ends when
// a resource named in EndsWhenEmpty is
// empty.
type Status[D any] struct {
	// Name is what the status is called. Give reads it to tell whether one
	// is already held.
	Name string
	// Link ties it to the other statuses given by the same thing, such as
	// one casting of a spell. The leaf carries it and never reads it.
	Link string
	// Given is what it was given with: the values that filled its holes.
	// The leaf carries it and never reads it.
	Given map[string]any
	// Again is what happens when it is given to someone who holds one of
	// its name.
	Again         Again
	Resources     resources.Pool
	EndsWhenEmpty []string
	// Ends are the ways it ends by itself, any one of them.
	Ends    []Ending
	Effects []Effect[D]
	// Marks is what it remembers between events: which once-per effects
	// have been used, and which endings have been put off. Fire keeps it.
	Marks map[string]bool
}

// Check reports the first thing wrong with c: a resource that starts
// outside 0 to its Max, an EndsWhenEmpty that names no resource or one that
// starts empty, an unknown again, or an effect that names a resource c does
// not declare. A status read from data is checked once, when it is loaded.
func (c Status[D]) Check() error {
	if err := c.Resources.Check(); err != nil {
		return err
	}
	for _, name := range c.EndsWhenEmpty {
		r, ok := c.Resources[name]
		if !ok {
			return fmt.Errorf("ends when %q is empty, which is not a declared resource", name)
		}
		if r.Have == 0 {
			return fmt.Errorf("ends when %q is empty, and it starts empty", name)
		}
	}
	if c.Again != Replace && c.Again != Stack && c.Again != Overlap {
		return fmt.Errorf("unknown again %q", c.Again)
	}
	for i, effect := range c.Effects {
		if effect.From != "" {
			continue // the other status is not known until both are held
		}
		if err := c.Resources.Declares(effect.Change); err != nil {
			return fmt.Errorf("effect %d %w", i, err)
		}
	}
	return nil
}

// Fire fires e at c. An effect's when reads e's facts and, by name, whether
// each of c's resources was empty or had some when e arrived: what an
// earlier effect spends does not change what a later one sees, so the order
// effects are written in does not decide which of them apply. Each effect
// that applies asks the pool for its change,
// in effect order, each from what the ones before it left. If the pool
// is short the effect does nothing;
// otherwise the pool is drained and filled and the effect does its things.
// If the status ends, its effects on Ends do their things last. It returns
// what was done, the status with its pool afterwards, and whether it ended.
// c is left alone.
func (c Status[D]) Fire(e Event) (do []D, after Status[D], ended bool) {
	dos, pools, marks, over, _ := Held[D]{c}.fire(e)
	return dos[0], c.with(pools[0], marks[0]), over[0] != ""
}

// with is c with pool as its resources and marks as what it remembers.
func (c Status[D]) with(pool resources.Pool, marks map[string]bool) Status[D] {
	c.Resources, c.Marks = pool, marks
	return c
}

// fire fires e at everything held. For each status, in order, it returns
// what the status does, its pool afterwards, and whether it ended. An
// effect with a From works on that status's pool; if no status of that name
// is held, the effect does nothing.
func (h Held[D]) fire(e Event) (dos [][]D, pools []resources.Pool, marks []map[string]bool, ended []Value, said []Answer[D]) {
	dos, pools, ended = make([][]D, len(h)), make([]resources.Pool, len(h)), make([]Value, len(h))
	marks = make([]map[string]bool, len(h))
	for i, c := range h {
		pools[i] = c.Resources
		marks[i] = maps.Clone(c.Marks)
		if marks[i] == nil {
			marks[i] = map[string]bool{}
		}
	}
	for i, c := range h {
		for n, effect := range c.Effects {
			once := fmt.Sprintf("once %d", n)
			if effect.OncePer == e.Subject {
				delete(marks[i], once)
			}
			if !slices.Contains(effect.On, e.Subject) {
				continue
			}
			say := func(state State, why string) {
				said = append(said, Answer[D]{Status: c.Name, Effect: n, State: state, Why: why, Do: effect.Do})
			}
			if c.Again == Overlap && slices.ContainsFunc(h[:i], func(o Status[D]) bool { return o.Name == c.Name }) {
				say(DoesNotApply, fmt.Sprintf("an earlier %s already counts", c.Name))
				continue
			}
			if marks[i][once] {
				say(DoesNotApply, fmt.Sprintf("already done since the last %s", effect.OncePer))
				continue
			}
			at := i
			if effect.From != "" {
				at = slices.IndexFunc(h, func(other Status[D]) bool { return other.Name == effect.From })
				if at < 0 {
					say(DoesNotApply, fmt.Sprintf("%q is not held", effect.From))
					continue
				}
			}
			arrived := withLevels(e, c.Resources)
			if at != i {
				arrived = withLevels(arrived, h[at].Resources)
			}
			if state, why := judge(effect.When, arrived); state != Applies {
				say(state, why)
				continue
			}
			next, err := pools[at].Apply(effect.Change, e.Numbers)
			if err != nil {
				say(DoesNotApply, err.Error()) // short, or the other status lacks the resource
				continue
			}
			pools[at] = next
			say(Applies, "")
			dos[i] = append(dos[i], effect.Do...)
			if effect.OncePer != "" {
				marks[i][once] = true
			}
		}
	}
	for i, c := range h {
		for _, name := range c.EndsWhenEmpty {
			if pools[i][name].Have == 0 {
				ended[i] = Emptied
			}
		}
		for n, ending := range c.Ends {
			kept := fmt.Sprintf("kept %d", n)
			if slices.Contains(ending.Unless, e.Subject) {
				marks[i][kept] = true
			}
			arrived := withLevels(e, c.Resources)
			if !slices.Contains(ending.On, e.Subject) ||
				(len(ending.When) > 0 && !slices.ContainsFunc(ending.When, func(w When) bool { return w.covers(arrived) })) {
				continue
			}
			if marks[i][kept] {
				delete(marks[i], kept) // put off this once; next time it is asked again
				continue
			}
			ended[i] = ByRule
		}
		if ended[i] != "" {
			dos[i] = append(dos[i], c.last(ended[i])...)
		}
		if len(marks[i]) == 0 {
			marks[i] = nil
		}
	}
	return dos, pools, marks, ended, said
}

// Ask is what every effect of h on e's subject would say to e, in order,
// and changes nothing. It is the same walk Fire makes, so asking and doing
// cannot disagree. A fact the caller does not know is left out of e's facts.
func (h Held[D]) Ask(e Event) []Answer[D] {
	_, _, _, _, said := h.fire(e)
	return said
}

// Empty and Some are two of the values a when can ask of one of the
// status's own resources, by the resource's name. The third is how much
// there is, as a number.
const (
	Empty Value = "empty"
	Some  Value = "some"
)

// withLevels is e with a count for each resource in pool, by its name: how
// much of it there is. An event's own fact of the same name gives way.
func withLevels(e Event, pool resources.Pool) Event {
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

// last is what c does as it ends: the dos of its effects on Ends. Nothing
// is drained or filled; the status is going.
func (c Status[D]) last(why Value) []D {
	var do []D
	for _, effect := range c.Effects {
		if effect.applies(Event{Subject: Ends, Facts: Facts{Reason: why}}) {
			do = append(do, effect.Do...)
		}
	}
	return do
}

// Held is the statuses one creature holds.
type Held[D any] []Status[D]

// Fire fires e at every status held. It returns everything they do, and
// what is held afterwards: each status with its resources as they are
// now, without the ones that ended.
func (h Held[D]) Fire(e Event) ([]D, Held[D]) {
	do, after, _ := h.Hear(e)
	return do, after
}

// Gone is one status that ended, and why.
type Gone struct {
	Status, Link string
	Why          Value
}

// Why a status ended. It is the fact Reason on the Ends event, so an
// effect on "ends" can tell them apart, and it is what Hear, Leave and
// Take report.
const (
	Reason   Facet = "reason"
	Emptied  Value = "emptied"  // a resource it ends without ran out
	ByRule   Value = "rule"     // one of its own endings came up
	Ended    Value = "ended"    // something else ended it
	Replaced Value = "replaced" // it was given again
)

// Hear is Fire, and also says which statuses ended and why.
func (h Held[D]) Hear(e Event) ([]D, Held[D], []Gone) {
	dos, pools, marks, ended, _ := h.fire(e)
	var do []D
	var gone []Gone
	after := make(Held[D], 0, len(h))
	for i, c := range h {
		do = append(do, dos[i]...)
		if ended[i] == "" {
			after = append(after, c.with(pools[i], marks[i]))
			continue
		}
		gone = append(gone, Gone{Status: c.Name, Link: c.Link, Why: ended[i]})
	}
	return do, after, gone
}

// Cost is what something costs its payer: for each status the payer holds,
// by name, how much of each of its resources.
type Cost map[string]map[string]int

// Pay takes cost out of what is held, all of it or none of it. It returns
// what is held afterwards. It fails, changing nothing, when a status named
// is not held, and with a *resources.Short when a resource has too little.
func (h Held[D]) Pay(cost Cost) (Held[D], error) {
	after := slices.Clone(h)
	for _, name := range slices.Sorted(maps.Keys(cost)) {
		at := slices.IndexFunc(after, func(c Status[D]) bool { return c.Name == name })
		if at < 0 {
			return h, fmt.Errorf("%q is not held", name)
		}
		drain := map[string]resources.Amount{}
		for resource, n := range cost[name] {
			drain[resource] = resources.Amount{N: n}
		}
		pool, err := after[at].Resources.Apply(resources.Change{Drain: drain}, nil)
		if err != nil {
			return h, fmt.Errorf("%s: %w", name, err)
		}
		after[at] = after[at].with(pool, after[at].Marks)
	}
	return after, nil
}

// Again is what happens when a status is given to someone who already
// holds one of its name.
type Again string

const (
	// Replace is the default: the new one takes the place of the old.
	Replace Again = ""
	// Stack keeps both.
	Stack Again = "stack"
	// Overlap holds each one given, and only the one given first does
	// anything. When that one ends, the next takes over. Each still ends
	// by its own rules. Two clerics' blessings overlap.
	Overlap Again = "overlap"
)

// Give returns h with given added. Unless given stacks, it takes the place
// of any status of its name already held, and Give returns what those did
// as they ended: being replaced is an ending. h is left alone.
func (h Held[D]) Give(given Status[D]) ([]D, Held[D]) {
	last, after, _ := h.Take(given)
	return last, after
}

// Take is Give, and also says which statuses it replaced.
func (h Held[D]) Take(given Status[D]) ([]D, Held[D], []Gone) {
	after := h
	var last []D
	var gone []Gone
	if given.Again == Replace {
		last, after, gone = h.Leave(func(held Status[D]) bool { return held.Name == given.Name }, Replaced)
	}
	return last, append(slices.Clip(after), given), gone
}

// End returns h without the statuses that match, and what they did as they
// ended. h is left alone.
func (h Held[D]) End(match func(Status[D]) bool) ([]D, Held[D]) {
	do, after, _ := h.Leave(match, Ended)
	return do, after
}

// Leave is End with the reason given, and also says which statuses ended.
func (h Held[D]) Leave(match func(Status[D]) bool, why Value) ([]D, Held[D], []Gone) {
	var do []D
	var gone []Gone
	after := make(Held[D], 0, len(h))
	for _, held := range h {
		if match(held) {
			do = append(do, held.last(why)...)
			gone = append(gone, Gone{Status: held.Name, Link: held.Link, Why: why})
			continue
		}
		after = append(after, held)
	}
	return do, after, gone
}
