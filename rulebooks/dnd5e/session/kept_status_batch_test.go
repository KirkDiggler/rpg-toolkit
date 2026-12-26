// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// keptReviewBatch gives to Alice (the seen party) and Bob (the party member
// the cook saw before he stepped behind the door's wall) in one state entry.
// The statuses and consequences are authored on a compiled fixture as in
// TestKeptGivingStateDoesNotSplitAPartyAcrossAnEarlierGrant.
func keptReviewBatch(t *testing.T, remake bool) keptRun {
	t.Helper()
	definition := strings.Replace(keptDamaged, `"cannot":["move"]`, `"advantage":"saves"`, 1)
	if remake {
		definition = strings.Replace(definition, "refused", "starts over", 1)
	}
	s := launchKeptRun(t, definition, "party_in_sight", 0, repeatHall, func(sc *scene) {
		cook := &sc.Monsters[0]
		first := *cook.Options[0].Grants[0].Consequence.ApplyStatus
		second := first
		second.ID, second.To = "second", "the_gone"
		sc.Statuses["second"] = json.RawMessage(strings.Replace(definition, "Held", "Second", 1))
		if remake {
			sc.Statuses["second"] = json.RawMessage(strings.Replace(heldStatus, "Held", "Second", 1))
		}
		wake := encounter.Option{ID: "batch", Say: "It is time.", Success: []encounter.Answer{{Weight: 1, Say: "Take what I give you."}},
			Grants: []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{Recognize: &encounter.Recognition{
				Topic: "batch", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
			}}}}}
		cook.Options = append(cook.Options, wake)
		cook.Behaviors = ordinaryBehavior(fixtureCombatTable())
		cook.Behaviors.Instances[0].Instance.Recipe.States = map[string]machine.State{
			"ready": {Transitions: []machine.Transition{{On: "topic:batch", To: "giving"}}}, "giving": {},
		}
		cook.Outcomes = map[string][]encounter.Consequence{"giving": {{ApplyStatus: &first}, {ApplyStatus: &second}}}
	})
	if remake {
		require.NoError(t, s.speak())
		require.Equal(t, []string{"held"}, keptStatusFacts(t, s, "alice"))
		require.Equal(t, []string{"held"}, keptStatusFacts(t, s, "bob"))
	}
	s.move(t, "bob", hexCell(6, 2), hexCell(6, 3))
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "batch"})
	require.NoError(t, err)
	return s
}

func playedKeptBatchAttacks(t *testing.T, s keptRun) {
	t.Helper()
	for _, tc := range []struct{ actor, target string }{{"alice", "cook"}, {"bob", "carol"}} {
		t.Run(tc.actor+" can attack", func(t *testing.T) {
			_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: tc.actor, Target: tc.target,
				DeclarationID: currentAttackID(t, s.mgr, "sess", tc.actor)})
			require.NoError(t, err)
		})
	}
}

func TestKeptBatchTwoGivingsKeepBothRecords(t *testing.T) {
	s := keptReviewBatch(t, false)
	require.Equal(t, []string{"held"}, keptStatusFacts(t, s, "alice"))
	require.Equal(t, []string{"second"}, keptStatusFacts(t, s, "bob"))
	t.Run("giver stores both records", func(t *testing.T) {
		apps := s.keeperLinks(t, "cook")
		require.Len(t, apps, 2)
		require.ElementsMatch(t, [][]string{{"alice"}, {"bob"}}, [][]string{apps[0].children, apps[1].children})
	})
	playedKeptBatchAttacks(t, s)
}

func TestKeptBatchRemakeIsNotUndoneByLaterOrdinaryGiving(t *testing.T) {
	s := keptReviewBatch(t, true)
	require.Equal(t, []string{"held"}, keptStatusFacts(t, s, "alice"))
	t.Run("dropped benefit stays gone", func(t *testing.T) {
		apps := s.keeperLinks(t, "cook")
		require.Len(t, apps, 1)
		require.Equal(t, []string{"alice"}, apps[0].children)
		require.Equal(t, []string{"second"}, keptStatusFacts(t, s, "bob"))
	})
	playedKeptBatchAttacks(t, s)
}
