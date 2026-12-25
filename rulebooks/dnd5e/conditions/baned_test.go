// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

func TestBanedConditionRoundTripAndRegistration(t *testing.T) {
	condition, err := namedFixture(namedFixtureInput{
		Ref: refs.Conditions.Baned(), MemberID: "target-1",
		SourceID:  "bard-a",
		SourceRef: refs.Spells.Bane(),
	})
	require.NoError(t, err)
	require.Equal(t, refs.Conditions.Baned(), condition.Ref())
	require.Equal(t, dnd5eEvents.ConditionAddress{
		MemberID:     "target-1",
		ConditionRef: refs.Conditions.Baned().String(),
		SourceID:     "bard-a",
	}, condition.ConditionAddress())

	raw, err := condition.ToJSON()
	require.NoError(t, err)
	require.NotContains(t, string(raw), "face", "a description carries notation, never a rolled face")

	loaded, err := LoadJSON(raw)
	require.NoError(t, err)
	back, ok := loaded.(*LinkedCondition)
	require.True(t, ok)
	require.Equal(t, condition.ConditionAddress(), back.ConditionAddress())
	require.Equal(t, *refs.Spells.Bane(), back.ConditionOrigin().Ref)

	display, ok := DisplayFor(*refs.Conditions.Baned())
	require.True(t, ok)
	require.Equal(t, BanedName, display.Name)
}

func TestBanedConditionRequiresRecipientAndValidOrigin(t *testing.T) {
	tests := map[string]namedFixtureInput{
		"recipient":  {SourceID: "bard-a", SourceRef: refs.Spells.Bane()},
		"source id":  {MemberID: "target-1", SourceRef: refs.Spells.Bane()},
		"source ref": {MemberID: "target-1", SourceID: "bard-a"},
		"invalid ref": {
			MemberID: "target-1", SourceID: "bard-a", SourceRef: &core.Ref{},
		},
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			input.Ref = refs.Conditions.Baned()
			_, err := namedFixture(input)
			require.Error(t, err)
		})
	}
}
