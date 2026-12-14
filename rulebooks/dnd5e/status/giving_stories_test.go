// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/stretchr/testify/require"
)

func publishGiving(b *bench, who, id string) {
	b.publish(dndevents.ConditionGivenTopic.On(b.bus).Publish(b.ctx, dndevents.ConditionGivenEvent{
		MemberID: b.sheets[who].GetID(), ConditionID: id,
	}))
}

func TestStoryAnAntidoteThatHoldsNothingStillCures(t *testing.T) {
	runStory(t, "an_antidote_that_holds_nothing_still_cures", "An antidote that holds nothing still cures Poisoned.",
		givesCondition("Alice", refs.Conditions.Poisoned(), "Poisoned", untilARest()),
		func(b *bench) {
			const id = "antidote"
			out, err := status.Compile(&status.CompileInput{ID: id, Status: json.RawMessage(`{"name":"Antidote","when_given":[{"heal":2}]}`)})
			require.NoError(t, err)
			require.True(t, out.HoldsNothing)
			b.say(0, "Alice is given Antidote.")
			b.doesWhenGiven("Alice", out)
			publishGiving(b, "Alice", id)
			b.told()
		},
	)
}

func TestStoryASecondCupOfCoffeeStillHeldHalvesAgain(t *testing.T) {
	runStory(t, "a_second_cup_of_coffee_still_held_halves_again", "A second cup of coffee still held halves the rounds again.",
		keepWorldTime,
		roundGiving(drunkHalvesRounds, 8),
		gives("Alice", "Coffee", coffee, 0), roundMessages(1),
		func(b *bench) {
			out, err := status.Compile(&status.CompileInput{ID: "coffee", Status: json.RawMessage(coffee)})
			require.NoError(t, err)
			require.Equal(t, status.AgainStartsOver, out.Again)
			before := len(b.sheets["Alice"].GetConditions())
			b.say(0, "Alice is given Coffee again while she still holds it.")
			publishGiving(b, "Alice", out.DefinitionID)
			require.Len(t, b.sheets["Alice"].GetConditions(), before, "the cup puts no new condition on the sheet")
			b.told()
		},
		roundMessages(2),
	)
}

func TestAGivingWithoutAnAttachmentReachesTheKeeperNotTheReceiver(t *testing.T) {
	b := newBenchFor(t, holders)
	keepWorldTime(b)
	givesFrom("Alice", "Bob", "Drunk", drunkKeptByGiver(drunkAfterRounds))(b)
	b.apps["Alice|Drunk"] = b.apps["Bob|Drunk"]
	publishGiving(b, "Bob", "coffee")
	roundMessages(0)(b)
	publishGiving(b, "Alice", "coffee")
	roundMessages(1)(b)
	worldRounds(4, "rounds_after_given_coffee")(b)
}
