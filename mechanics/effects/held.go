// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"cmp"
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

// everyone is the only of fire for an event every status hears.
const everyone = -1

// fire fires e at the status at only, or at everything held when only is
// everyone. For each status, in order, it returns what the status does, its
// pool and marks afterwards, and why it ended (empty if it did not), and
// what every effect on e's subject said. An effect with a From works on that
// status's pool; if no status of that name is held, the effect does nothing.
// A status that does not hear e can still end Emptied, when a From effect
// drains its resource empty.
func (h Held[D]) fire(e Event, only int) (dos [][]D, left []pools.Pool, marks []map[string]bool, ended []Value, said []Answer[D]) {
	dos, left, ended = make([][]D, len(h)), make([]pools.Pool, len(h)), make([]Value, len(h))
	marks = make([]map[string]bool, len(h))
	for i, c := range h {
		left[i] = c.Resources
		marks[i] = maps.Clone(c.Marks)
		if marks[i] == nil {
			marks[i] = map[string]bool{}
		}
	}
	hears := func(i int) bool { return only == everyone || i == only }
	overlapping := h.answering()
	for i, c := range h {
		if !hears(i) {
			continue
		}
		for _, effect := range c.Effects {
			once := onceMark(effect.Name)
			if slices.Contains(effect.OncePer, e.Subject) {
				delete(marks[i], once)
			}
			if !slices.Contains(effect.On, e.Subject) {
				continue
			}
			say := func(state State, r reason) {
				said = append(said, Answer[D]{Status: c.Name, Effect: effect.Name, State: state, Why: r.why, Facet: r.facet, Got: r.got, Because: r.because,
					Link: c.Link, At: i, Met: r.met, Alternative: r.alternative - 1, Do: effect.Do})
			}
			if a, held := overlapping[c.Name]; c.Again == Overlap && held && a.at != i {
				say(DoesNotApply, reason{why: overlapWhy(c.Name, a), because: CauseOverlap})
				continue
			}
			if len(effect.OncePer) > 0 && marks[i][once] {
				say(DoesNotApply, reason{why: fmt.Sprintf("already done since the last %s", words(effect.OncePer)), because: CauseOncePer})
				continue
			}
			at := i
			if effect.From != "" {
				at = slices.IndexFunc(h, func(other Status[D]) bool { return other.Name == effect.From })
				if at < 0 {
					say(DoesNotApply, reason{why: fmt.Sprintf("%q is not held", effect.From), because: CauseFromNotHeld})
					continue
				}
			}
			arrived := withLevels(e, c.Resources)
			if at != i {
				arrived = withLevels(arrived, h[at].Resources)
			}
			state, met := judge(effect.When, arrived)
			if state != Applies {
				say(state, met)
				continue
			}
			next, err := left[at].Apply(effect.Change, e.Numbers)
			if err != nil {
				say(DoesNotApply, reason{why: err.Error(), because: CauseShort}) // short, or the other status lacks the resource
				continue
			}
			left[at] = next
			say(Applies, reason{met: met.met, alternative: met.alternative})
			dos[i] = append(dos[i], effect.Do...)
			if len(effect.OncePer) > 0 {
				marks[i][once] = true
			}
		}
	}
	for i, c := range h {
		if emptied(c, left[i]) {
			ended[i] = Emptied
		}
		if hears(i) {
			why, waiting := c.endsByRule(e, marks[i])
			if why != "" {
				ended[i] = why
			}
			for _, w := range waiting {
				said = append(said, Answer[D]{Status: c.Name, Effect: w.name, Ending: true, State: Depends,
					Why: w.why, Facet: w.facet, Got: w.got, Link: c.Link, At: i, Alternative: -1})
			}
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

// overlapWhy is why a copy of an Overlap status called name does not
// answer: another copy does (an earlier one, or a more potent one when the
// copies are ranked), or none can (a.why).
func overlapWhy(name string, a overlapAnswer) string {
	switch {
	case a.why != "":
		return a.why
	case a.key != "":
		return fmt.Sprintf("a more potent %s already counts", name)
	}
	return fmt.Sprintf("an earlier %s already counts", name)
}

// waiting is an ending on e's subject whose When depends on a fact e does
// not carry: its name and why.
type waiting struct {
	name string
	reason
}

// endsByRule is why c ends on e by one of its own Ends, or empty if none
// comes up: the first ending that comes up gives its Why, or ByRule when it
// has none. It also returns each ending on e's subject whose When Depends
// on a missing fact: it neither ends nor is skipped silently. It keeps
// marks for every Unless ending: an Unless event heard puts the ending off
// once, and the mark is cleared when the ending is put off.
func (c Status[D]) endsByRule(e Event, marks map[string]bool) (Value, []waiting) {
	var ends Value
	var waits []waiting
	arrived := withLevels(e, c.Resources)
	for _, ending := range c.Ends {
		kept := keptMark(ending.Name)
		if slices.Contains(ending.Unless, e.Subject) {
			marks[kept] = true
		}
		if !slices.Contains(ending.On, e.Subject) {
			continue
		}
		state, r := judge(ending.When, arrived)
		if state == Depends {
			waits = append(waits, waiting{name: ending.Name, reason: r})
			continue
		}
		if state != Applies {
			continue
		}
		if len(ending.Unless) > 0 && marks[kept] {
			delete(marks, kept) // put off this once; next time it is asked again
			continue
		}
		if ends == "" {
			ends = cmp.Or(ending.Why, ByRule)
		}
	}
	return ends, waits
}

// graced is c with the kept mark of each of its Grace endings set, on a
// copy of its marks.
func (c Status[D]) graced() Status[D] {
	if !slices.ContainsFunc(c.Ends, func(e Ending) bool { return e.Grace }) {
		return c
	}
	marks := maps.Clone(c.Marks)
	if marks == nil {
		marks = map[string]bool{}
	}
	for _, ending := range c.Ends {
		if ending.Grace {
			marks[keptMark(ending.Name)] = true
		}
	}
	return c.with(c.Resources, marks)
}

// emptied reports whether after leaves empty a resource c ends without that
// c held some of: the drain that emptied it ends the status. A resource that
// was already empty, as one that starts empty and is filled later, does
// not end it by staying empty.
func emptied[D any](c Status[D], after pools.Pool) bool {
	for _, name := range c.EndsWhenEmpty {
		if c.Resources[name].Have > 0 && after[name].Have == 0 {
			return true
		}
	}
	return false
}

// Ask is what every effect of h on e's subject would say to e, in order,
// and changes nothing: h, its pools and its marks are left as they were.
// It is the same walk Hear makes, so asking and doing cannot disagree. A
// fact the caller does not know is left out of e's facts, and an effect
// whose When needs it answers Depends, naming the fact.
func (h Held[D]) Ask(e Event) []Answer[D] {
	said, _, _ := h.Preview(e)
	return said
}

// Preview is what hearing e would do, and changes nothing: h, its pools,
// its marks and the kept marks of its Unless endings are left as they were.
// It returns what every effect on e's subject would say (Ask), everything
// that would be done, including what an ending status would do on Ends,
// and a Gone for each status that would end, with why. It is the same walk
// Hear makes, so "Sanctuary ends if you attack" is a Preview of the attack
// with a Gone for Sanctuary. An Unless ending already put off previews as
// not ending.
func (h Held[D]) Preview(e Event) ([]Answer[D], []D, []Gone) {
	return h.preview(e, everyone)
}

// PreviewAt is Preview with only the status at index i hearing e, as for
// HearAt. An i out of range returns nothing.
func (h Held[D]) PreviewAt(i int, e Event) ([]Answer[D], []D, []Gone) {
	if i < 0 || i >= len(h) {
		return nil, nil, nil
	}
	return h.preview(e, i)
}

// preview walks e at only and keeps the answers, the dos and the Gones,
// dropping what would be held.
func (h Held[D]) preview(e Event, only int) ([]Answer[D], []D, []Gone) {
	dos, left, marks, ended, said := h.fire(e, only)
	do, _, gone := h.settle(dos, left, marks, ended)
	return said, do, gone
}

// Fire fires e at every status held. It returns everything they do, and
// what is held afterwards: each status with its resources and marks as
// they are now, without the ones that ended. It drops which ended and why:
// a caller that shows or acts on an ending uses Hear.
func (h Held[D]) Fire(e Event) ([]D, Held[D]) {
	do, after, _ := h.Hear(e)
	return do, after
}

// Hear fires e at every status held, in order. It returns everything they
// do (including what an ending status does on Ends), what is held
// afterwards without the ones that ended, and a Gone for each that ended,
// with why: a status ends Emptied when an effect's drain in this event
// leaves a resource it ends without empty, and ByRule when one of its Ends
// comes up. An effect that Depends on a missing fact is skipped, never
// fired; Ask reports it. h is left alone.
func (h Held[D]) Hear(e Event) ([]D, Held[D], []Gone) {
	dos, left, marks, ended, _ := h.fire(e, everyone)
	return h.settle(dos, left, marks, ended)
}

// HearAt is Hear with only the status at index i hearing e: its effects,
// once-per resets, endings, pools and marks. A From effect of that status
// may still reach another held status's pool, and that status ends Emptied
// if the drain empties a resource it ends without; no other status hears e.
// i is the position in h as passed. Hear, HearAt, Take, Pay, End and Leave
// can remove statuses, so a caller that kept an index across such a call
// must find the status again, matching its Name and Link (the first match).
// An i out of range returns nothing done, h unchanged and nothing gone. h
// is left alone.
func (h Held[D]) HearAt(i int, e Event) ([]D, Held[D], []Gone) {
	if i < 0 || i >= len(h) {
		return nil, h, nil
	}
	dos, left, marks, ended, _ := h.fire(e, i)
	return h.settle(dos, left, marks, ended)
}

// AskAt is Ask with only the status at index i answering: what each of its
// effects on e's subject would say, in order. It changes nothing. i is the
// position in h as passed, as for HearAt; an i out of range returns
// nothing.
func (h Held[D]) AskAt(i int, e Event) []Answer[D] {
	said, _, _ := h.PreviewAt(i, e)
	return said
}

// settle is the result of a walk as Hear returns it: everything done, in
// status order, what is still held, and a Gone for each status that ended.
func (h Held[D]) settle(dos [][]D, left []pools.Pool, marks []map[string]bool, ended []Value) ([]D, Held[D], []Gone) {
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

// Pay takes cost out of what is held, all of it or none of it. A status
// whose payment leaves a resource it ends without empty ends there, Emptied,
// the same as when an effect's drain empties it: Pay, not a later Hear,
// returns what it did on Ends and its Gone. Pay returns those, and what is
// held afterwards without the ones that ended. It fails, returning h
// unchanged and nothing done, when a status named is not held, when a cost
// is negative, with a wrapped *pools.Undeclared when a resource named is not
// the status's, and with a wrapped *pools.Short when a resource has too
// little. When several
// statuses share a name, the first held pays. Because Pay ends the status
// at the payment, a caller offering a choice paid from a resource the
// status ends on should drain it in the choice's own effect, not pay it
// here as a cost.
func (h Held[D]) Pay(cost Cost) ([]D, Held[D], []Gone, error) {
	after := slices.Clone(h)
	for _, name := range slices.Sorted(maps.Keys(cost)) {
		at := slices.IndexFunc(after, func(c Status[D]) bool { return c.Name == name })
		if at < 0 {
			return nil, h, nil, fmt.Errorf("%q is not held", name)
		}
		drain := map[string]pools.Amount{}
		for _, resource := range slices.Sorted(maps.Keys(cost[name])) {
			n := cost[name][resource]
			if n < 0 {
				return nil, h, nil, fmt.Errorf("%s: %q costs %d, and a cost is never negative", name, resource, n)
			}
			drain[resource] = pools.Amount{N: n}
		}
		pool, err := after[at].Resources.Apply(pools.Change{Drain: drain}, nil)
		if err != nil {
			return nil, h, nil, fmt.Errorf("%s: %w", name, err)
		}
		after[at] = after[at].with(pool, after[at].Marks)
	}
	var do []D
	var gone []Gone
	kept := make(Held[D], 0, len(after))
	for i, paid := range after {
		if emptied(h[i], paid.Resources) {
			do = append(do, paid.last(Emptied)...)
			gone = append(gone, Gone{Status: paid.Name, Link: paid.Link, Why: Emptied})
			continue
		}
		kept = append(kept, paid)
	}
	return do, kept, gone, nil
}

// Give returns h with given added, and what the statuses it replaced did as
// they ended and what given did on Taken; a Deepen giving to a holder
// deepens the held copy instead, as Take does. Take also says which ended.
// It fails as Take does. It drops which statuses ended and why: a caller that
// shows or acts on an ending uses Take. h is left alone.
func (h Held[D]) Give(given Status[D]) ([]D, Held[D], error) {
	last, after, _, err := h.Take(given)
	return last, after, err
}

// Take returns h with given added, by given's Again. With Replace, any
// status of its name already held ends with the reason Replaced first: Take
// returns what those did on Ends and a Gone for each. With Ignore, if one of
// its name is held, nothing changes and nothing fires: Take returns h
// itself. With Deepen, if one of its name is held, the first such copy is
// deepened as [Held.Deepens] reports: its Deepens resource fills by the
// amount, up to that resource's Max, and nothing else changes. No copy is
// added, nothing fires (not even Taken), nothing ends, and the giving's own
// Link, Given and resources are dropped; Take returns h with that one copy
// changed, or with nothing changed when it was already at Max. The
// deepened copy keeps the first giving's Link, so ending by that link ends
// the whole status, whoever deepened it, and ending by a later giving's
// link takes nothing back: each link's share of the count is not recorded.
// With none
// held, a Deepen status is added as with Stack. With Stack or Overlap,
// given is added after what is held. A status that has not passed Check,
// with no Again, is added as with Stack.
//
// Once added, given alone hears Taken, an event with no facts, as the
// newest status held: under Overlap the copy that answers
// ([Held.Outranks]) answers instead, and a From effect reaches the other statuses held. What it does
// is returned after what a replaced status did, and it may end as on any
// event, with a Gone. A Fleeting status is then gone with the reason Done:
// it is never held, so every giving of one acts, whatever its Again. An
// ending with Grace has its kept mark set before Taken, so it is put off
// the first time it comes up.
//
// Take fails, returning nothing done, h unchanged and nothing gone, when
// given has a resource whose From is still set (pools.Pool.Unresolved): the
// giver must fill its size first; when a Deepen giving finds the held
// copy without the resource it deepens; and when an Overlap giving that
// ranks its copies lacks its PotentBy value, or it or a held copy's
// cannot be compared ([Potency]). h is left alone.
func (h Held[D]) Take(given Status[D]) ([]D, Held[D], []Gone, error) {
	at, pool, _, deepens, err := h.deepening(given)
	if err != nil {
		return nil, h, nil, err
	}
	held := func(s Status[D]) bool { return s.Name == given.Name }
	if given.Again == Ignore && slices.ContainsFunc(h, held) {
		return nil, h, nil, nil
	}
	if _, err := h.Outranks(given); err != nil {
		return nil, h, nil, err
	}
	if deepens {
		after := slices.Clone(h)
		after[at] = after[at].with(pool, after[at].Marks)
		return nil, after, nil, nil
	}
	replace := func(Status[D]) bool { return false }
	if given.Again == Replace {
		replace = held
	}
	replaced, after, gone := h.Leave(replace, Replaced)
	after = append(after, given.graced())
	newest := len(after) - 1
	dos, left, marks, ended, _ := after.fire(Event{Subject: Taken}, newest)
	stayed := ended[newest] == ""
	do, after, over := after.settle(dos, left, marks, ended)
	gone = append(gone, over...)
	if given.Fleeting && stayed {
		after = after[:len(after)-1] // still the newest: it did not end
		gone = append(gone, Gone{Status: given.Name, Link: given.Link, Why: Done})
	}
	return append(replaced, do...), after, gone, nil
}

// End returns h without the statuses that match, and what they did as they
// ended, with the reason Ended. It drops the Gones: a caller that shows or
// acts on them uses Leave. h is left alone.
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

// Deepened is what a Deepen giving does to the copy already held, as
// [Held.Deepens] reports it: the held copy by its Status name and Link
// (never the giving's), the Resource that fills, and its count Before and
// After, out of Max, the held copy's own Max that capped the fill.
type Deepened struct {
	Status   string
	Link     string
	Resource string
	Before   int
	After    int
	Max      int
}

// Unchanged reports whether the giving changed nothing: the held copy was
// already at its Max. The zero Deepened, which reports no deepening, is
// not unchanged.
func (d Deepened) Unchanged() bool { return d.Resource != "" && d.After == d.Before }

// Reached reports whether this giving brought the held copy to its Max
// from below it. A giving at a copy already at Max did not reach it
// ([Deepened.Unchanged]), and the zero Deepened reached nothing.
func (d Deepened) Reached() bool { return d.Resource != "" && d.Before < d.Max && d.After >= d.Max }

// Deepens reports what [Held.Take] does with given when given deepens a
// copy already held: true, and the copy, the resource and its count before
// and after, when given's Again is Deepen and one of its name is held (the
// first, if several are). It is false, with a zero Deepened, for any other
// Again or when none of its name is held: Take then adds given as its
// Again says. It changes nothing; Take acts on the same reading, so the
// report and the taking cannot disagree.
//
// It fails as Take fails, with the same error: when given has a resource
// still sized by From, whatever its Again, and when the held copy does not
// declare the resource given deepens.
func (h Held[D]) Deepens(given Status[D]) (Deepened, bool, error) {
	_, _, report, deepens, err := h.deepening(given)
	return report, deepens, err
}

// deepening is Deepens with where the held copy is and its pool after the
// fill, for Take to write back. It holds every refusal Take makes, so the
// two cannot disagree.
func (h Held[D]) deepening(given Status[D]) (int, pools.Pool, Deepened, bool, error) {
	if err := given.Resources.Unresolved(); err != nil {
		return 0, nil, Deepened{}, false, fmt.Errorf("%s: %w", given.Name, err)
	}
	if given.Again != Deepen {
		return 0, nil, Deepened{}, false, nil
	}
	at := slices.IndexFunc(h, func(s Status[D]) bool { return s.Name == given.Name })
	if at < 0 {
		return 0, nil, Deepened{}, false, nil
	}
	copyHeld, name := h[at], given.Deepens.Resource
	before, ok := copyHeld.Resources[name]
	if !ok {
		return 0, nil, Deepened{}, false, fmt.Errorf("%s deepens %q, which the held copy does not declare", given.Name, name)
	}
	pool, err := copyHeld.Resources.Apply(pools.Change{Fill: map[string]pools.Amount{name: given.Deepens.By}}, nil)
	if err != nil {
		return 0, nil, Deepened{}, false, fmt.Errorf("%s deepens %q: %w", given.Name, name, err)
	}
	return at, pool, Deepened{
		Status: copyHeld.Name, Link: copyHeld.Link, Resource: name,
		Before: before.Have, After: pool[name].Have, Max: before.Max,
	}, true, nil
}
