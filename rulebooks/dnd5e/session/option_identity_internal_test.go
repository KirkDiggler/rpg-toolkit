// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// option_identity_internal_test.go holds the one part of rpg-project#1984 no
// sheet can reach: a row with both a giver and an option. No item grants a
// feature that describes options, so the two halves of the identity and the
// order meet only here. Two options of one feature (the monk's Step of the
// Wind, the rogue's Cunning Action) are covered by option_rows_test.go.

const twoOptionRef = "dnd5e:features:step_of_the_wind"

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

// TestAnItemsRowSortsAfterTheMembersOwnOptionRows: the member's own rows of a
// ref, options included, come before an item's row of the same ref; two
// of the member's own option rows sort by option, whatever order the
// rulebook lists them in; and a row is not less than itself.
func TestAnItemsRowSortsAfterTheMembersOwnOptionRows(t *testing.T) {
	own := &AbilityRef{Ref: twoOptionRef, Option: "disengage"}
	item := &AbilityRef{Ref: twoOptionRef, Giver: &AbilityGiver{ItemID: "cloak", Grant: "step"}}

	require.True(t, abilityRowLess(own, item))
	require.False(t, abilityRowLess(item, own))
	dash := &AbilityRef{Ref: twoOptionRef, Option: "dash"}
	require.True(t, abilityRowLess(dash, own))
	require.False(t, abilityRowLess(own, dash))
	require.False(t, abilityRowLess(own, own), "a row is not less than itself")
}
