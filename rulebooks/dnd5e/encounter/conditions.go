// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"sort"
)

// ConditionSet is what a member was seen holding.
//
// A nil *ConditionSet means there was nothing to observe — no sheet behind the
// member, or testimony from a build that predates this fact. A non-nil set with
// no Conditions is "seen holding none". Those are two claims, for the reason
// [Equipment] gives for hands: collapsing them would let an unobserved member
// read as a member observed to be clean.
type ConditionSet struct {
	// Conditions are the held conditions, each a [SeenCondition], in the
	// order the rulebook reported them. None has an empty ConditionRef. A row
	// carries no condition state: what was held, by whose hand and what it was
	// given with is enough for a rule that answers by reference.
	//
	// A ROW MAY REPEAT. One creature can hold the same status more than
	// once — a stack, an overlap, two immunities of one trait — and each
	// holding is its own row, kept in the order reported: never collapsed,
	// and never refused for sharing a key. Two holdings are told apart by what
	// tells them apart in the rulebook — the source (the link two casters'
	// Blade Wards are given under) or the Given (poison and psychic
	// immunity) — and holdings nothing tells apart are rows alike, as many
	// as are held.
	Conditions []SeenCondition
}

// SeenCondition is one condition a sighting saw held: its [ConditionKey] and
// what it was given with.
//
// Given is what the condition was given with, as the rulebook spells it (for
// a status, its saved With as canonical JSON), so a reader can give the same
// condition again from a sighting. It is opaque here: this module carries
// and compares it and never parses it (C1). It is a string so the row stays
// comparable. Empty is "nothing given" and is omitted from JSON, so a row
// without it encodes exactly as a bare key did.
//
// Given is beside the key, not in it, because the key is also the identity
// of a condition on a member ([ConditionAddress]): what a condition was
// given with is a fact a sighting saw, not part of which condition it is.
// Within one set a key may repeat ([ConditionSet]): the same condition held
// twice, told apart by its Given when anything tells it apart. Across
// refreshes a changed Given is a changed sighting, because testimony is
// compared as encoded.
type SeenCondition struct {
	ConditionKey
	Given string `json:"given,omitempty"`
}

// Conditions reports which conditions each of the given members holds. The
// composition asks; the rulebook answers.
//
// It is the third fact of a sighting after position and hands, and every word of
// [Equipment]'s doc applies to it unchanged: the capability answers TRUTH and is
// not told who is looking; the composition snapshots the answer into each
// observer's [SightTestimony] at sight refresh and never reads it live, so a
// condition an observer saw is testimony that can later be wrong; nothing is
// remembered between refreshes, which is what makes every route to a changed
// condition visible at the next refresh without that route knowing this
// interface exists.
//
// No condition is filtered as imperceptible. A sighting carries every condition
// the member holds; a perceivability filter waits for a condition that must be
// secret (rpg-project#520, ruling R16).
//
// Every member asked about must appear in the answer and nobody else may
// (ErrNoConditions, ErrNotMember). A nil value is the answer "nothing to
// observe" and is accepted; see [ConditionSet] for why that is not an empty set.
//
// Errors abort whatever verb was running, atomically (R5), the same as
// [Equipment]'s.
type Conditions interface {
	// Conditions reports what each given member holds. Every member asked
	// about must appear and nobody else may; a nil value says there is
	// nothing to observe.
	Conditions(members []MemberID) (map[MemberID]*ConditionSet, error)
}

// conditionsNow asks the capability what every member holds, right now, and
// returns the answer keyed by member.
//
// It is [Encounter.equipmentNow] for conditions, with the same sorted roster,
// the same once-per-refresh question and the same two refusals: a stranger in
// the answer (ErrNotMember) and a member the answer skipped (ErrNoConditions).
// It also refuses an entry with no ConditionRef as ErrInvalidData — a list a
// rule reads by reference must not hold a row it cannot name. A row repeated
// is the same condition held twice, and is kept ([ConditionSet]).
//
// Each member's list keeps the order reported. Sheet order is persisted and
// deterministic, so sorting here would only discard it.
func (e *Encounter) conditionsNow() (map[MemberID]*ConditionSet, error) {
	if len(e.members) == 0 {
		// The projection of nobody is empty, not absent (#2220: zero values
		// tell the truth — no news to carry).
		return map[MemberID]*ConditionSet{}, nil
	}

	roster := make([]MemberID, 0, len(e.members))
	for id := range e.members {
		roster = append(roster, id)
	}
	sort.Slice(roster, func(i, j int) bool { return roster[i] < roster[j] })

	reported, err := e.conditions.Conditions(roster)
	if err != nil {
		return nil, fmt.Errorf("conditions: %w", err)
	}

	for id := range reported {
		if _, ok := e.members[id]; !ok {
			return nil, fmt.Errorf("conditions: reported conditions for %q, who is not a member: %w", id, ErrNotMember)
		}
	}

	for _, id := range roster {
		set, ok := reported[id]
		if !ok {
			return nil, fmt.Errorf("conditions: did not say what %q holds: %w", id, ErrNoConditions)
		}
		if err := validateConditionSet(set); err != nil {
			return nil, fmt.Errorf("conditions: %q: %w: %w", id, err, ErrInvalidData)
		}
	}

	return reported, nil
}

// validateConditionSet refuses an entry with no ConditionRef. A repeated
// row is a condition held twice and is valid ([ConditionSet]); a nil set is
// valid: nothing to observe.
func validateConditionSet(set *ConditionSet) error {
	if set == nil {
		return nil
	}
	for _, held := range set.Conditions {
		if held.ConditionRef == "" {
			return fmt.Errorf("condition with no ref")
		}
	}
	return nil
}
