// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/stretchr/testify/require"
)

func (s *statusSuite) TestRoundsHalveCanNameTwoDifferentStatusesButNotTheSameOneTwice() {
	for _, tc := range []struct{ name, second, expected string }{
		{"different names", "tea", `"lapse":{"kind":"lapse","params":{"halved_by":["coffee","tea"]}}`},
		{"duplicate name", "coffee", `status: not a status this engine can run: maintenance[2].rounds_halve_when_given: "coffee" is already written at maintenance[1]; write each name once`},
	} {
		s.Run(tc.name, func() {
			doc := strings.Replace(drunkHalvesRounds, `"coffee"}]`, `"coffee"},{"rounds_halve_when_given":"`+tc.second+`"}]`, 1)
			out, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(doc), Until: &status.Until{Rounds: 8}})
			if tc.second == "coffee" {
				var refusal *status.Refusal
				s.Require().ErrorAs(err, &refusal)
				s.Equal("maintenance[2].rounds_halve_when_given", refusal.Path)
				s.EqualError(err, tc.expected)
				return
			}
			s.Require().NoError(err)
			s.Contains(string(out.Library), tc.expected)
		})
	}
}

func (s *statusSuite) TestRoundsAndTurnsHalvingCompileBesideEachOtherBelowTheLine() {
	doc := strings.Replace(drunkHalvesRounds, `"coffee"}]`, `"coffee"},{"turns_halve_when_given":"tea"}]`, 1)
	out, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(doc),
		Until: &status.Until{Rounds: 8, Turns: turns(6)}, AllowUnreleased: true})
	s.Require().NoError(err)
	s.Contains(string(out.Library), `"lapse":{"kind":"lapse","params":{"halved_by":["coffee"]}}`)
	s.Contains(string(out.Library), `"turns":{"kind":"duration","params":{"halved_by":["tea"],"turn_ends":6}}`)
}

func (s *statusSuite) TestRoundAfterGivenRefusesZeroAtTheRoundsKey() {
	doc := strings.Replace(drunkAfterRounds, `"rounds":4`, `"rounds":0`, 1)
	for _, allow := range []bool{false, true} {
		_, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(doc), AllowUnreleased: allow})
		var refusal *status.Refusal
		s.Require().ErrorAs(err, &refusal)
		s.Equal("maintenance[1].ends_after_given.rounds", refusal.Path)
		s.EqualError(err, `status: not a status this engine can run: maintenance[1].ends_after_given.rounds: must be a whole number of one or more, at most 1000, such as 1 or 2`)
	}
}

func TestOnlyTheGiversCupHalvesAKeptStatus(t *testing.T) {
	b := newBenchFor(t, holders)
	compiled, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(drunkKeptByGiver(drunkHalvesRounds)),
		Until: &status.Until{Rounds: 8}})
	require.NoError(t, err)
	var changes []dndevents.StatusRoundCountChangedEvent
	_, err = dndevents.StatusRoundCountChangedTopic.On(b.bus).Subscribe(b.ctx, func(_ context.Context, event dndevents.StatusRoundCountChangedEvent) error {
		changes = append(changes, event)
		return nil
	})
	require.NoError(t, err)
	b.giveFrom("Alice", "Bob", compiled)
	b.told()

	gives("Bob", "Coffee", coffee, 0)(b)
	require.Empty(t, changes, "Bob receives the status but does not keep its count")
	gives("Alice", "Coffee", coffee, 0)(b)
	require.Equal(t, []dndevents.StatusRoundCountChangedEvent{{SubjectID: b.sheets["Alice"].GetID(), ApplicationID: b.apps["Bob|Drunk"],
		Numerator: 1, Denominator: 2, RoundDown: true, Cause: "coffee"}}, changes)
}

func TestRoundCountChangeReportsStatePublishFailureWithoutSendingTheCount(t *testing.T) {
	b := newBenchFor(t, holders)
	doc := strings.Replace(drunkHalvesRounds, `"coffee"`, `"prone"`, 1)
	compiled, err := status.Compile(&status.CompileInput{ID: "drunk", Status: json.RawMessage(doc), Until: &status.Until{Rounds: 8}})
	require.NoError(t, err)
	b.give("Alice", compiled)
	b.told()

	failure := errors.New("state-change observer failed")
	subject := b.sheets["Alice"]
	var stateAttempts, countMessages int
	_, err = dndevents.ConditionStateChangedTopic.On(b.bus).Subscribe(b.ctx, func(_ context.Context, event dndevents.ConditionStateChangedEvent) error {
		if event.MemberID == subject.GetID() && refs.Conditions.LinkedEffects().Equals(event.ConditionRef) {
			stateAttempts++
			return failure
		}
		return nil
	})
	require.NoError(t, err)
	_, err = dndevents.StatusRoundCountChangedTopic.On(b.bus).Subscribe(b.ctx, func(context.Context, dndevents.StatusRoundCountChangedEvent) error {
		countMessages++
		return nil
	})
	require.NoError(t, err)

	err = dndevents.ConditionAppliedTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionAppliedEvent{
		Target: subject, Condition: conditions.NewProneCondition(subject.GetID()),
	})
	require.ErrorIs(t, err, failure, "the lost count request is not silent: the triggering publish fails")
	require.Equal(t, 1, stateAttempts)
	require.Zero(t, countMessages, "the count publish is not attempted after the state publish fails")
}
