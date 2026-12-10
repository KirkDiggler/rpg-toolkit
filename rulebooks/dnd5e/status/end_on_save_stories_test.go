// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Three stories of a held status its holder may throw off with a saving throw
// at the end of each of its own turns (rpg-project#1694). The bench stands in
// for the roll: it rolls the die the story gives, bare, and removes.

var conSave13 = status.UntilSave{Ability: "constitution", DC: 13}

// SHE THROWS IT OFF: nothing is asked of Bob; a 9 fails; a 15 succeeds.
func TestStorySheThrowsItOff(t *testing.T) {
	runStory(t, "she_throws_it_off", "Held Fast, given to Alice with a constitution save of 13 at the end of each of her turns: a 9 fails, nothing is asked of Bob, and a 15 throws it off.",
		givesSaving("Alice", "Held Fast", heldFastDoc, 0, 0, conSave13),
		benchRolls("Alice", 9, 15),
		turnEndsAsking("Alice"),
		turnEndsAsking("Bob"),
		turnEndsAsking("Alice"),
	)
}

// THE COUNT RUNS OUT FIRST: at one turn's end the count runs, then the asking.
func TestStoryTheCountRunsOutFirst(t *testing.T) {
	runStory(t, "the_count_runs_out_first", "The same Held Fast, given also for 2 of Alice's turns: at a turn's end the count runs first, so when the count runs out nothing is left to ask.",
		givesSaving("Alice", "Held Fast", heldFastDoc, 0, 2, conSave13),
		benchRolls("Alice", 4, 7),
		turnEndsAsking("Alice"),
		turnEndsAsking("Alice"),
	)
}

// KEPT THROUGH A SAVE AND A LOAD, THEN THROWN OFF.
func TestStoryTheSaveIsKeptThroughASaveAndALoad(t *testing.T) {
	runStory(t, "the_save_is_kept_through_a_save_and_a_load", "Alice's Held Fast is kept through a save and a load: it asks again, and a success throws it off.",
		givesSaving("Alice", "Held Fast", heldFastDoc, 0, 0, conSave13),
		benchRolls("Alice", 6, 13),
		turnEndsAsking("Alice"),
		saved("Alice"),
		turnEndsAsking("Alice"),
	)
}
