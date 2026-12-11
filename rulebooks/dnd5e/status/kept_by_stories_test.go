// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// Four stories of a status kept up by its giver (rpg-project#1696): the giver
// holds the giving's own record, with every ending the author wrote, and the
// receiver holds only what the status changes.

// kathyAliceBob are the people these stories are about, Kathy first.
var kathyAliceBob = []string{"Kathy", "Alice", "Bob"}

// kathyAlice is the same without Bob, and aliceKathy the other order.
var (
	kathyAlice = []string{"Kathy", "Alice"}
	aliceKathy = []string{"Alice", "Kathy"}
)

// cursed waits for the blessing Kathy keeps up for Alice.
const cursedByKathysBlessing = `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"kathys-blessing"}],"again":"ignored"}`

// KATHY KEEPS A BLESSING UP FOR ALICE: Alice taking damage is not about it; Kathy taking damage is.
func TestStoryKathyKeepsABlessingUpForAlice(t *testing.T) {
	runStoryWith(t, kathyAlice, "kathy_keeps_a_blessing_up_for_alice", "Kathy keeps a blessing up for Alice: it ends for Alice when Kathy takes damage, and Alice taking damage does not end it.",
		givesFrom("Kathy", "Alice", "Kathys blessing", keptBlessingDoc),
		takesDamage("Alice", 3),
		takesDamage("Kathy", 3),
	)
}

// THE KEEPER RESTS: Alice's rest is not about it; Kathy's is.
func TestStoryTheKeeperRests(t *testing.T) {
	runStoryWith(t, kathyAlice, "the_keeper_rests", "Kathy keeps a blessing up for Alice: Alice resting does not end it, and Kathy resting does.",
		givesFrom("Kathy", "Alice", "Kathys blessing", keptBlessingDoc),
		rests("Alice"),
		rests("Kathy"),
	)
}

// A KEEPER IS NOT GIVEN WHAT SHE KEEPS: the curse waiting for the blessing is
// not lifted by Kathy's own keeping of it, and is lifted when someone else gives it to her.
func TestStoryAKeeperIsNotGivenWhatSheKeeps(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "a_keeper_is_not_given_what_she_keeps", "Kathy is Cursed until she is given Kathy's blessing. She keeps it up for Alice, and is not Cursed less for it; when Bob gives it to her, it is lifted.",
		gives("Kathy", "Cursed", cursedByKathysBlessing, 0),
		givesFrom("Kathy", "Alice", "Kathys blessing", keptBlessingDoc),
		givesFrom("Bob", "Kathy", "Kathys blessing", keptBlessingDoc),
	)
}

// KEPT THROUGH A SAVE AND A LOAD of both sheets, in either order, then ended by the keeper.
func TestStoryAKeptStatusIsKeptThroughASaveAndALoad(t *testing.T) {
	runStoryWith(t, kathyAlice, "a_kept_status_is_kept_through_a_save_and_a_load", "Kathy's blessing for Alice is kept through a save and a load of both sheets, and Kathy taking damage still ends it.",
		givesFrom("Kathy", "Alice", "Kathys blessing", keptBlessingDoc),
		saved("Kathy"),
		takesDamage("Kathy", 3),
	)
}

// THE SAME, the sheets loaded in the other order.
func TestStoryAKeptStatusIsKeptThroughALoadInTheOtherOrder(t *testing.T) {
	runStoryWith(t, aliceKathy, "a_kept_status_is_kept_through_a_load_in_the_other_order", "The same, with Alice's sheet loaded before Kathy's.",
		givesFrom("Kathy", "Alice", "Kathys blessing", keptBlessingDoc),
		saved("Kathy"),
		takesDamage("Kathy", 3),
	)
}
