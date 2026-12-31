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
	// heal or a status.
	EffectSelf EffectTarget = "self"
	// EffectOther is one creature other than the user, named when the action
	// is used: Bardic Inspiration's ally. Only a status lands on another; a
	// heal lands on the user alone.
	EffectOther EffectTarget = "other"
)

// EffectProfile is the body of an action that does something to its user
// without a weapon and without a spell: what a description of an ability that
// is neither an attack nor a cast says it does. It does exactly one thing: a
// heal (Healing) or a status the game has, by its id (Status), and it may
// wait on a test its user must win (Test). Nothing here runs any of them.
//
// Each field after To is a part ([EffectProfile.Parts]). Whoever runs an
// effect must ask for its parts and refuse one it does not read: nothing may
// silently ignore a part of a description.
type EffectProfile struct {
	// To is whom it lands on: EffectSelf, the one who uses it, or, for a
	// status only, EffectOther, a creature other than the user named at use.
	To EffectTarget `json:"to"`
	// Healing is an immediate hit point consequence, the declaration a
	// healing spell carries. One of the two things an effect can do.
	Healing *healing.Declaration `json:"healing,omitempty"`
	// Status is a status given to whom To names and held until it ends, by
	// its id in the game: the rulebook's own (status.Rulebook) or a world
	// status on the game's list. It describes the giving and does not make
	// it: the one who runs the effect gives it from the game's statuses.
	Status *StatusGiving `json:"status,omitempty"`
	// Test is the d20 test the effect waits on: the heal or the status lands
	// when its user wins it and nothing lands when she loses ([EffectTest]).
	// Nil when the effect lands without one. Its status is still the one
	// the user would hold ([Definition.StatusOnUser]).
	Test *EffectTest `json:"test,omitempty"`
}

// UnmarshalJSON reads an effect and refuses a field it does not have, all the
// way down (its test, its gate, its status giving, its healing): a misspelt
// part is refused at decode rather than read as an effect without it, which
// for a test would be an effect that lands unchecked. A description is
// decoded again when it is frozen, so the refusal is here and not only in
// Validate.
func (p *EffectProfile) UnmarshalJSON(raw []byte) error {
	type plain EffectProfile
	var read plain
	if err := strictDecode(raw, &read); err != nil {
		return err
	}
	*p = EffectProfile(read)
	return nil
}

// strictDecode decodes raw into out and refuses an unknown field at any depth
// a type of its own does not decode. It matches field names as
// [json.Unmarshal] does, so a description that decoded before still decodes.
func strictDecode(raw []byte, out any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	return decoder.Decode(out)
}

// EffectPart names one part an effect carries, by the field's JSON key.
type EffectPart string

const (
	// EffectPartHealing is [EffectProfile.Healing].
	EffectPartHealing EffectPart = "healing"
	// EffectPartStatus is [EffectProfile.Status].
	EffectPartStatus EffectPart = "status"
	// EffectPartTest is [EffectProfile.Test].
	EffectPartTest EffectPart = "test"
)

// Parts lists the parts this effect carries, in the type's field order: its
// body (healing or a status), then its test. Whoever runs an effect
// asks here and refuses a part it does not read, so a part the rulebook adds
// later is refused by a runner that predates it rather than ignored. The list of
// parts lives with the type, and a field added without a part fails this
// package's own test.
func (p EffectProfile) Parts() []EffectPart {
	var parts []EffectPart
	if p.Healing != nil {
		parts = append(parts, EffectPartHealing)
	}
	if p.Status != nil {
		parts = append(parts, EffectPartStatus)
	}
	if p.Test != nil {
		parts = append(parts, EffectPartTest)
	}
	return parts
}

