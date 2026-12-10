// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// THE SITE CHECK ASKS THE SENDER WHO PICKS (rpg-project#1717, slice 27b). A sender's
// moment says by its word whether a step on it may pick; a sender that also answers
// "does moment M pick for creature C?" (the optional hook, as RetiredNumbers is) is
// asked first, per creature, and the word is the answer when it does not. The encounter
// knows no table: it asks, and says the sender's reason in the sender's words.

// pickingSender is a cards sender that says, per creature, whether a moment picks:
// guard-a is seated where `peeked` picks and `dealt` does not; guard-b the other way.
type pickingSender struct{ cardsSender }

func (pickingSender) MomentPicks(moment string, creature MemberID) (bool, string) {
	switch creature {
	case "guard-a":
		if moment == "peeked" {
			return true, ""
		}
		return false, "he is seated where " + moment + " is not asked"
	case "guard-b":
		if moment == "dealt" {
			return true, ""
		}
		return false, "he is seated where " + moment + " is not told to him"
	}

	return true, ""
}

func pickingSet(t *testing.T, sender Sender) SenderSet {
	t.Helper()
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{sender}})
	require.NoError(t, err)

	return set
}

func TestAMomentThePickHookAllowsForACreatureLoadsAndOneItRefusesIsRefusedWithItsReason(t *testing.T) {
	set := pickingSet(t, pickingSender{cards()})
	peeked := handRoutine(dealtRecipe(t, "peeked", nil), cardRow)
	dealt := handRoutine(dealtRecipe(t, "dealt", nil), cardRow)

	// the word says `peeked` never picks; the hook allows it for guard-a: it loads.
	_, err := newBehaviorRuntimeFor(peeked, nil, set, "guard-a")
	require.NoError(t, err, "positive first: a moment the hook allows for this creature loads, whatever its word says")

	// the word says `dealt` picks; the hook refuses it for guard-a, by name, with its reason.
	_, err = newBehaviorRuntimeFor(dealt, nil, set, "guard-a")
	require.ErrorContains(t, err, `the moment "dealt" does not pick for guard-a: he is seated where dealt is not asked`)
	require.ErrorContains(t, err, `behaviors "policy"`)
}

func TestTwoCreaturesOfOneDefinitionSeatedDifferentlyGetDifferentAnswers(t *testing.T) {
	set := pickingSet(t, pickingSender{cards()})
	dealt := handRoutine(dealtRecipe(t, "dealt", nil), cardRow)

	_, err := newBehaviorRuntimeFor(dealt, nil, set, "guard-b")
	require.NoError(t, err, "positive first: the one seated where dealt picks has it")
	_, err = newBehaviorRuntimeFor(dealt, nil, set, "guard-a")
	require.Error(t, err, "and the other, one definition, has it refused")
}

func TestASenderWithoutThePickHookIsAskedByItsWordsAsBefore(t *testing.T) {
	set := withCards(t)
	for _, creature := range []MemberID{"", "guard-a", "guard-b"} {
		_, err := newBehaviorRuntimeFor(handRoutine(dealtRecipe(t, "dealt", nil), cardRow), nil, set, creature)
		require.NoError(t, err, "positive first: its word says dealt picks (%q)", creature)
		_, err = newBehaviorRuntimeFor(handRoutine(dealtRecipe(t, "peeked", nil), cardRow), nil, set, creature)
		require.ErrorContains(t, err, `the moment "peeked" is not carried out by cards`, "and peeked does not (%q)", creature)
	}
}

func TestACreatureNobodyNamesIsJudgedByTheWordEvenWhenTheSenderHasTheHook(t *testing.T) {
	set := pickingSet(t, pickingSender{cards()})
	_, err := newBehaviorRuntime(handRoutine(dealtRecipe(t, "dealt", nil), cardRow), nil, set)
	require.NoError(t, err, "positive first: no creature is known (a save is read), so the word answers: dealt picks")
	_, err = newBehaviorRuntime(handRoutine(dealtRecipe(t, "peeked", nil), cardRow), nil, set)
	require.ErrorContains(t, err, `the moment "peeked" is not carried out by cards`)
}
