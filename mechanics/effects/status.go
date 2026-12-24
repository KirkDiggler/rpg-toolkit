// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"fmt"
	"slices"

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
	// OncePer names an event. The effect then does its things at most once
	// between one of those events and the next: once per turn is OncePer
	// "turn_start". Empty means every time.
	OncePer Subject
}

// applies reports whether r is on e and one of its whens covers e's facts.
func (r Effect[D]) applies(e Event) bool {
	state, _ := judge(r.When, e)
	return slices.Contains(r.On, e.Subject) && state == Applies
}

// Answer is what one effect says to an event: the status and effect (by
// name; empty for an unnamed effect), whether it applies, why not if it
// does not, and what it does or would do.
type Answer[D any] struct {
	Status string
	Effect string
	State  State
	Why    string
	Do     []D
}

// Again is what happens when a status is given to someone who already
// holds one of its name. The zero value is not an Again: Status.Check
// refuses it.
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
	// fires.
	Ignore Again = "ignore"
)

// Status is a pool of resources and the effects that use it. It ends when
// a resource named in EndsWhenEmpty is empty, or when one of its Ends comes
// up.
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
	Again Again
	// Resources is the status's own pool.
	Resources pools.Pool
	// EndsWhenEmpty names resources; the status ends when any one is empty.
	EndsWhenEmpty []string
	// Ends are the ways it ends by itself, any one of them.
	Ends []Ending
	// Effects are what it does, in order.
	Effects []Effect[D]
	// Marks is what it remembers between events: which once-per effects
	// have been used ("once <effect name>"), and which endings have been put
	// off ("kept <ending name>"). The walk keeps it; nil means nothing.
	Marks map[string]bool
}

// Check reports the first thing wrong with c: a resource that starts
// outside 0 to its Max; an EndsWhenEmpty that names no resource or one that
// starts empty; an Again that is not Replace, Stack, Overlap or Ignore
// (including the empty value); an effect with OncePer and no Name, or two
// effects with one Name; an ending with Unless and no Name, or two endings
// with one Name; or an effect without From that names a resource c does not
// declare. A status read from data is checked once, when it is loaded; the
// walk assumes a checked status.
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
	switch c.Again {
	case Replace, Stack, Overlap, Ignore:
	case "":
		return fmt.Errorf("again is not set: write %q, %q, %q or %q", Replace, Stack, Overlap, Ignore)
	default:
		return fmt.Errorf("unknown again %q", c.Again)
	}
	named := map[string]bool{}
	for i, effect := range c.Effects {
		switch {
		case effect.Name == "" && effect.OncePer != "":
			return fmt.Errorf("effect %d is once per %q and has no name to keep its mark under", i, effect.OncePer)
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
		}
		endings[ending.Name] = true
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
	dos, left, marks, over, _ := Held[D]{c}.fire(e)
	return dos[0], c.with(left[0], marks[0]), over[0] != ""
}

// with is c with pool as its resources and marks as what it remembers.
func (c Status[D]) with(pool pools.Pool, marks map[string]bool) Status[D] {
	c.Resources, c.Marks = pool, marks
	return c
}