// StatusGiving is the other thing an effect can do: give a status, for a
// time or until the status ends itself. It names the status by its id alone,
// with the numbers and words its holes need in With (raging's
// "damage_bonus", inspired's "die"): the game's statuses hold its
// definition and what a second giving does, and a giving the game cannot
// fill is refused when it is given (status.Game.Give).
type StatusGiving struct {
	// ID is the status's id in the game: a rulebook status's ("raging") or
	// a world status's ("bulls-strength").
	ID string `json:"id"`
	// With fills the status's holes by name, without the "$": the numbers and
	// words known when the action is described. What only the giving knows
	// (the giver, the link) is filled by whoever gives it. Left out when the
	// status has no hole the description can fill.
	With map[string]any `json:"with,omitempty"`
	// Rounds is how many rounds this giving lasts, the author's `until`
	// on a thing's giving; left out when the status ends only as it states
	// itself. What a second giving does is the status's own again in the
	// game (status.Game.AgainOf, status.Game.RefusesGiving); the giving
	// does not say it.
	Rounds int `json:"rounds,omitempty"`
}

// UnmarshalJSON reads a giving and keeps its With's whole numbers whole: a
// status's numbers (a turn count, a bonus, a DC) are whole, so a giving read
// back holds the int it was written with rather than a float64, and a
// description reloaded is the description stored. A number with a fraction
// stays a float64. It refuses JSON that is not a giving, and a field a giving
// does not have.
func (g *StatusGiving) UnmarshalJSON(raw []byte) error {
	type plain StatusGiving
	var read struct {
		plain
		With json.RawMessage `json:"with,omitempty"`
	}
	if err := strictDecode(raw, &read); err != nil {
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

// Clone returns a copy that shares no byte, map or list with the original.
func (g StatusGiving) Clone() StatusGiving {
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
// does exactly one valid thing: a heal on its user, or a status on its user
// or on another. A status names an id, its rounds are left out or at least
// 1, and its With names no empty hole. A test, when it has one, is a valid
// [EffectTest] on either body. Whether the game has the id and can
// fill it is asked when the status is given, not here.
func (p EffectProfile) Validate() error {
	if p.To != EffectSelf && p.To != EffectOther {
		return fmt.Errorf("effect target %q is unknown; the targets are %q and %q", p.To, EffectSelf, EffectOther)
	}
	switch {
	case p.Healing == nil && p.Status == nil:
		return fmt.Errorf("effect must do exactly one thing: a heal or a status, and it has neither")
	case p.Healing != nil && p.Status != nil:
		return fmt.Errorf("effect must do exactly one thing: a heal or a status, and it has both")
	case p.Status != nil:
		if err := p.Status.validate(); err != nil {
			return err
		}
		return p.validateTest()
	}
	if p.To != EffectSelf {
		return fmt.Errorf("effect target %q is for a status only; a heal lands on %q", p.To, EffectSelf)
	}
	if err := p.Healing.Validate(); err != nil {
		return fmt.Errorf("effect healing is invalid: %w", err)
	}
	return p.validateTest()
}

// validateTest judges the effect's test, when it has one.
func (p EffectProfile) validateTest() error {
	if p.Test == nil {
		return nil
	}
	return p.Test.validate()
}

// validate judges one giving: see [EffectProfile.Validate].
func (g StatusGiving) validate() error {
	if g.ID == "" {
		return fmt.Errorf("effect status is invalid: it names no id")
	}
	if g.Rounds < 0 {
		return fmt.Errorf("effect status %q is invalid: rounds is %d; it is left out or at least 1", g.ID, g.Rounds)
	}
	for name := range g.With {
		if name == "" {
			return fmt.Errorf("effect status %q is invalid: its with names an empty hole", g.ID)
		}
	}
	return nil
}

// Clone returns a deep copy whose healing declaration, status and test do
// not alias the original's.
func (p EffectProfile) Clone() EffectProfile {
	clone := p
	if p.Healing != nil {
		declaration := p.Healing.Clone()
		clone.Healing = &declaration
	}
	if p.Status != nil {
		status := p.Status.Clone()
		clone.Status = &status
	}
	if p.Test != nil {
		test := p.Test.Clone()
		clone.Test = &test
	}
	return clone
}
