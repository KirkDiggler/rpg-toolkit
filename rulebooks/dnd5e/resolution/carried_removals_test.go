// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// The removals an outcome carries are read from wherever it nests a contest or
// a strike (rpg-project#1732).

var carriedAddress = dnd5eEvents.ConditionAddress{MemberID: "hero", ConditionRef: "dnd5e:conditions:linked_effects", SourceID: "hall-1"}

// aRemoval is a contest that took one condition off.
func aRemoval() ContestOutcome {
	return ContestOutcome{Imposed: []ImposedEffect{{Kind: ImposedConditionRemoved, Address: carriedAddress}}}
}

// carries asserts the outcome carries exactly the one removal, at its whole
// address.
func carries(t *testing.T, outcome Outcome) {
	t.Helper()
	got := carriedRemovals(outcome)
	require.Len(t, got, 1, "the removal nested in %T is carried", outcome)
	assert.True(t, got[carriedAddress])
}

func TestAStrikesRetaliationRemovalIsCarried(t *testing.T) {
	retaliation := &RetaliationOutcome{Result: aRemoval()}
	carries(t, StrikeOutcome{Retaliation: retaliation})
}

func TestARetaliationRemovalIsCarriedInASequenceStep(t *testing.T) {
	carries(t, SequenceOutcome{Steps: []SequenceStepOutcome{
		{Strike: StrikeOutcome{Retaliation: &RetaliationOutcome{Result: aRemoval()}}},
	}})
}

func TestARetaliationRemovalIsCarriedOnACastTargetsAttack(t *testing.T) {
	attack := StrikeOutcome{Retaliation: &RetaliationOutcome{Result: aRemoval()}}
	carries(t, CastOutcome{Targets: []CastTargetOutcome{{Attack: &attack}}})
}

func TestAMovementReactionsStrikeRemovalIsCarried(t *testing.T) {
	carries(t, MovementOutcome{Reactions: []ReactionOutcome{
		{Struck: StrikeOutcome{Conditions: []ConditionOutcome{{Contest: ptr(aRemoval())}}}},
	}})
	carries(t, MovementOutcome{Reactions: []ReactionOutcome{
		{Struck: StrikeOutcome{Retaliation: &RetaliationOutcome{Result: aRemoval()}}},
	}})
}

func ptr[T any](v T) *T { return &v }

// probeOutcome (world_test.go) is an outcome the function was never taught.
func TestEveryOutcomeTypeIsKnownToTheCarriedRemovalsReader(t *testing.T) {
	for _, outcomeType := range outcomeTypes {
		outcome, ok := reflect.New(outcomeType).Elem().Interface().(Outcome)
		require.True(t, ok, "%s is an outcome", outcomeType.Name())
		assert.True(t, carriedIn(outcome, map[dnd5eEvents.ConditionAddress]bool{}),
			"%s has no case in carriedIn: say whether it carries removals", outcomeType.Name())
	}
}

func TestAnOutcomeTheReaderWasNeverTaughtIsNotKnown(t *testing.T) {
	assert.True(t, carriedIn(SaveOutcome{}, map[dnd5eEvents.ConditionAddress]bool{}), "a type it was taught reads as known")
	assert.False(t, carriedIn(probeOutcome{}, map[dnd5eEvents.ConditionAddress]bool{}),
		"an outcome type with no case reads as unknown, so the test above fails for it")
}

// One status on one holder is one ending, whichever of its two records the
// removal names: the contest removes the owner's record, the damage that hurt
// the holder removes the member's own, and the holder's two addresses are the
// same ending. The same application on another holder is another ending.
func TestOneStatusOnOneHolderIsOneEndingWhicheverRecordNamesIt(t *testing.T) {
	linked := "dnd5e:conditions:linked_effects"
	owner := dnd5eEvents.ConditionAddress{MemberID: "hero", ConditionRef: linked, SourceID: `["coordinator","cursed:hero"]`}
	member := dnd5eEvents.ConditionAddress{MemberID: "hero", ConditionRef: linked, SourceID: `["recipient","cursed:hero"]`}
	keeper := dnd5eEvents.ConditionAddress{MemberID: "bard", ConditionRef: linked, SourceID: `["coordinator","cursed:hero"]`}
	other := dnd5eEvents.ConditionAddress{MemberID: "hero", ConditionRef: linked, SourceID: `["recipient","cursed:bard"]`}
	names := &endedNames{linked: map[dnd5eEvents.ConditionAddress]heldLinked{
		owner:  {name: "Cursed", application: "cursed:hero"},
		member: {name: "Cursed", application: "cursed:hero"},
		keeper: {name: "Cursed", application: "cursed:hero"},
		other:  {name: "Cursed", application: "cursed:bard"},
	}}

	assert.Equal(t, names.endingOf(owner), names.endingOf(member), "the holder's two records are one ending")
	assert.NotEqual(t, names.endingOf(owner), names.endingOf(keeper), "the same application on another holder is another ending")
	assert.NotEqual(t, names.endingOf(owner), names.endingOf(other), "another application on the holder is another ending")
}
