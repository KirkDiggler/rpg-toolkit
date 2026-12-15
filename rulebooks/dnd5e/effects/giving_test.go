// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/stretchr/testify/require"
)

func bindGivingTestPart(t *testing.T, declaration PartDeclaration) *BindPartOutput {
	t.Helper()
	out, err := BindPart(&BindPartInput{Declaration: declaration, Ref: sayRef,
		HolderID: "holder", ApplicationID: "application-1", DisplayName: "Said",
		Origin: dndevents.ConditionOrigin{Ref: core.Ref{Module: "example", Type: "features", ID: "said"}, EntityID: "holder"},
		Owner:  sayOwner(), Address: sayOwner()})
	require.NoError(t, err)
	return out
}

func TestGivingWithoutAnAttachmentReachesEveryPartThatReactsToGivings(t *testing.T) {
	for _, tc := range []struct {
		name, params string
		kind         generic.KindName
		first, next  generic.Snapshot
		end          string
		message      dndevents.StatusRoundCountChangedEvent
		messages     int
	}{
		{name: "ends_when_given", kind: KindEndWhenGiven, params: `{"given":"coffee"}`, end: "given_coffee"},
		{name: "ends_after_given_turns", kind: KindEndAfterGiven, params: `{"given":"coffee","turns":4}`,
			first: generic.Snapshot{State: partStateCounting, Bag: machine.Bag{keyRemaining: 4}},
			next:  generic.Snapshot{State: partStateCounting, Bag: machine.Bag{keyRemaining: 3}}},
		{name: "ends_after_given_rounds", kind: KindEndAfterGiven, params: `{"given":"coffee","rounds":4}`,
			first: generic.Snapshot{State: partStateCounting, Bag: machine.Bag{}}, next: generic.Snapshot{State: partStateCounting, Bag: machine.Bag{}},
			message: dndevents.StatusRoundCountChangedEvent{SubjectID: "holder", ApplicationID: "application-1", CountName: "p", Rounds: 4}, messages: 1},
		{name: "turns_halve_when_given", kind: KindDuration, params: `{"turn_ends":8,"halved_by":["coffee"]}`,
			first: generic.Snapshot{State: partStateActive, Bag: machine.Bag{keyRemaining: 4}},
			next:  generic.Snapshot{State: partStateActive, Bag: machine.Bag{keyRemaining: 2}}},
		{name: "rounds_halve_when_given", kind: KindLapse, params: `{"halved_by":["coffee"]}`,
			first:   generic.Snapshot{State: partStateActive, Bag: machine.Bag{keyHalving: "coffee"}},
			next:    generic.Snapshot{State: partStateActive, Bag: machine.Bag{keyHalving: "coffee"}},
			message: dndevents.StatusRoundCountChangedEvent{SubjectID: "holder", ApplicationID: "application-1", Numerator: 1, Denominator: 2, RoundDown: true, Cause: "coffee"}, messages: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, bus := context.Background(), events.NewEventBus()
			bound := bindGivingTestPart(t, partOf("p", tc.kind, tc.params))
			var ends []string
			var messages []dndevents.StatusRoundCountChangedEvent
			var a *generic.Assembly
			a, err := generic.Assemble(generic.AssemblyInput{Key: "application-1", Parts: []generic.PartInput{bound.Part},
				Lifecycle: generic.AssemblyLifecycle{
					End: func(_ context.Context, _ events.EventBus, e generic.AssemblyEnd) error {
						ends = append(ends, e.Reason)
						return nil
					},
					Changed: func(_ context.Context, _ events.EventBus, e generic.AssemblyChange) error {
						if bound.RoundCountChange != nil {
							if msg, ok := bound.RoundCountChange(a.Snapshot().Parts[e.PartKey]); ok {
								messages = append(messages, msg)
							}
						}
						return nil
					},
				}})
			require.NoError(t, err)
			require.NoError(t, a.Apply(ctx, bus))
			t.Cleanup(func() { require.NoError(t, a.Remove(ctx, bus)) })
			applied := 0
			_, err = dndevents.ConditionAppliedTopic.On(bus).Subscribe(ctx, func(context.Context, dndevents.ConditionAppliedEvent) error {
				applied++
				return nil
			})
			require.NoError(t, err)
			give := func(member, name string) {
				t.Helper()
				require.NoError(t, dndevents.ConditionGivenTopic.On(bus).Publish(ctx, dndevents.ConditionGivenEvent{MemberID: member, ConditionID: name}))
				require.Zero(t, applied, "a giving without an attachment never reaches application subscribers")
			}

			initial := a.Snapshot().Parts["p"]
			give("other", "coffee")
			give("holder", "tea")
			require.Equal(t, initial, a.Snapshot().Parts["p"])
			require.Empty(t, ends)
			require.Empty(t, messages)

			give("holder", "coffee")
			if tc.end != "" {
				require.Equal(t, []string{tc.end}, ends)
				return
			}
			require.Equal(t, tc.first, a.Snapshot().Parts["p"])
			if tc.messages > 0 {
				require.Equal(t, []dndevents.StatusRoundCountChangedEvent{tc.message}, messages)
			}
			if tc.name == "ends_after_given_turns" {
				require.NoError(t, dndevents.TurnEndTopic.On(bus).Publish(ctx, dndevents.TurnEndEvent{SubjectID: "holder"}))
			}
			give("holder", "coffee")
			require.Equal(t, tc.next, a.Snapshot().Parts["p"])
			require.Len(t, messages, tc.messages)
			for _, msg := range messages {
				require.Equal(t, tc.message, msg)
			}
			require.Empty(t, ends)
		})
	}
}

func TestEveryBoundGivingTransitionHasATransportTwin(t *testing.T) {
	// sayings plus these parameter variants bind every registered part kind,
	// including the optional giving transitions of duration and lapse.
	byKind := map[generic.KindName][]PartDeclaration{}
	for _, row := range sayings() {
		byKind[row.part.Kind] = append(byKind[row.part.Kind], row.part)
	}
	for _, declaration := range []PartDeclaration{
		partOf("p", KindDuration, `{"turn_ends":8,"halved_by":["coffee","tea"]}`),
		partOf("p", KindLapse, `{"halved_by":["coffee","tea"]}`),
		partOf("p", KindEndAfterGiven, `{"given":"coffee","rounds":4}`),
	} {
		byKind[declaration.Kind] = append(byKind[declaration.Kind], declaration)
	}
	for kind, definition := range kindTable {
		if definition.part == nil {
			continue
		}
		t.Run(string(kind), func(t *testing.T) {
			require.NotEmpty(t, byKind[kind], "bind every kind so any part that reacts to a giving is checked")
			for _, declaration := range byKind[kind] {
				for name, state := range bindGivingTestPart(t, declaration).Part.Compose.Recipe.States {
					var logical, twins []machine.Transition
					for _, transition := range state.Transitions {
						switch transition.On {
						case BeatConditionGiven:
							transition.On = beatConditionGivenWithoutAttachment
							logical = append(logical, transition)
						case beatConditionGivenWithoutAttachment:
							twins = append(twins, transition)
						}
					}
					require.Equal(t, logical, twins, "state %s, params %s", name, declaration.Params)
				}
			}
		})
	}
}
