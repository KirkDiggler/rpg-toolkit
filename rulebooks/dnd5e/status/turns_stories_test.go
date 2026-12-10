// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// Four stories of a status given for a number of its holder's own turns: the
// status keeps the count itself, and nothing outside counts for it.

// DRUNK FOR SIX OF HER TURNS: only the holder's turn ends count down, and the
// last one ends it.
func TestStoryGivenForTurnsCountsOnlyItsHoldersTurns(t *testing.T) {
	runStory(t, "drunk_six_turns", "Drunk, given for six of Alice's turns: it counts them itself, and only Alice's turns count.",
		givesFor("Alice", "Drunk", drunk, 0, 6),
		turnEnds("Bob"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
	)
}

// A REST ENDS IT FIRST, and a turn end after that does nothing.
func TestStoryGivenForTurnsEndedByARestFirst(t *testing.T) {
	runStory(t, "turns_rest_ends_it_first", "The same status, ended by a rest before its turns are used up.",
		givesFor("Alice", "Drunk", drunk, 0, 6),
		turnEnds("Alice"),
		turnEnds("Alice"),
		rests("Alice"),
		turnEnds("Alice"),
	)
}

// THE COUNT IS KEPT through a save and a load.
func TestStoryGivenForTurnsKeepsItsCountThroughASaveAndALoad(t *testing.T) {
	runStory(t, "turns_count_kept_through_save", "The count is kept: Alice's sheet is saved and loaded in the middle, and the turns left are the same.",
		givesFor("Alice", "Drunk", drunk, 0, 6),
		turnEnds("Alice"),
		turnEnds("Alice"),
		saved("Alice"),
		turnEnds("Alice"),
	)
}

// TURNS AND ROUNDS TOGETHER: whichever comes first ends it.
func TestStoryGivenForTurnsAndRoundsEndsOnTheFirst(t *testing.T) {
	runStory(t, "turns_and_rounds", "Given for six of Alice's turns and for three rounds: the rounds run out first.",
		givesFor("Alice", "Drunk", drunk, 3, 6),
		turnEnds("Alice"),
		roundsUp("Alice", "Drunk"),
		turnEnds("Alice"),
	)
}
