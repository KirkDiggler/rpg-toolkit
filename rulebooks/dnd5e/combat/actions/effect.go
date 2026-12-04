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

// EffectSelf is the one who uses the action, the only target this version
// knows. What lands on that user is a heal or a named status.
const EffectSelf EffectTarget = "self"

// EffectProfile is the body of an action that does something to its user
// without a weapon and without a spell: what a description of an ability that
// is neither an attack nor a cast says it does. It does exactly one thing: a
// heal (Healing), a condition of the rules by ref (Condition), or a status an
// author defined that stays on its user (Status). Nothing here runs any of
// them.
type EffectProfile struct {
	// To is whom it lands on. EffectSelf, the one who uses it, is the only
	// value this version knows.
	To EffectTarget `json:"to"`
	// Healing is an immediate hit point consequence, the declaration a
	// healing spell carries. One of the two things an effect can do.
	Healing *healing.Declaration `json:"healing,omitempty"`
	// Condition is a named status put on the user: built from its ref and
	// values where it is run, never here. Rage is the first: the raging
	// condition, with its bonus read from the barbarian's level.
	Condition *ConditionApplication `json:"condition,omitempty"`
	// Status is a status an author defined, given to the user and held until it
	// ends. It describes the giving and does not make it: the one who runs the
	// effect applies it. Unlike Condition it is not a condition of the rules by
	// ref; it carries the status's own block.
	Status *StatusGiving `json:"status,omitempty"`
}

// StatusGiving is the third thing an effect can do: give its user a status an
// author defined, for a time or until the status ends itself.
type StatusGiving struct {
	// ID is the status's id, the one its definition is held under.
	ID string `json:"id"`
	// Defined is the status's whole block as the author wrote it, in the words
	// of the status table; whoever gives the status compiles it.
	Defined json.RawMessage `json:"defined"`
	// Rounds is how many rounds this giving lasts; left out when the status
	// ends only as it states itself.
	Rounds int `json:"rounds,omitempty"`
	// Again is what a second giving of the status does, from the status's own
	// answer; left out when it is [StatusAgainIgnored], the answer a thing
	// stored before the word was written has.
	Again StatusAgain `json:"again,omitempty"`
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

// Clone returns a copy that shares no byte with the original.
func (g StatusGiving) Clone() StatusGiving {
	g.Defined = bytes.Clone(g.Defined)
	return g
}

// Validate reports whether the effect lands on someone this version knows and
// does exactly one valid thing: a heal, a condition on its user, or a status an
// author defined.
func (p EffectProfile) Validate() error {
	if p.To != EffectSelf {
		return fmt.Errorf("effect target %q is unknown; the only target is %q", p.To, EffectSelf)
	}
	kinds := 0
	for _, present := range []bool{p.Healing != nil, p.Condition != nil, p.Status != nil} {
		if present {
			kinds++
		}
	}
	switch {
	case kinds == 0:
		return fmt.Errorf("effect must do exactly one thing: a heal, a condition or a status, and it has none of them")
	case kinds > 1:
		return fmt.Errorf("effect must do exactly one thing: a heal, a condition or a status, and it has more than one of them")
	}
	if p.Status != nil {
		if p.Status.ID == "" {
			return fmt.Errorf("effect status is invalid: it names no id")
		}
		if len(bytes.TrimSpace(p.Status.Defined)) == 0 {
			return fmt.Errorf("effect status %q is invalid: it carries no definition", p.Status.ID)
		}
		if p.Status.Rounds < 0 {
			return fmt.Errorf("effect status %q is invalid: rounds is %d; it is left out or at least 1", p.Status.ID, p.Status.Rounds)
		}
		return nil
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
