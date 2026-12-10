// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// Three stories of the rulebook's Poisoned (rpg-project#1693), given by its
// ref through a real application, the giver's length as coordinator parts.

// antidote is an author's status written in the story: a name only, whose id
// is the name Poisoned waits for, ending at its holder's next turn.
const antidote = `{"name":"Antidote","maintenance":[{"ends_on":"next turn"}]}`

// POISONED, AND ITS TURNS RUN OUT.
func TestStoryPoisonedAndItsTurnsRunOut(t *testing.T) {
	runStory(t, "poisoned_and_its_turns_run_out", "The rulebook's Poisoned, given to Alice for 3 of her turns: it ends when her turns run out.",
		givesCondition("Alice", refs.Conditions.Poisoned(), "Poisoned", forTurns(3)),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
	)
}

// POISONED AND ITS CURE: antidote ends it for the one given it, and a rest for the other.
func TestStoryPoisonedAndItsCure(t *testing.T) {
	runStory(t, "poisoned_and_its_cure", "The rulebook's Poisoned, given to Alice and Bob until a rest: the antidote ends it for Alice only, and a rest ends it for Bob.",
		givesCondition("Alice", refs.Conditions.Poisoned(), "Poisoned", untilARest()),
		givesCondition("Bob", refs.Conditions.Poisoned(), "Poisoned", untilARest()),
		gives("Alice", "Antidote", antidote, 0),
		rests("Bob"),
	)
}

// POISONED IS KEPT THROUGH A SAVE AND A LOAD, and the antidote still ends it.
func TestStoryPoisonedIsKeptThroughASaveAndALoad(t *testing.T) {
	runStory(t, "poisoned_kept_through_save", "Alice's Poisoned is kept through a save and a load, and the antidote still ends it.",
		givesCondition("Alice", refs.Conditions.Poisoned(), "Poisoned", untilARest()),
		saved("Alice"),
		gives("Alice", "Antidote", antidote, 0),
	)
}
