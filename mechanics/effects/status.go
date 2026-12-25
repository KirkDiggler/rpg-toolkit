// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// Effect says: on these events, when these facts hold, drain and fill these
// resources and do these things. If a resource it drains is short it does
// nothing. D is whatever the rulebook's effects do; the leaf never looks
// inside one. An effect that stores a mark (one with OncePer) is keyed by
// its Name, so Status.Check refuses one with no Name.
type Effect[D any] struct {
	// Name is the effect's stable name within its status. Marks and
	// Answer.Effect use it, never the effect's position, so a status whose
	// definition changes keeps what was saved against it. Effects that
	// store no mark may stay unnamed.
	Name string `json:"name"`
	// On is the events it listens for; any one.
	On []Subject
	// When is alternatives; any one is enough, and none means always.
	When []When
	// From names another status the holder has. The effect then drains,
	// fills and reads that status's pool, not its own. Empty means its own.
	From string
	// Change is what it drains and fills.
	pools.Change
	// Do is what it does.
	Do []D
	// OncePer names events. The effect then does its things at most once
	// between any one of those events and the next: once per turn is
	// OncePer "turn_start", once per anyone's turn is "turn_start" and
	// "other_turn_start". Empty means every time. Written as data it is
	// once_per, a single subject or a list.
	OncePer Subjects `json:"once_per,omitempty"`
}

// Subjects is a list of subjects that reads from data as a single string or
// a list of strings, and writes a single string when it holds one.
type Subjects []Subject

// MarshalJSON writes one subject as a string and any other number of them
// as a list.
func (ss Subjects) MarshalJSON() ([]byte, error) {
	if len(ss) == 1 {
		return json.Marshal(string(ss[0]))
	}
	return json.Marshal([]Subject(ss))
}

// UnmarshalJSON reads a single string or a list of strings. It fails on
// anything else.
func (ss *Subjects) UnmarshalJSON(data []byte) error {
	var one Subject
	if err := json.Unmarshal(data, &one); err == nil {
		*ss = Subjects{one}
		return nil
	}
	var list []Subject
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("subjects are a string or a list of strings, not %s", data)
	}
	*ss = list
	return nil
}

// words is ss as words: "turn_start", or "turn_start or other_turn_start".
func (ss Subjects) words() string {
	words := make([]string, len(ss))
	for i, subject := range ss {
		words[i] = string(subject)
	}
	return strings.Join(words, " or ")
}

// applies reports whether r is on e and one of its whens covers e's facts.
func (r Effect[D]) applies(e Event) bool {
	state, _ := judge(r.When, e)
	return slices.Contains(r.On, e.Subject) && state == Applies
}

// Answer is what one effect says to an event: the status and effect (by
// name; empty for an unnamed effect), whether it applies, why not if it
// does not (with the facet and value it is about), and what it does or
// would do.
type Answer[D any] struct {
	Status string
	Effect string
	State  State
	Why    string
	// Facet is the fact, or the status's own resource, that Why is about,
	// when a When decided it: the facet that is missing or refused. It is
	// empty when the effect applies, and when Why is about something else
	// (an older overlapping status, a spent once-per, a From not held, a
	// short pool). A rulebook reads Facet and Got, never Why's words.
	Facet Facet
	// Got is the value the event had for Facet, or for a resource the count
	// written as a number ("0"). It is empty when the event did not say, and
	// whenever Facet is empty.
	Got Value
	// Because tags a Why that no When decided: an older overlapping status
	// answers, a spent once-per, a From not held, a short pool. It is empty
	// when the effect applies and when a When decided; Facet and Because are
	// never both set.
	Because Cause
	// Link is the Link of the status copy that answered, as held; empty
	// when that copy has none. Two copies of one name are told apart by
	// Link when the giver set one, and by At within one call.
	Link string
	// At is the index in the Held asked of the status that answered. It is
	// valid only for the Held as passed; after a call that removes
	// statuses, find the copy again by Name and Link.
	At int
	// Met is what the matching alternative of the effect's When met when
	// the effect applies: each facet it names with the value the event had
	// (a count written as a number). The first alternative that applies is
	// the one reported, so the order an author writes them in decides it.
	// It is empty when the effect does not apply or has no When.
	Met Facts
	// Alternative is the index in the effect's When of the alternative Met
	// reports, or -1 when the effect does not apply or has no When.
	Alternative int
	Do          []D
}

