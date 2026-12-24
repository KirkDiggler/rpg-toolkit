// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
)

// EffectTarget names whom an effect lands on.
type EffectTarget string

const (
	// EffectSelf is the one who uses the action. What lands on that user is a
	// heal, a condition or a status.
	EffectSelf EffectTarget = "self"
	// EffectOther is one creature other than the user, named when the action
	// is used: Bardic Inspiration's ally. Only a status lands on another; a
	// heal and a condition land on the user alone.
	EffectOther EffectTarget = "other"
)

// EffectProfile is the body of an action that does something to its user
// without a weapon and without a spell: what a description of an ability that
// is neither an attack nor a cast says it does. It does exactly one thing: a
// heal (Healing), a condition of the rules by ref (Condition), or a status an
// author defined that stays on its user (Status). Nothing here runs any of
// them.
type EffectProfile struct {
	// To is whom it lands on: EffectSelf, the one who uses it, or, for a
	// status only, EffectOther, a creature other than the user named at use.
	To EffectTarget `json:"to"`
	// Healing is an immediate hit point consequence, the declaration a
	// healing spell carries. One of the two things an effect can do.
	Healing *healing.Declaration `json:"healing,omitempty"`
	// Condition is a named status put on the user: built from its ref and
	// values where it is run, never here. Rage is the first: the raging
	// condition, with its bonus read from the barbarian's level.
	Condition *ConditionApplication `json:"condition,omitempty"`
	// Status is a status given to whom To names and held until it ends: one
	// of the rulebook's own by its id (status.Rulebook), or one an author
	// defined, which carries its own block. It describes the giving and does
	// not make it: the one who runs the effect gives it from the game's
	// statuses. A rulebook status may stand beside Condition, the old
	// condition it replaces, on the user: both are given until the
	// condition goes (the root flip).
	Status *StatusGiving `json:"status,omitempty"`
}

// StatusGiving is the third thing an effect can do: give a status, for a time
// or until the status ends itself. It is one of two:
//
//   - a rulebook status, by its id alone (Defined left out), with the numbers
//     and words its holes need in With: raging's "damage_bonus", inspired's
//     "die". The game's statuses hold its definition, its rounds and what a
//     second giving does, so Rounds and Again are left out; a giving the
//     game cannot fill is refused when it is given (status.Game.Give);
//   - a status an author defined, which carries its whole block in Defined,
//     with Rounds and Again from the author's words.
type StatusGiving struct {
	// ID is the status's id: a rulebook status's bare id ("raging"), or the
	// id an author's definition is held under.
	ID string `json:"id"`
	// Defined is the status's whole block as the author wrote it, in the words
	// of the status table; whoever gives the status compiles it. Left out for
	// a rulebook status.
	Defined json.RawMessage `json:"defined,omitempty"`
	// With fills the status's holes by name, without the "$": the numbers and
	// words known when the action is described. What only the giving knows
	// (the giver, the link) is filled by whoever gives it. Left out when the
	// status has no hole the description can fill.
	With map[string]any `json:"with,omitempty"`
	// Rounds is how many rounds this giving lasts; left out when the status
	// ends only as it states itself, and always for a rulebook status.
	Rounds int `json:"rounds,omitempty"`
	// Again is what a second giving of the status does, from the status's own
	// answer; left out when it is [StatusAgainIgnored], the answer a thing
	// stored before the word was written has, and always for a rulebook
	// status.
	Again StatusAgain `json:"again,omitempty"`
}

// Rulebook reports whether this giving names a rulebook status by id: it
// carries no definition of its own.
func (g StatusGiving) Rulebook() bool {
	return len(bytes.TrimSpace(g.Defined)) == 0
}

// UnmarshalJSON reads a giving and keeps its With's whole numbers whole: a
// status's numbers (a turn count, a bonus, a DC) are whole, so a giving read
// back holds the int it was written with rather than a float64, and a
// description reloaded is the description stored. A number with a fraction
// stays a float64. It refuses JSON that is not a giving.
func (g *StatusGiving) UnmarshalJSON(raw []byte) error {
	type plain StatusGiving
	var read struct {
		plain
		With json.RawMessage `json:"with,omitempty"`
	}
	if err := json.Unmarshal(raw, &read); err != nil {
		return err
	}
	*g = StatusGiving(read.plain)
	g.With = nil
	if len(bytes.TrimSpace(read.With)) == 0 {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(read.With))
	decoder.UseNumber()
	var with map[string]any
	if err := decoder.Decode(&with); err != nil {
		return fmt.Errorf("status giving %q with: %w", g.ID, err)
	}
	if with != nil {
		g.With = wholeNumbers(with).(map[string]any)
	}
	return nil
}

// wholeNumbers turns each json.Number in v into an int when it is whole and
// a float64 when it is not, through maps and lists.
func wholeNumbers(v any) any {
	switch t := v.(type) {
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return int(n)
		}
		f, _ := t.Float64()
		return f
	case map[string]any:
		for k, e := range t {
			t[k] = wholeNumbers(e)
		}
		return t
	case []any:
		for i, e := range t {
			t[i] = wholeNumbers(e)
		}
		return t
	default:
		return v
	}
}

