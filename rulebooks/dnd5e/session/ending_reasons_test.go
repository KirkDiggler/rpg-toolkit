// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ending_reasons_test.go is HOW AN ENDING IS TOLD, BY THE SYSTEM ITS HOLDER IS
// READ THROUGH. A status that ended is told with a reason word. On the legacy
// path the word carries everything ("given_coffee", "rounds_after_given_coffee").
// On the statuses path the word is the root's ("given", "expired"), and the rest
// is read where the statuses path tells it (ending-reasons map, ruling B):
//
//   - given: an ending heard on a giving is told "given_<status>" on both
//     paths (the courier names the giving, spine f73336ef: until session pins
//     it, the statuses path tells "given" and these rows fail there). A count
//     halved to nothing by a giving is "given" on the statuses path. Which
//     giving it was is also pinned by the test's own verb and story rows.
//   - expired: which count lapsed is the lapse the session armed, read by its
//     count name from the lapses saved around the ending ([endedCounts]).
//
// A test never asks which system a holder is read through itself: [heldOf]
// answers with the session's own rule.

// ending is one way a status can end, as both systems tell it.
type ending struct {
	// legacy is the legacy path's whole word.
	legacy string
	// word is the root's word on the statuses path.
	word string
	// count is, for an ending by a lapse, the name of the count that lapsed
	// on the statuses path; empty for any other ending.
	count string
}

// The endings these tests play.
var (
	// endsRoundsPassed is a giving's own rounds running out.
	endsRoundsPassed = ending{legacy: "rounds_passed", word: string(status.ReasonExpired), count: status.CountRounds}
	// endsAfterCoffee is the count coffee's giving armed running out
	// (ends_after_given: { status: coffee }), the first such count of its status.
	endsAfterCoffee = ending{legacy: "rounds_after_given_coffee", word: string(status.ReasonExpired), count: "after-given"}
	// endsAfterBell is endsAfterCoffee for a bell.
	endsAfterBell = ending{legacy: "rounds_after_given_bell", word: string(status.ReasonExpired), count: "after-given"}
	// endsGivenCoffee is a status ended by coffee being given
	// (ends_when_given: coffee).
	endsGivenCoffee = givenEnding("coffee")
	// endsHalvedByCoffee is a status whose count coffee halved to nothing
	// (rounds_halve_when_given: coffee): the legacy path names the coffee, the
	// statuses path hears it on the lapse and says "given".
	endsHalvedByCoffee = ending{legacy: "given_coffee", word: string(status.ReasonGiven)}
)

// givenEnding is a status ended by a giving of the status id: "given_<id>" on
// both paths (the statuses path from the courier pin, spine f73336ef).
func givenEnding(id string) ending {
	return ending{legacy: "given_" + id, word: "given_" + id}
}

// reason is the word holder's ending is told with: the legacy word while the
// holder is read through its conditions, the root's while through its statuses.
func (e ending) reason(t testing.TB, mgr *session.Manager, run, holder string) string {
	t.Helper()
	if heldOf(t, mgr, run, holder).Statuses {
		return e.word
	}
	return e.legacy
}

// requireCount pins, on the statuses path, that the status ended by the count
// e names: it is among the counts that lapsed when the status ended
// ([endedCounts]). Two counts of one status lapsing at one boundary is the
// map's known loss: the row cannot say which ended it, so either may be named.
// On the legacy path the word itself names the count, and nothing more is read.
func (e ending) requireCount(t testing.TB, mgr *session.Manager, encs *fakeEncounters, run, holder, statusID string) {
	t.Helper()
	if e.count == "" || !heldOf(t, mgr, run, holder).Statuses {
		return
	}
	require.Contains(t, endedCounts(t, encs, statusID), e.count,
		"%s's %s ended by the count it names", holder, statusID)
}

// endedCounts is the names of the counts that lapsed and ended statusID:
// after the last save that armed or moved one of its lapses, the lapses that
// went in the first save that lost any. A lapse armed for a status that has
// since ended can stay saved a while after it, so the last lapse saved is not
// the answer; the first to go after the last arming is.
func endedCounts(t testing.TB, encs *fakeEncounters, statusID string) []string {
	t.Helper()
	of := func(i int) []encounter.StatusLapseData {
		var mine []encounter.StatusLapseData
		for _, lapse := range encs.lapses[i] {
			if lapse.Status == statusID {
				mine = append(mine, lapse)
			}
		}
		return mine
	}
	armed := -1
	for i := range encs.lapses {
		var before []encounter.StatusLapseData
		if i > 0 {
			before = of(i - 1)
		}
		for _, lapse := range of(i) {
			if !slices.Contains(before, lapse) {
				armed = i
			}
		}
	}
	require.GreaterOrEqual(t, armed, 0, "a lapse of %q was armed", statusID)
	for i := armed + 1; i < len(encs.lapses); i++ {
		now := of(i)
		var gone []string
		for _, lapse := range of(i - 1) {
			if !slices.Contains(now, lapse) {
				gone = append(gone, lapse.Count)
			}
		}
		if len(gone) > 0 {
			return gone
		}
	}
	require.Fail(t, "no lapse went after the last arming", "status %q", statusID)
	return nil
}
