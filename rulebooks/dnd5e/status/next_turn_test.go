// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"testing"

	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/stretchr/testify/require"
)

func watchNextTurn(b *bench, requests *[]dndevents.NextTurnAwaitedEvent) {
	b.t.Helper()
	_, err := dndevents.NextTurnAwaitedTopic.On(b.bus).Subscribe(b.ctx, func(_ context.Context, event dndevents.NextTurnAwaitedEvent) error {
		*requests = append(*requests, event)
		return nil
	})
	require.NoError(b.t, err)
}

func shakenLapse(b *bench) dndevents.StatusLapsedEvent {
	return dndevents.StatusLapsedEvent{SubjectID: "alice", ApplicationID: b.apps["Alice|Shaken"], CountName: "ends-0"}
}

func giveShaken(b *bench) { gives("Alice", "Shaken", shaken, 0)(b) }

func checkNextTurnEnd(b *bench) {
	b.t.Helper()
	require.Empty(b.t, b.sheets["Alice"].GetConditions(), "both records of the giving are gone")
	require.NotEmpty(b.t, b.removals)
	for _, removal := range b.removals {
		require.Equal(b.t, b.apps["Alice|Shaken"], removal.ApplicationID)
		require.Equal(b.t, "next_turn", removal.Reason)
	}
	require.NoError(b.t, b.binding.CheckComplete())
}

func TestNextTurnAnnouncesOnceOnAttach(t *testing.T) {
	b := newBenchFor(t, holders)
	var requests []dndevents.NextTurnAwaitedEvent
	watchNextTurn(b, &requests)
	giveShaken(b)
	require.Equal(t, []dndevents.NextTurnAwaitedEvent{{SubjectID: "alice", ApplicationID: b.apps["Alice|Shaken"], CountName: "ends-0"}}, requests)
}

func TestNextTurnAnnouncesAgainOnlyWhenTheHoldersFightEnds(t *testing.T) {
	b := newBenchFor(t, holders)
	giveShaken(b)
	var requests []dndevents.NextTurnAwaitedEvent
	watchNextTurn(b, &requests)
	fightEnds("Bob")(b)
	require.Empty(t, requests)
	fightEnds("Alice")(b)
	want := dndevents.NextTurnAwaitedEvent{SubjectID: "alice", ApplicationID: b.apps["Alice|Shaken"], CountName: "ends-0"}
	require.Equal(t, []dndevents.NextTurnAwaitedEvent{want}, requests)
	fightEnds("Alice")(b)
	require.Equal(t, []dndevents.NextTurnAwaitedEvent{want, want}, requests, "every such boundary while still held")
}

func TestNextTurnEndsOnlyOnItsOwnNamedLapse(t *testing.T) {
	b := newBenchFor(t, holders)
	giveShaken(b)
	wanted := shakenLapse(b)
	for _, tc := range []struct {
		name  string
		event dndevents.StatusLapsedEvent
	}{
		{"other application", dndevents.StatusLapsedEvent{SubjectID: "alice", ApplicationID: "another-giving", CountName: "ends-0"}},
		{"other count", dndevents.StatusLapsedEvent{SubjectID: "alice", ApplicationID: wanted.ApplicationID, CountName: "ends-1"}},
		{"giver count", dndevents.StatusLapsedEvent{SubjectID: "alice", ApplicationID: wanted.ApplicationID}},
		{"other holder", dndevents.StatusLapsedEvent{SubjectID: "bob", ApplicationID: wanted.ApplicationID, CountName: "ends-0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, tc.event))
			require.Len(t, b.sheets["Alice"].GetConditions(), 2)
			require.Empty(t, b.removals)
		})
	}
	b.publish(dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, wanted))
	checkNextTurnEnd(b)
}

