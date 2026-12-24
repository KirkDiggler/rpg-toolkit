// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// Held is the statuses one creature holds, oldest first. Every method
// returns a new Held and leaves its receiver alone.
type Held[D any] []Status[D]

// onceMark and keptMark are the keys of a status's marks, by the name of
// the effect or ending that stores them.
func onceMark(effect string) string { return "once " + effect }
func keptMark(ending string) string { return "kept " + ending }

// fire fires e at everything held. For each status, in order, it returns
// what the status does, its pool and marks afterwards, and why it ended
// (empty if it did not), and what every effect on e's subject said. An
// effect with a From works on that status's pool; if no status of that name
// is held, the effect does nothing.
func (h Held[D]) fire(e Event) (dos [][]D, left []pools.Pool, marks []map[string]bool, ended []Value, said []Answer[D]) {
	dos, left, ended = make([][]D, len(h)), make([]pools.Pool, len(h)), make([]Value, len(h))
	marks = make([]map[string]bool, len(h))
	for i, c := range h {
		left[i] = c.Resources
		marks[i] = maps.Clone(c.Marks)
		if marks[i] == nil {
			marks[i] = map[string]bool{}
		}
	}
	for i, c := range h {
		for _, effect := range c.Effects {
			once := onceMark(effect.Name)
			if effect.OncePer == e.Subject {
				delete(marks[i], once)
			}
			if !slices.Contains(effect.On, e.Subject) {
				continue
			}
			say := func(state State, why string) {
				said = append(said, Answer[D]{Status: c.Name, Effect: effect.Name, State: state, Why: why, Do: effect.Do})
			}
			if c.Again == Overlap && slices.ContainsFunc(h[:i], func(o Status[D]) bool { return o.Name == c.Name }) {
				say(DoesNotApply, fmt.Sprintf("an earlier %s already counts", c.Name))
				continue
			}
			if effect.OncePer != "" && marks[i][once] {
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
			next, err := left[at].Apply(effect.Change, e.Numbers)
			if err != nil {
				say(DoesNotApply, err.Error()) // short, or the other status lacks the resource
				continue
			}
			left[at] = next
			say(Applies, "")
			dos[i] = append(dos[i], effect.Do...)
			if effect.OncePer != "" {
				marks[i][once] = true
			}
		}
	}
	for i, c := range h {
		for _, name := range c.EndsWhenEmpty {
			if left[i][name].Have == 0 {
				ended[i] = Emptied
			}
		}
		for _, ending := range c.Ends {
			kept := keptMark(ending.Name)
			if slices.Contains(ending.Unless, e.Subject) {
				marks[i][kept] = true
			}
			arrived := withLevels(e, c.Resources)
			if !slices.Contains(ending.On, e.Subject) ||
				(len(ending.When) > 0 && !slices.ContainsFunc(ending.When, func(w When) bool { return w.covers(arrived) })) {
				continue
			}
			if len(ending.Unless) > 0 && marks[i][kept] {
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
	return dos, left, marks, ended, said
}

// Ask is what every effect of h on e's subject would say to e, in order,
// and changes nothing: h, its pools and its marks are left as they were.
// It is the same walk Hear makes, so asking and doing cannot disagree. A
// fact the caller does not know is left out of e's facts, and an effect
// whose When needs it answers Depends, naming the fact.
func (h Held[D]) Ask(e Event) []Answer[D] {
	_, _, _, _, said := h.fire(e)
	return said
}

// Fire fires e at every status held. It returns everything they do, and
// what is held afterwards: each status with its resources and marks as
// they are now, without the ones that ended. Hear also says which ended.
func (h Held[D]) Fire(e Event) ([]D, Held[D]) {
	do, after, _ := h.Hear(e)
	return do, after
}

// Hear fires e at every status held, in order. It returns everything they
// do (including what an ending status does on Ends), what is held
// afterwards without the ones that ended, and a Gone for each that ended,
// with why. An effect that Depends on a missing fact is skipped, never
// fired; Ask reports it. h is left alone.
func (h Held[D]) Hear(e Event) ([]D, Held[D], []Gone) {
	dos, left, marks, ended, _ := h.fire(e)
	var do []D
	var gone []Gone
	after := make(Held[D], 0, len(h))
	for i, c := range h {
		do = append(do, dos[i]...)
		if ended[i] == "" {
			after = append(after, c.with(left[i], marks[i]))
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
// what is held afterwards. It fails, returning h unchanged, when a status
// named is not held, and with a wrapped *pools.Short when a resource has
// too little. When several statuses share a name, the first held pays.
func (h Held[D]) Pay(cost Cost) (Held[D], error) {
	after := slices.Clone(h)
	for _, name := range slices.Sorted(maps.Keys(cost)) {
		at := slices.IndexFunc(after, func(c Status[D]) bool { return c.Name == name })
		if at < 0 {
			return h, fmt.Errorf("%q is not held", name)
		}
		drain := map[string]pools.Amount{}
		for resource, n := range cost[name] {
			drain[resource] = pools.Amount{N: n}
		}
		pool, err := after[at].Resources.Apply(pools.Change{Drain: drain}, nil)
		if err != nil {
			return h, fmt.Errorf("%s: %w", name, err)
		}
		after[at] = after[at].with(pool, after[at].Marks)
	}
	return after, nil
}

// Give returns h with given added, and what the statuses it replaced did as
// they ended. Take also says which it replaced. h is left alone.
func (h Held[D]) Give(given Status[D]) ([]D, Held[D]) {
	last, after, _ := h.Take(given)
	return last, after
}

// Take returns h with given added, by given's Again. With Replace, any
// status of its name already held ends with the reason Replaced first: Take
// returns what those did on Ends and a Gone for each. With Ignore, if one of
// its name is held, nothing changes and nothing fires: Take returns h
// itself. With Stack or Overlap, given is added after what is held. A
// status that has not passed Check, with no Again, is added as with Stack.
// h is left alone.
func (h Held[D]) Take(given Status[D]) ([]D, Held[D], []Gone) {
	held := func(s Status[D]) bool { return s.Name == given.Name }
	switch given.Again {
	case Ignore:
		if slices.ContainsFunc(h, held) {
			return nil, h, nil
		}
	case Replace:
		last, after, gone := h.Leave(held, Replaced)
		return last, append(after, given), gone
	}
	return nil, append(slices.Clip(h), given), nil
}

// End returns h without the statuses that match, and what they did as they
// ended, with the reason Ended. h is left alone.
func (h Held[D]) End(match func(Status[D]) bool) ([]D, Held[D]) {
	do, after, _ := h.Leave(match, Ended)
	return do, after
}

// Leave returns h without the statuses that match, what they did on Ends
// with why as the Reason, and a Gone for each, in order. h is left alone.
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
