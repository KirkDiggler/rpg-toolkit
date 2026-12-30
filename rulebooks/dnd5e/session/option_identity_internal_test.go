// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

// option_identity_internal_test.go holds the two halves of rpg-project#1984
// that no feature in the rulebook can show yet: Step of the Wind is the one
// feature with options and it has one, so a second option of one feature
// exists only here, as two rows' selector material and their order.

const twoOptionRef = "dnd5e:features:step_of_the_wind"

// optionRowID is the id an Activate row of the member's own feature gets for
// an option: what buildActivationOffers computes.
func optionRowID(t *testing.T, option string) string {
	t.Helper()
	id, _, err := selectorIDFor("sess", "alice", VerbActivate, SlotBonus, nil, nil,
		activationIdentity(twoOptionRef, nil, option), "")
	require.NoError(t, err)
	return id
}

// TestAFeatureWithTwoOptionsOffersTwoActivateRowsWithDistinctIDs: two options
// of one feature are two rows with two ids, and neither is the feature's
// own id without an option.
func TestAFeatureWithTwoOptionsOffersTwoActivateRowsWithDistinctIDs(t *testing.T) {
	disengage, dash, none := optionRowID(t, "disengage"), optionRowID(t, "dash"), optionRowID(t, "")

	require.NotEqual(t, disengage, dash)
	require.NotEqual(t, disengage, none)
	require.NotEqual(t, dash, none)
}

// TestAnOptionCannotReadAsAGiver: the option's part is length-prefixed and
// named, so no option key spells an item's grant or another option.
func TestAnOptionCannotReadAsAGiver(t *testing.T) {
	giver := &AbilityGiver{ItemID: "ring", Grant: "g"}
	require.NotEqual(t,
		activationIdentity(twoOptionRef, giver, ""),
		activationIdentity(twoOptionRef, nil, "|item:4:ring|grant:1:g"))
	require.NotEqual(t,
		activationIdentity(twoOptionRef, nil, "a|option:1:b"),
		activationIdentity(twoOptionRef+"|option:1:a", nil, "b"))
}

// TestActivateRowsOrderIsTotal: two option rows of one feature sort the same
// way whichever order they arrive in, after the rows of other refs and
// beside an item's row of the same ref.
func TestActivateRowsOrderIsTotal(t *testing.T) {
	rows := func() []*AbilityRef {
		return []*AbilityRef{
			{Ref: twoOptionRef, Option: "disengage"},
			{Ref: twoOptionRef, Giver: &AbilityGiver{ItemID: "cloak", Grant: "step"}},
			{Ref: "dnd5e:features:rage"},
			{Ref: twoOptionRef, Option: "dash"},
		}
	}
	want := []string{"rage|", "step_of_the_wind|dash", "step_of_the_wind|disengage", "step_of_the_wind|cloak"}

	forward, backward := rows(), rows()
	for i, j := 0, len(backward)-1; i < j; i, j = i+1, j-1 {
		backward[i], backward[j] = backward[j], backward[i]
	}
	for _, order := range [][]*AbilityRef{forward, backward} {
		sort.SliceStable(order, func(i, j int) bool { return abilityRowLess(order[i], order[j]) })
		got := make([]string, 0, len(order))
		for _, r := range order {
			key := r.Option
			if r.Giver != nil {
				key = r.Giver.ItemID
			}
			got = append(got, r.Ref[len("dnd5e:features:"):]+"|"+key)
		}
		require.Equal(t, want, got)
	}
	require.False(t, abilityRowLess(&AbilityRef{Ref: twoOptionRef, Option: "dash"}, &AbilityRef{Ref: twoOptionRef, Option: "dash"}),
		"a row is not less than itself")
}
