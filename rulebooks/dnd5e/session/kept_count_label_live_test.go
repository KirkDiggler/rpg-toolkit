// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// kept_count_label_live_test.go is a keeper's count with statuses live: the
// keeper of a `kept_by: giver` status holds its `<id>-kept` record under the
// giving's link, and a round count the courier names there is armed on the
// keeper labelled by the status it keeps, never by the record.

func TestALiveKeepersCupArmsTheKeptStatusCountOnTheKeeper(t *testing.T) {
	s := launchCoffeeRounds(t, true, afterCoffee, 0,
		"  drunk:\n    name: Drunk\n", "  drunk:\n    name: Drunk\n    kept_by: giver\n",
		"      - id: give-tonic\n", keeperCoffeeLine+"      - id: give-tonic\n")
	holdNoConditions(s.chars, s.sess, s.run)
	s.givenBy("alice", "drink-ale", "drink-coffee")
	require.True(t, heldOf(t, s.mgr, s.run, "guard-1").Statuses, "precondition: the keeper is read from its statuses")
	require.Equal(t, 1, s.holds("alice", drunkName), "precondition: alice holds the kept Drunk")

	s.givenBy("alice", "coffee-for-keeper")

	var drunk, record []encounter.StatusLapseData
	for _, lapse := range s.encs.byID[s.run].Lapses {
		switch lapse.Status {
		case "drunk":
			drunk = append(drunk, lapse)
		case "drunk-kept":
			record = append(record, lapse)
		}
	}
	require.Empty(t, record, "no count is labelled by the keeper's record")
	require.Len(t, drunk, 1, "the keeper's cup armed one count of the status it keeps")
	require.Equal(t, encounter.MemberID("guard-1"), drunk[0].Member, "on the keeper")
	require.Equal(t, "after-given", drunk[0].Count, "the cup's named count")
}
