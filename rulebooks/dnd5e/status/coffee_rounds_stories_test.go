// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/stretchr/testify/require"
)

const (
	drunkAfterRounds  = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","rounds":4}}],"again":"refused"}`
	drunkHalvesRounds = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"rounds_halve_when_given":"coffee"}],"again":"refused"}`
	drunkBothRounds   = `{"name":"Drunk","changes":[{"disadvantage":"saves"},{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","rounds":4}},{"rounds_halve_when_given":"coffee"}],"again":"refused"}`
)

type storyRoundKey struct{ holder, application, count string }

type storyRoundClock struct {
	bench    *bench
	now      int
	due      map[storyRoundKey]int
	messages int
}

func keepWorldTime(b *bench) {
	b.clock = &storyRoundClock{bench: b, due: map[storyRoundKey]int{}}
	b.clock.watch()
}

func (c *storyRoundClock) watch() {
	b := c.bench
	_, err := dndevents.StatusRoundCountChangedTopic.On(b.bus).Subscribe(b.ctx, func(_ context.Context, e dndevents.StatusRoundCountChangedEvent) error {
		c.messages++
		key := storyRoundKey{holder: e.SubjectID, application: e.ApplicationID, count: e.CountName}
		require.Contains(b.t, b.ids, key.holder)
		require.Contains(b.t, b.apps, b.ids[key.holder]+"|Drunk", "the message names a recorded holder")
		require.Equal(b.t, b.apps[b.ids[key.holder]+"|Drunk"], key.application)
		if e.Rounds > 0 {
			require.NotEmpty(b.t, key.count)
			require.Zero(b.t, e.Numerator)
			require.Zero(b.t, e.Denominator)
			require.False(b.t, e.RoundDown)
			require.Empty(b.t, e.Cause)
			c.arm(key, e.Rounds)
			return nil
		}
		require.Empty(b.t, key.count, "only the giver's count halves")
		require.Equal(b.t, 1, e.Numerator)
		require.Equal(b.t, 2, e.Denominator)
		require.True(b.t, e.RoundDown)
		require.Equal(b.t, "coffee", e.Cause)
		due, ok := c.due[key]
		require.True(b.t, ok, "a scale must name an armed count")
		before := due - c.now
		after := before * e.Numerator / e.Denominator
		b.say(1, "World time scales the %s on %s from %d to %d.", key.words(), b.ids[key.holder], before, after)
		c.due[key] = c.now + after
		if after == 0 {
			c.lapse(key, e.Cause, "given_"+e.Cause)
		}
		return nil
	})
	require.NoError(b.t, err)
}

func (key storyRoundKey) words() string {
	if key.count == "" {
		return "giver's count"
	}
	return key.count + " count"
}

func (c *storyRoundClock) arm(key storyRoundKey, n int) {
	b := c.bench
	require.NotContains(b.t, c.due, key, "a count begins once")
	c.due[key] = c.now + n
	b.say(1, "World time arms the %s on %s for %d rounds.", key.words(), b.ids[key.holder], n)
}

func (c *storyRoundClock) lapse(key storyRoundKey, cause, wantReason string) {
	b := c.bench
	before := len(b.removals)
	b.publish(dndevents.StatusLapsedTopic.On(b.bus).Publish(b.ctx, dndevents.StatusLapsedEvent{
		SubjectID: key.holder, ApplicationID: key.application, CountName: key.count, Cause: cause,
	}))
	if wantReason == "" {
		require.Len(b.t, b.removals, before, "a mismatched or premature lapse must not end anything")
		return
	}
	delete(c.due, key)
	b.say(1, "World time announces the %s on %s is up.", key.words(), b.ids[key.holder])
	var reasons []string
	for _, removed := range b.removals[before:] {
		if removed.ApplicationID == key.application {
			reasons = append(reasons, removed.Reason)
		}
	}
	require.NotEmpty(b.t, reasons, "the correct lapse ends its application")
	for _, got := range reasons {
		require.Equal(b.t, wantReason, got)
	}
}

func roundGiving(doc string, n int) step {
	return func(b *bench) {
		gives("Alice", "Drunk", doc, n)(b)
		if n > 0 {
			b.clock.arm(storyRoundKey{"alice", b.apps["Alice|Drunk"], ""}, n)
		}
	}
}

func worldRounds(n int, wantReason string) step {
	return func(b *bench) {
		if n == 1 {
			b.say(0, "One round of world time passes.")
		} else {
			b.say(0, "%d rounds of world time pass.", n)
		}
		b.clock.now += n
		var due []storyRoundKey
		for key, at := range b.clock.due {
			if at <= b.clock.now {
				due = append(due, key)
			}
		}
		if wantReason != "" {
			require.Len(b.t, due, 1, "exactly one timer should be due")
			b.clock.lapse(due[0], "", wantReason)
		} else {
			require.Empty(b.t, due, "no timer should be due yet")
		}
		b.told()
	}
}

func roundMessages(want int) step {
	return func(b *bench) {
		require.Equal(b.t, want, b.clock.messages, "one message per qualifying change, no messages on load")
	}
}

func strayLapses(b *bench) {
	id := b.apps["Alice|Drunk"]
	b.say(0, "World time presents lapses for the wrong holder, application, and counts.")
	for _, key := range []storyRoundKey{{"bob", id, "after-given"}, {"alice", "another-giving", "after-given"}, {"alice", id, "unknown-count"}, {"alice", id, ""}} {
		b.clock.lapse(key, "", "")
	}
	b.told()
}

func TestNamedLapseDoesNotEndAGiversRoundCount(t *testing.T) {
	b := newBenchFor(t, holders)
	keepWorldTime(b)
	roundGiving(drunkPlainDoc, 4)(b)
	// The unconfigured lapse stays the same stored part, not a configured
	// halving with a (possibly empty) extra saved field.
	sheet, err := b.sheets["Alice"].ToData()
	require.NoError(t, err)
	var pinned bool
	for _, raw := range sheet.Conditions {
		var record conditions.LinkedConditionData
		require.NoError(t, json.Unmarshal(raw, &record))
		if record.Role != conditions.LinkedCoordinator {
			continue
		}
		for _, part := range record.Bindings.Parts {
			if part.Key != "lapse" {
				continue
			}
			require.Empty(t, part.Params)
			snapshot, err := json.Marshal(record.Runtime.Parts.Parts["lapse"])
			require.NoError(t, err)
			require.Equal(t, `{"state":"active","bag":{}}`, string(snapshot))
			pinned = true
		}
	}
	require.True(t, pinned, "the sheet saved the legacy lapse")
	id := b.apps["Alice|Drunk"]
	b.clock.lapse(storyRoundKey{"alice", id, "after-given"}, "", "")
	worldRounds(4, "rounds_passed")(b)
}

func TestStoryCoffeeRoundCounts(t *testing.T) {
	coffeeFor := func(who string) step { return gives(who, "Coffee", coffee, 0) }
	for _, tc := range []struct {
		name, title string
		steps       []step
	}{
		{"four_rounds_after_coffee", "Drunk ends four rounds of world time after coffee, not on anybody's turns.", []step{
			roundGiving(drunkAfterRounds, 0), worldRounds(10, ""), coffeeFor("Alice"), roundMessages(1), strayLapses,
			turnEnds("Alice"), turnEnds("Alice"), turnEnds("Alice"), turnEnds("Alice"),
			worldRounds(3, ""), worldRounds(1, "rounds_after_given_coffee"),
		}},
		{"no_coffee_no_round_count", "The coffee never comes: no count begins, and a rest ends Drunk.", []step{
			roundGiving(drunkAfterRounds, 0), func(b *bench) { b.clock.lapse(storyRoundKey{"alice", b.apps["Alice|Drunk"], "after-given"}, "", "") },
			worldRounds(20, ""), roundMessages(0), rests("Alice"),
		}},
		{"a_second_cup_does_not_restart_rounds", "A second cup does not restart the four rounds after the first cup.", []step{
			roundGiving(drunkAfterRounds, 0), coffeeFor("Alice"), worldRounds(2, ""), coffeeFor("Alice"), roundMessages(1), worldRounds(2, "rounds_after_given_coffee"),
		}},
		{"rounds_after_coffee_through_save", "Saving and loading preserves both waiting and counting, without sending another message.", []step{
			roundGiving(drunkAfterRounds, 0), saved("Alice"), roundMessages(0), coffeeFor("Alice"), worldRounds(1, ""), saved("Alice"),
			roundMessages(1), coffeeFor("Alice"), roundMessages(1), worldRounds(3, "rounds_after_given_coffee"),
		}},
		{"each_cup_halves_the_rounds_again", "Every cup halves what is left: eight, four, two, one, then none.", []step{
			roundGiving(drunkHalvesRounds, 8), coffeeFor("Alice"), roundMessages(1), coffeeFor("Alice"), roundMessages(2),
			saved("Alice"), roundMessages(2), coffeeFor("Alice"), roundMessages(3), coffeeFor("Alice"), roundMessages(4),
		}},
		{"no_rounds_to_halve", "Coffee has nothing to halve when the giver set no rounds.", []step{
			roundGiving(drunkHalvesRounds, 0), coffeeFor("Alice"), roundMessages(0), rests("Alice"),
		}},
		{"drunk_both_round_counts", "The coffee starts four rounds and halves the five rounds left of the giver's count; the two counts are separate.", []step{
			roundGiving(drunkBothRounds, 6), worldRounds(1, ""), coffeeFor("Alice"), roundMessages(2),
			func(b *bench) { b.clock.lapse(storyRoundKey{"alice", b.apps["Alice|Drunk"], "unknown-count"}, "", "") },
			worldRounds(2, "rounds_passed"),
		}},
		{"the_keeper_starts_the_round_count", "It is the keeper's coffee, not the receiver's, that starts a kept giving's count.", []step{
			givesFrom("Alice", "Bob", "Drunk", strings.Replace(drunkAfterRounds, `"name":"Drunk"`, `"name":"Drunk","kept_by":"giver"`, 1)),
			func(b *bench) { b.apps["Alice|Drunk"] = b.apps["Bob|Drunk"] },
			coffeeFor("Bob"), roundMessages(0), coffeeFor("Alice"), roundMessages(1), worldRounds(4, "rounds_after_given_coffee"),
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runStory(t, tc.name, tc.title, append([]step{keepWorldTime}, tc.steps...)...)
		})
	}
}
