// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"sort"
)

// StatusSet is what a member was seen holding.
//
// A nil *StatusSet means there was nothing to observe — no sheet behind the
// member, or testimony from a build that predates this fact. A non-nil set with
// no Statuses is "seen holding none". Those are two claims, for the reason
// [Equipment] gives for hands: collapsing them would let an unobserved member
// read as a member observed to be clean.
type StatusSet struct {
	// Statuses are the held statuses, each a [SeenStatus], in the
	// order the rulebook reported them. None has an empty StatusRef. A row
	// carries no status state: what was held, by whose hand and what it was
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
	Statuses []SeenStatus
}

// SeenStatus is one status a sighting saw held: its [StatusKey] and
// what it was given with.
//
// Given is what the status was given with, as the rulebook spells it (for
// a status, its saved With as canonical JSON), so a reader can give the same
// status again from a sighting. It is opaque here: this module carries
// and compares it and never parses it (C1). It is a string so the row stays
// comparable. Empty is "nothing given" and is omitted from JSON, so a row
// without it encodes exactly as a bare key did.
//
// Given is beside the key, not in it, because the key is also the identity
// of a status on a member ([StatusAddress]): what a status was
// given with is a fact a sighting saw, not part of which status it is.
// Within one set a key may repeat ([StatusSet]): the same status held
// twice, told apart by its Given when anything tells it apart. Across
// refreshes a changed Given is a changed sighting, because testimony is
// compared as encoded.
type SeenStatus struct {
	StatusKey
	Given string `json:"given,omitempty"`
}

// HeldStatuses reports which statuses each of the given members holds. The
// composition asks; the rulebook answers.
//
// It is the third fact of a sighting after position and hands, and every word of
// [Equipment]'s doc applies to it unchanged: the capability answers TRUTH and is
// not told who is looking; the composition snapshots the answer into each
// observer's [SightTestimony] at sight refresh and never reads it live, so a
// status an observer saw is testimony that can later be wrong; nothing is
// remembered between refreshes, which is what makes every route to a changed
// status visible at the next refresh without that route knowing this
// interface exists.
//
// No status is filtered as imperceptible. A sighting carries every status
// the member holds; a perceivability filter waits for a status that must be
// secret (rpg-project#520, ruling R16).
//
// Every member asked about must appear in the answer and nobody else may
// (ErrNoHeldStatuses, ErrNotMember). A nil value is the answer "nothing to
// observe" and is accepted; see [StatusSet] for why that is not an empty set.
//
// Errors abort whatever verb was running, atomically (R5), the same as
// [Equipment]'s.
type HeldStatuses interface {
	// HeldStatuses reports what each given member holds. Every member asked
	// about must appear and nobody else may; a nil value says there is
	// nothing to observe.
	HeldStatuses(members []MemberID) (map[MemberID]*StatusSet, error)
}

// heldStatusesNow asks the capability what every member holds, right now, and
// returns the answer keyed by member.
//
// It is [Encounter.equipmentNow] for statuses, with the same sorted roster,
// the same once-per-refresh question and the same two refusals: a stranger in
// the answer (ErrNotMember) and a member the answer skipped (ErrNoHeldStatuses).
// It also refuses an entry with no StatusRef as ErrInvalidData — a list a
// rule reads by reference must not hold a row it cannot name. A row repeated
// is the same status held twice, and is kept ([StatusSet]).
//
// Each member's list keeps the order reported. Sheet order is persisted and
// deterministic, so sorting here would only discard it.
func (e *Encounter) heldStatusesNow() (map[MemberID]*StatusSet, error) {
	if len(e.members) == 0 {
		// The projection of nobody is empty, not absent (#2220: zero values
		// tell the truth — no news to carry).
		return map[MemberID]*StatusSet{}, nil
	}

	roster := make([]MemberID, 0, len(e.members))
	for id := range e.members {
		roster = append(roster, id)
	}
	sort.Slice(roster, func(i, j int) bool { return roster[i] < roster[j] })

	reported, err := e.heldStatuses.HeldStatuses(roster)
	if err != nil {
		return nil, fmt.Errorf("statuses: %w", err)
	}

	for id := range reported {
		if _, ok := e.members[id]; !ok {
			return nil, fmt.Errorf("statuses: reported statuses for %q, who is not a member: %w", id, ErrNotMember)
		}
	}

	for _, id := range roster {
		set, ok := reported[id]
		if !ok {
			return nil, fmt.Errorf("statuses: did not say what %q holds: %w", id, ErrNoHeldStatuses)
		}
		if err := validateStatusSet(set); err != nil {
			return nil, fmt.Errorf("statuses: %q: %w: %w", id, err, ErrInvalidData)
		}
	}

	return reported, nil
}

// validateStatusSet refuses an entry with no StatusRef. A repeated
// row is a status held twice and is valid ([StatusSet]); a nil set is
// valid: nothing to observe.
func validateStatusSet(set *StatusSet) error {
	if set == nil {
		return nil
	}
	for _, held := range set.Statuses {
		if held.StatusRef == "" {
			return fmt.Errorf("status with no ref")
		}
	}
	return nil
}
