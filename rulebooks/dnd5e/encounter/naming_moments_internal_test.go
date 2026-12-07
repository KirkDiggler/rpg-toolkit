// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// naming_moments_internal_test.go holds S6b-3 of the one-door story
// (rpg-project#1583): the site's load check, the public behaviour check and
// bind read ONE set of naming moments, the senders' ([SenderSet.namingMoments]).

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

func notedGuard() *machine.Guard {
	return &machine.Guard{Fact: &machine.FactLeaf{Name: "noted:cheat", Op: machine.OpEq, Value: true}}
}

func TestTheThreeChecksAgreeOnAGuardReadOnASendersMoment(t *testing.T) {
	for name, tc := range map[string]struct {
		moment  machine.Beat
		senders []Sender
		refused bool
	}{
		"a naming moment":                   {"dealt", []Sender{cards()}, false},
		"a moment that names nobody":        {"tallied", []Sender{cards()}, true},
		"a naming moment, no senders given": {"dealt", nil, true},
	} {
		t.Run(name, func(t *testing.T) {
			// THE LOAD CHECK
			refusal, _ := GuardWordsRefusalWith(&GuardWordsInput{On: tc.moment, Guard: notedGuard(), Senders: tc.senders})
			require.Equal(t, tc.refused, refusal != "", "load check: %q", refusal)

			// THE PUBLIC CHECK, and BIND, over the same routine.
			recipe := dealtRecipe(t, tc.moment, notedGuard())
			_, err := CheckBehaviors(&CheckBehaviorsInput{Behaviors: *handRoutine(recipe, cardRow), Senders: tc.senders})
			require.Equal(t, tc.refused, err != nil, "public check: %v", err)

			in := landSetup(handRoutine(recipe, cardRow))
			in.Senders = tc.senders
			_, err = NewEncounter(in)
			require.Equal(t, tc.refused, err != nil, "bind: %v", err)

			// THE SAME ROUTINE with a state outcome about the one named: the
			// state it enters is `wary`, entered on that moment only.
			_, err = CheckBehaviors(&CheckBehaviorsInput{Behaviors: *handRoutine(recipe, cardRow), Outcomes: barred(), Senders: tc.senders})
			require.Equal(t, tc.refused, err != nil, "public check, with an outcome: %v", err)
			in = landSetup(handRoutine(recipe, cardRow))
			in.Senders = tc.senders
			for i := range in.Members {
				if in.Members[i].ID == lGuard {
					in.Members[i].Outcomes = barred()
				}
			}
			_, err = NewEncounter(in)
			require.Equal(t, tc.refused, err != nil, "bind, with an outcome: %v", err)
		})
	}
}

// The sentence for a moment that names nobody lists the senders' naming
// moments too, when senders are in play.
func TestTheRefusalListsASendersNamingMomentsWhenSendersArePlayed(t *testing.T) {
	refusal, _ := GuardWordsRefusalWith(&GuardWordsInput{On: "tallied", Guard: notedGuard(), Senders: []Sender{cards()}})
	require.Contains(t, refusal, "`noted:cheat` asks about the one this beat is about, and `tallied` is about nobody: it is read on ")
	require.Contains(t, refusal, "approached, dealt, peeked and shown", "the world's beats, then the sender's naming moments")

	plain, _ := GuardWordsRefusalAt("tallied", notedGuard())
	require.NotContains(t, plain, "dealt", "no senders: the old sentence")
}

func TestAStateOutcomeOnASendersNamingMomentIsAcceptedByThePublicCheckAsBySeating(t *testing.T) {
	routine := handRoutine(dealtRecipe(t, "dealt", nil), cardRow)
	_, err := CheckBehaviors(&CheckBehaviorsInput{Behaviors: *routine, Outcomes: barred(), Senders: []Sender{cards()}})
	require.NoError(t, err, "positive first: the state is entered on a moment that names the one it is about")

	guard := MemberInput{ID: lGuard, Kind: KindMonster, Faction: postedGarrison, Behaviors: routine, Outcomes: barred()}
	in := landSetup(routine)
	in.Members = append(in.Members[:0:0], in.Members...)
	for i := range in.Members {
		if in.Members[i].ID == lGuard {
			in.Members[i].Outcomes = guard.Outcomes
		}
	}
	_, err = NewEncounter(in)
	require.NoError(t, err, "seating accepts the same")

	_, err = CheckBehaviors(&CheckBehaviorsInput{Behaviors: *routine, Outcomes: barred()})
	require.Error(t, err, "no senders: the moment is nobody's, and the check says so")

	plain := handRoutine(dealtRecipe(t, "tallied", nil), cardRow)
	_, err = CheckBehaviors(&CheckBehaviorsInput{Behaviors: *plain, Outcomes: barred(), Senders: []Sender{cards()}})
	require.Error(t, err, "a moment that names nobody")
	require.ErrorContains(t, err, "which names nobody: it is read on ")
	require.ErrorContains(t, err, "approached, dealt, peeked and shown", "the sentence lists the sender's naming moments after the world's")

	_, err = CheckBehaviors(&CheckBehaviorsInput{Behaviors: *plain, Outcomes: barred()})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "dealt", "no senders: the world's beats only")
}