// GivesStatus is an ability whose use gives a rulebook status, said beside
// the condition its own Activate publishes until the root module stops
// giving conditions (its flip, M5), when the giving moves onto the
// ability's Definition. StatusGiven is the effect: whom it lands on (To)
// and the status with the numbers the ability knows; the giver, a target
// and a link are filled by whoever gives it, and an ability whose use can
// fail (a hide check) gives it only when it succeeds.
type GivesStatus interface {
	StatusGiven() EffectProfile
}

// StatusAgain is what giving a status to someone who already holds it does.
type StatusAgain string

const (
	// StatusAgainIgnored is the zero value: the second giving does nothing.
	StatusAgainIgnored StatusAgain = ""
	// StatusAgainStartsOver makes the second giving a giving: what the status
	// does when given is done again, and its count of rounds starts over.
	StatusAgainStartsOver StatusAgain = "starts over"
)

// Clone returns a copy that shares no byte, map or list with the original.
func (g StatusGiving) Clone() StatusGiving {
	g.Defined = bytes.Clone(g.Defined)
	g.With = cloneWith(g.With)
	return g
}

// cloneWith deep-copies a giving's With. Its values are what JSON decodes
// into, or plain Go numbers and strings, so maps and lists are copied all
// the way down and anything else is a value.
func cloneWith(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = cloneWithValue(v)
	}
	return out
}

func cloneWithValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return cloneWith(t)
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = cloneWithValue(e)
		}
		return out
	default:
		return v
	}
}

// Validate reports whether the effect lands on someone this version knows and
// does exactly one valid thing: a heal or a condition on its user, or a status
// on its user or on another. A status names an id; a rulebook status (no
// Defined) carries no rounds and no again of its own, and a With names no
// empty hole. Whether the game has the id and can fill it is asked when the
// status is given, not here.
func (p EffectProfile) Validate() error {
	if p.To != EffectSelf && p.To != EffectOther {
		return fmt.Errorf("effect target %q is unknown; the targets are %q and %q", p.To, EffectSelf, EffectOther)
	}
	kinds := 0
	for _, present := range []bool{p.Healing != nil, p.Condition != nil, p.Status != nil} {
		if present {
			kinds++
		}
	}
	// A rulebook status given beside the condition it replaces is one thing
	// said both ways, until the condition goes (the root flip, M5). An
	// author's status beside a condition is two things.
	beside := p.Condition != nil && p.Status != nil && p.Healing == nil && p.Status.Rulebook()
	switch {
	case kinds == 0:
		return fmt.Errorf("effect must do exactly one thing: a heal, a condition or a status, and it has none of them")
	case kinds > 1 && !beside:
		return fmt.Errorf("effect must do exactly one thing: a heal, a condition or a status, and it has more than one of them")
	}
	if p.Status != nil {
		if err := p.Status.validate(); err != nil || !beside {
			return err
		}
	}
	if p.To != EffectSelf {
		return fmt.Errorf("effect target %q is for a status only; a heal or a condition lands on %q", p.To, EffectSelf)
	}
	if p.Healing != nil {
		if err := p.Healing.Validate(); err != nil {
			return fmt.Errorf("effect healing is invalid: %w", err)
		}
		return nil
	}
	// The status lands on the user, so there is no one to save and no one
	// else to bind into it.
	if p.Condition.Save != nil {
		return fmt.Errorf("effect status is invalid: an effect on its user is not saved against")
	}
	if p.Condition.CounterpartKey != "" {
		return fmt.Errorf("effect status is invalid: an effect on its user names no counterpart")
	}
	if err := p.Condition.Validate(); err != nil {
		return fmt.Errorf("effect status is invalid: %w", err)
	}
	return nil
}

// validate judges one giving: see [EffectProfile.Validate].
func (g StatusGiving) validate() error {
	if g.ID == "" {
		return fmt.Errorf("effect status is invalid: it names no id")
	}
	if g.Rounds < 0 {
		return fmt.Errorf("effect status %q is invalid: rounds is %d; it is left out or at least 1", g.ID, g.Rounds)
	}
	if g.Rulebook() {
		if g.Rounds != 0 {
			return fmt.Errorf("effect status %q is invalid: it carries no definition, so it names a rulebook status, which counts its own rounds: rounds is left out", g.ID)
		}
		if g.Again != StatusAgainIgnored {
			return fmt.Errorf("effect status %q is invalid: it carries no definition, so it names a rulebook status, which says its own again: again is left out", g.ID)
		}
	}
	for name := range g.With {
		if name == "" {
			return fmt.Errorf("effect status %q is invalid: its with names an empty hole", g.ID)
		}
	}
	return nil
}

// Clone returns a deep copy whose healing declaration and status do not alias
// the original's.
func (p EffectProfile) Clone() EffectProfile {
	clone := p
	if p.Healing != nil {
		declaration := p.Healing.Clone()
		clone.Healing = &declaration
	}
	if p.Condition != nil {
		condition := p.Condition.Clone()
		clone.Condition = &condition
	}
	if p.Status != nil {
		status := p.Status.Clone()
		clone.Status = &status
	}
	return clone
}