func TestNextTurnStillEndsOnTurnStartAndLateLapseIsHarmless(t *testing.T) {
	b := newBenchFor(t, holders)
	giveShaken(b)
	var requests []dndevents.NextTurnAwaitedEvent
	watchNextTurn(b, &requests)
	b.publish(dndevents.TurnStartTopic.On(b.bus).Publish(b.ctx, dndevents.TurnStartEvent{SubjectID: "alice"}))
	checkNextTurnEnd(b)
	n := len(b.removals)
	b.publish(dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, shakenLapse(b)))
	b.publish(dndevents.CombatEndTopic.On(b.bus).Publish(b.ctx, dndevents.CombatEndEvent{SubjectID: "alice"}))
	require.Len(t, b.removals, n, "neither event ends the already-ended giving again")
	require.Empty(t, requests, "a fight ending cannot renew a wait after the status ended")
}

func TestNextTurnRestoresSilentlyAndStillEndsBothWays(t *testing.T) {
	for _, road := range []string{"turn start", "named lapse"} {
		t.Run(road, func(t *testing.T) {
			b := newBenchFor(t, holders)
			giveShaken(b)
			var requests []dndevents.NextTurnAwaitedEvent
			savedBeforeAttach("Alice", func(b *bench) { watchNextTurn(b, &requests) })(b)
			require.Empty(t, requests, "loading and reattaching an active part is not a new giving")
			if road == "turn start" {
				b.publish(dndevents.TurnStartTopic.On(b.bus).Publish(b.ctx, dndevents.TurnStartEvent{SubjectID: "alice"}))
			} else {
				b.publish(dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, shakenLapse(b)))
			}
			checkNextTurnEnd(b)
		})
	}
}

func TestOtherEndOnPartsDoNotAnnounceOrReactToTheNamedLapse(t *testing.T) {
	for _, word := range []string{"rest", "damaged"} {
		t.Run(word, func(t *testing.T) {
			b := newBenchFor(t, holders)
			var requests []dndevents.NextTurnAwaitedEvent
			watchNextTurn(b, &requests)
			gives("Alice", "Shaken", `{"name":"Shaken","maintenance":[{"ends_on":"`+word+`"}]}`, 0)(b)
			fightEnds("Alice")(b)
			b.publish(dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, shakenLapse(b)))
			require.Empty(t, requests)
			require.Len(t, b.sheets["Alice"].GetConditions(), 2)
			require.Empty(t, b.removals)
		})
	}
}

func TestNextTurnWithoutAConsumerStillNeedsTheHoldersTurn(t *testing.T) {
	// Keep world time for an ordinary round count, not for the new topic.
	b := newBenchFor(t, holders)
	keepWorldTime(b)
	roundGiving(drunkPlainDoc, 1)(b)
	giveShaken(b)
	worldRounds(1, "rounds_passed")(b)
	require.Len(t, b.sheets["Alice"].GetConditions(), 2, "Drunk lapses but Shaken still holds outside a fight")
	roundMessages(0)(b)

	b.publish(dndevents.CombatStartTopic.On(b.bus).Publish(b.ctx, dndevents.CombatStartEvent{SubjectID: "alice"}))
	turnStarts("Bob")(b)
	turnEnds("Alice")(b)
	require.Len(t, b.sheets["Alice"].GetConditions(), 2, "neither another turn nor her turn ending satisfies it")
	b.publish(dndevents.TurnStartTopic.On(b.bus).Publish(b.ctx, dndevents.TurnStartEvent{SubjectID: "alice"}))
	checkNextTurnEnd(b)
}

func TestStoryNextTurnAwaitsItsOwnCount(t *testing.T) {
	var requests []dndevents.NextTurnAwaitedEvent
	runStory(t, "next_turn_awaits_its_own_count", "Shaken awaits its holder's next turn, and a lapse of its own count can end it instead.",
		func(b *bench) { watchNextTurn(b, &requests) }, giveShaken,
		func(b *bench) {
			require.Len(t, requests, 1)
			e := requests[0]
			b.say(0, "Shaken says it waits for %s's next turn.", b.ids[e.SubjectID])
			b.say(0, "World time announces the %s count on %s is up.", e.CountName, b.ids[e.SubjectID])
			b.publish(dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, dndevents.StatusLapsedEvent{
				SubjectID: e.SubjectID, ApplicationID: e.ApplicationID, CountName: e.CountName,
			}))
			checkNextTurnEnd(b)
			b.told()
		},
	)
}
