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

// An ability's record, a player's activation and a creature's alike
// ([activationInput]), leaves a removal a told break carries to the break:
// the status an ability ends that concentration keeps up is in the break's
// removals once, and in the activation's results not at all. The creature's
// path reaches no door with a released word today (no ability a creature uses
// gives a condition a status can end by name), so this is proven at the
// function both paths call.
func TestAnAbilitysRecordLeavesTheRemovalToTheBreakThatTellsIt(t *testing.T) {
	address := dnd5eEvents.ConditionAddress{MemberID: "orc", ConditionRef: "dnd5e:conditions:linked-effects", SourceID: "status:orc:song"}
	effects := []resolution.ActivationEffect{
		{Kind: resolution.EffectConditionRemoved, Name: "Song", Address: address, Reason: "given_dodging"},
		{Kind: resolution.EffectConditionApplied, Name: "Dodging", Address: dnd5eEvents.ConditionAddress{MemberID: "orc", ConditionRef: "dnd5e:conditions:dodging"}},
	}
	ability := encounter.ActivationIdentity{Ref: "dnd5e:combat_abilities:dodge", Name: "Dodge"}
	plain := activationInput("orc", "", ability, activationResults(effects), nil, concentration{})
	require.Len(t, plain.Results, 2, "with no break the activation tells both of its own results")

	broken := concentration{Breaks: []encounter.ConcentrationBreak{{
		Caster: "orc", Reason: "given_dodging",
		Removed: []encounter.ActivationResult{{
			Kind: encounter.ResultConditionRemoved, Name: "Song", Reason: "given_dodging",
			Address: &encounter.ConditionAddress{MemberID: "orc", ConditionKey: encounter.ConditionKey{ConditionRef: address.ConditionRef, SourceID: address.SourceID}},
		}},
	}}}
	got := activationInput("orc", "", ability, activationResults(effects), nil, broken)

	require.Len(t, got.Results, 1, "the removal the break tells is left out of the results")
	require.Equal(t, "Dodging", got.Results[0].Name, "the activation still tells its own application")
	require.Equal(t, broken.Breaks, got.ConcentrationBreaks, "and carries the break, which tells the removal")
}
