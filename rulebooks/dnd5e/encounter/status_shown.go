// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// StatusShown is what a member's body shows because of the statuses it holds:
// one thing its body DOES and the things DRAWN on it. Both are plain ids the
// host chose; the encounter checks their shape and keeps no list.
//
// The zero value is a member that shows nothing, which is the same as a member
// the host leaves out of its answer.
type StatusShown struct {
	// Activity is the one body activity id the member's statuses say it is
	// doing, empty for none. The host has already chosen which one plays when
	// several statuses say one; the encounter never chooses.
	Activity string

	// Visuals are the ids drawn on the member, in the order the host reports
	// them. Empty for none.
	Visuals []string
}

// StatusShows is the OPTIONAL question of the [HeldStatuses] seam: what each
// member's body shows because of what it holds.
//
// It is asked of the value installed as [Capabilities.HeldStatuses], by a type
// assertion, as [RetiredNumbers] is asked of a sender: a host whose HeldStatuses
// does not implement it is never asked, and every member is seen as showing
// nothing, exactly as before this question existed.
//
// Like [HeldStatuses] it answers TRUTH and is not told who is looking; the
// encounter snapshots the answer into each observer's [SightTestimony] once per
// sight refresh and never reads it live. A member the answer leaves out shows
// nothing. A member who is not in the encounter, or an id of the wrong shape,
// aborts the verb that was running (ErrNotMember, ErrInvalidData).
type StatusShows interface {
	// StatusShows reports what each given member shows. The members given are
	// the whole roster, in id order.
	StatusShows(members []MemberID) (map[MemberID]StatusShown, error)
}

// statusShownNow asks the host what every member shows, right now, once. A
// host that does not implement [StatusShows] is not asked and the answer is
// nobody showing anything.
func (e *Encounter) statusShownNow() (map[MemberID]StatusShown, error) {
	asked, answers := e.heldStatuses.(StatusShows)
	if !answers || len(e.members) == 0 {
		return map[MemberID]StatusShown{}, nil
	}

	roster := make([]MemberID, 0, len(e.members))
	for id := range e.members {
		roster = append(roster, id)
	}
	sort.Slice(roster, func(i, j int) bool { return roster[i] < roster[j] })

	reported, err := asked.StatusShows(roster)
	if err != nil {
		return nil, fmt.Errorf("status shows: %w", err)
	}

	strangers := make([]MemberID, 0)
	for id := range reported {
		if _, ok := e.members[id]; !ok {
			strangers = append(strangers, id)
		}
	}
	if len(strangers) > 0 {
		slices.Sort(strangers)
		return nil, fmt.Errorf("status shows: reported what %q shows, who is not a member: %w", strangers[0], ErrNotMember)
	}

	for _, id := range roster {
		shown, ok := reported[id]
		if !ok {
			continue
		}
		if err := validateStatusShown(shown); err != nil {
			return nil, fmt.Errorf("status shows: %q: %w: %w", id, err, ErrInvalidData)
		}
	}

	return reported, nil
}

// validateStatusShown checks the shape of every id, as a default activity is
// checked: structure only, never membership in a catalog.
func validateStatusShown(shown StatusShown) error {
	if err := validateStatusActivityRef(shown.Activity); err != nil {
		return err
	}
	return validateStatusVisualRefs(shown.Visuals)
}

// validateStatusActivityRef checks the shape of a body activity id a status
// says. Empty means none.
func validateStatusActivityRef(ref string) error {
	if ref == "" {
		return nil
	}
	if _, err := core.ParseString(ref); err != nil {
		return fmt.Errorf("status activity ref %q: %w", ref, err)
	}
	return nil
}

// validateStatusVisualRefs checks the shape of every visual id. An empty list
// means none; an empty id in it is refused.
func validateStatusVisualRefs(refs []string) error {
	for _, ref := range refs {
		if _, err := core.ParseString(ref); err != nil {
			return fmt.Errorf("status visual ref %q: %w", ref, err)
		}
	}
	return nil
}
