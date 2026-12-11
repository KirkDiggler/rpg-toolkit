// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// ONE PLACE DECIDES WHICH CARRIED REMOVALS ARE ENDINGS: a removal whose reason
// is the resolution's ConditionReplacedReason is a restart, for an ability's
// effect and for an imposed effect alike.

func address(source string) dnd5eEvents.ConditionAddress {
	return dnd5eEvents.ConditionAddress{MemberID: "goblin", ConditionRef: "dnd5e:conditions:disengaging", SourceID: source}
}

func TestAnAbilitysReplacedRemovalIsNotToldAsAnEnding(t *testing.T) {
	ended := removalsOf([]resolution.ActivationEffect{
		{Kind: resolution.EffectConditionRemoved, Name: "Elusive", Reason: "given_disengaging", Address: address("a")},
		{Kind: resolution.EffectConditionRemoved, Name: "Disengaging", Reason: resolution.ConditionReplacedReason, Address: address("b")},
	})

	require.Len(t, ended, 1, "the ending is told and the restart is not")
	require.Equal(t, encounter.ResultConditionRemoved, ended[0].Kind)
	require.Equal(t, "Elusive", ended[0].Name)
	require.Equal(t, "given_disengaging", ended[0].Reason)
}

func TestAnImposedReplacedRemovalIsNotToldAsAnEnding(t *testing.T) {
	ended := removalsImposed([]resolution.ImposedEffect{
		{Kind: resolution.ImposedConditionRemoved, Name: "Warded", Reason: "given_blade_ward", Address: address("a")},
		{Kind: resolution.ImposedConditionRemoved, Name: "Blade Ward", Reason: resolution.ConditionReplacedReason, Address: address("b")},
	})

	require.Len(t, ended, 1, "the ending is told and the restart is not")
	require.Equal(t, "Warded", ended[0].Name)
	require.Equal(t, "given_blade_ward", ended[0].Reason)
}
