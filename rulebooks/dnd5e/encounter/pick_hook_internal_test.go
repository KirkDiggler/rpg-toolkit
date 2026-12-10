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

func TestTheHookMayOnlyNarrowAWordThatPicksAndNeverWidenOneThatDoesNot(t *testing.T) {
	set := pickingSet(t, pickingSender{cards()})
	peeked := handRoutine(dealtRecipe(t, "peeked", nil), cardRow)
	dealt := handRoutine(dealtRecipe(t, "dealt", nil), cardRow)

	_, err := newBehaviorRuntimeFor(dealt, nil, set, "guard-b")
	require.NoError(t, err, "positive first: the word picks and the hook agrees for guard-b")

	// the word says `peeked` never picks; the hook says yes for guard-a: it stays refused,
	// because the runtime decides by the word and an accepted pick would never be carried out.
	_, err = newBehaviorRuntimeFor(peeked, nil, set, "guard-a")
	require.ErrorContains(t, err, `the moment "peeked" is not carried out by cards`)

	// the word says `dealt` picks; the hook refuses it for guard-a, by name, with its reason.
	_, err = newBehaviorRuntimeFor(dealt, nil, set, "guard-a")
	require.ErrorContains(t, err, `the moment "dealt" does not pick for guard-a: he is seated where dealt is not asked`)
	require.ErrorContains(t, err, `behaviors "policy"`)
}

// yesSender is a cards sender whose hook allows every moment for every creature.
type yesSender struct{ cardsSender }

func (yesSender) MomentPicks(string, MemberID) (bool, string) { return true, "" }

// A PICK THE CHECK ACCEPTED IS CARRIED OUT: the check and the runtime agree.
func TestAPickTheCheckAcceptedWithTheHookIsCarriedOutByLand(t *testing.T) {
	in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	in.Senders = []Sender{yesSender{cards()}}
	enc, err := NewEncounter(in)
	require.NoError(t, err, "positive first: the check accepts the pick")
	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "and the runtime answers it")
	require.Equal(t, "wary", stateOf(enc, lGuard))

	// and a creature the hook refuses is refused at setup, not left to fail at the landing.
	in = landSetup(handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	in.Senders = []Sender{refusingSender{cards()}}
	_, err = NewEncounter(in)
	require.ErrorContains(t, err, `the moment "dealt" does not pick for`)
}

// refusingSender is a cards sender whose hook refuses every moment, with no reason.
type refusingSender struct{ cardsSender }

func (refusingSender) MomentPicks(string, MemberID) (bool, string) { return false, "" }

func TestARefusalWithNoReasonEndsCleanly(t *testing.T) {
	set := pickingSet(t, refusingSender{cards()})
	_, err := newBehaviorRuntimeFor(handRoutine(dealtRecipe(t, "dealt", nil), cardRow), nil, set, "guard-a")
	require.Error(t, err)
	require.NotContains(t, err.Error(), "guard-a: ", "no colon with nothing after it")
	require.ErrorContains(t, err, `the moment "dealt" does not pick for guard-a`)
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

func TestWithNoCreatureInHandTheWordAnswersEvenWhenTheSenderHasTheHook(t *testing.T) {
	set := pickingSet(t, pickingSender{cards()})
	_, err := newBehaviorRuntime(handRoutine(dealtRecipe(t, "dealt", nil), cardRow), nil, set)
	require.NoError(t, err, "positive first: no creature in hand (only a test builds a runtime so), so the word answers: dealt picks")
	_, err = newBehaviorRuntime(handRoutine(dealtRecipe(t, "peeked", nil), cardRow), nil, set)
	require.ErrorContains(t, err, `the moment "peeked" is not carried out by cards`)
}