// Again is what happens when a status is given to someone who already
// holds one of its name. The zero value is not an Again: Status.Check
// refuses it. A fleeting status is never held, so a second giving of one
// always acts, whatever its Again.
type Again string

const (
	// Replace means the new one takes the place of the old, which ends with
	// the reason Replaced.
	Replace Again = "replace"
	// Stack keeps both, and both answer.
	Stack Again = "stack"
	// Overlap holds each one given, and only the one given first does
	// anything. When that one ends, the next takes over. Each still ends
	// by its own rules. Two clerics' blessings overlap.
	Overlap Again = "overlap"
	// Ignore means a second giving is ignored: nothing changes and nothing
	// fires, not even Taken.
	Ignore Again = "ignore"
)

// Status is a pool of resources and the effects that use it. It ends when
// a resource named in EndsWhenEmpty is empty, or when one of its Ends comes
// up.
type Status[D any] struct {
	// Name is what the status is called. Give reads it to tell whether one
	// is already held.
	Name string
	// Title is what players call it and Detail is what it says about
	// itself. The leaf carries both and never reads them; Name stays the
	// id that Gone and Answer report.
	Title  string `json:"title,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Link ties it to the other statuses given by the same thing, such as
	// one casting of a spell. The leaf carries it and never reads it.
	Link string
	// Given is what it was given with: the values that filled its holes.
	// The leaf carries it and never reads it.
	Given map[string]any
	// Again is what happens when it is given to someone who holds one of
	// its name.
	Again Again
	// Resources is the status's own pool.
	Resources pools.Pool
	// EndsWhenEmpty names resources; the status ends when a drain leaves any
	// one of them empty: one that was not empty before the drain. A
	// resource may start empty and be filled later; it then counts down.
	EndsWhenEmpty []string
	// Ends are the ways it ends by itself, any one of them.
	Ends []Ending
	// Effects are what it does, in order.
	Effects []Effect[D]
	// Fleeting means the status is never held: when Take gives it, it hears
	// Taken, its effects on Taken do their things, and it is gone with the
	// reason Done. Check refuses a fleeting status that could hear anything
	// else.
	Fleeting bool `json:"fleeting,omitempty"`
	// Marks is what it remembers between events: which once-per effects
	// have been used ("once <effect name>"), and which endings have been put
	// off ("kept <ending name>"). The walk keeps it; nil means nothing.
	Marks map[string]bool
}

// Check reports the first thing wrong with c: a resource that starts
// outside 0 to its Max; an EndsWhenEmpty that names no resource; a fleeting
// status with resources, endings, EndsWhenEmpty or an effect on any subject
// but Taken; an Again that is not Replace, Stack, Overlap or Ignore
// (including the empty value, unless the status is fleeting); an effect with OncePer and no Name, or two
// effects with one Name; an ending with Unless and no Name, two endings
// with one Name, one with Grace and no Unless, or one whose Why is a
// reason the leaf keeps (Emptied, Ended, Replaced, Done); a fleeting status with an
// Again, which it never uses (a fleeting status needs none); or an effect without From that names a resource c does not
// declare. A status read from data is checked once, when it is loaded; the
// walk assumes a checked status.
func (c Status[D]) Check() error {
	if err := c.Resources.Check(); err != nil {
		return err
	}
	for _, name := range c.EndsWhenEmpty {
		if _, ok := c.Resources[name]; !ok {
			return fmt.Errorf("ends when %q is empty, which is not a declared resource", name)
		}
	}
	if err := c.checkFleeting(); err != nil {
		return err
	}
	switch {
	case c.Fleeting && c.Again != "":
		return fmt.Errorf("a fleeting status is never held, so again says nothing")
	case c.Fleeting:
	case c.Again == Replace, c.Again == Stack, c.Again == Overlap, c.Again == Ignore:
	case c.Again == "":
		return fmt.Errorf("again is not set: write %q, %q, %q or %q", Replace, Stack, Overlap, Ignore)
	default:
		return fmt.Errorf("unknown again %q", c.Again)
	}
	named := map[string]bool{}
	for i, effect := range c.Effects {
		switch {
		case effect.Name == "" && len(effect.OncePer) > 0:
			return fmt.Errorf("effect %d is once per %s and has no name to keep its mark under", i, effect.OncePer.words())
		case effect.Name != "" && named[effect.Name]:
			return fmt.Errorf("two effects are named %q", effect.Name)
		}
		named[effect.Name] = true
		if effect.From != "" {
			continue // the other status is not known until both are held
		}
		if err := c.Resources.Declares(effect.Change); err != nil {
			return fmt.Errorf("effect %d %w", i, err)
		}
	}
	endings := map[string]bool{}
	for i, ending := range c.Ends {
		switch {
		case ending.Name == "" && len(ending.Unless) > 0:
			return fmt.Errorf("ending %d has unless and no name to keep its mark under", i)
		case ending.Name != "" && endings[ending.Name]:
			return fmt.Errorf("two endings are named %q", ending.Name)
		case slices.Contains([]Value{Emptied, Ended, Replaced, Done}, ending.Why):
			return fmt.Errorf("ending %d gives the reason %q, which the leaf keeps for something else", i, ending.Why)
		case ending.Grace && len(ending.Unless) == 0:
			return fmt.Errorf("ending %d has grace and no unless; grace puts off an unless ending once", i)
		}
		endings[ending.Name] = true
	}
	return nil
}

// checkFleeting refuses a fleeting status that holds anything or could
// hear anything but Taken: it is never held, so nothing else reaches it.
func (c Status[D]) checkFleeting() error {
	if !c.Fleeting {
		return nil
	}
	switch {
	case len(c.Resources) > 0:
		return fmt.Errorf("a fleeting status is never held, so it cannot have resources")
	case len(c.Ends) > 0, len(c.EndsWhenEmpty) > 0:
		return fmt.Errorf("a fleeting status is never held, so it cannot have endings")
	}
	for i, effect := range c.Effects {
		for _, subject := range effect.On {
			if subject != Taken {
				return fmt.Errorf("effect %d is on %q, which a fleeting status never hears; it hears only %q", i, subject, Taken)
			}
		}
	}
	return nil
}

// Fire fires e at c alone. An effect's when reads e's facts and, by name,
// how much of each of c's resources there was when e arrived: what an
// earlier effect spends does not change what a later one sees, so the order
// effects are written in does not decide which of them apply. Each effect
// that applies asks the pool for its change, in effect order, each from
// what the ones before it left. If the pool is short the effect does
// nothing; otherwise the pool is drained and filled and the effect does its
// things. If the status ends, its effects on Ends do their things last. It
// returns what was done, the status with its pool and marks afterwards, and
// whether it ended. An effect with a From does nothing here, since no other
// status is held. c is left alone.
func (c Status[D]) Fire(e Event) (do []D, after Status[D], ended bool) {
	dos, left, marks, over, _ := Held[D]{c}.fire(e, everyone)
	return dos[0], c.with(left[0], marks[0]), over[0] != ""
}

// with is c with pool as its resources and marks as what it remembers.
func (c Status[D]) with(pool pools.Pool, marks map[string]bool) Status[D] {
	c.Resources, c.Marks = pool, marks
	return c
}
