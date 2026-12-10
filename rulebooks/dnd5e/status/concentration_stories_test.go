// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// Six stories of a status kept by concentration (rpg-project#1708). Each says
// what the rules do and nothing the bench invents: every bench doing is a line
// at the foot of the story.

// kathysWard is a second status Kathy keeps up by concentration.
const kathysWard = `{"name":"Kathy's ward","kept_by":"giver","changes":[{"resistance":["fire"]}],"maintenance":[{"concentration":"constitution"}],"again":"ignored"}`

// bobsBlessing is the same blessing, Bob's to give.
const bobsBlessing = `{"name":"Bob's blessing","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"concentration":"constitution"},{"ends_on":"rest"}],"again":"ignored"}`

// KATHY CONCENTRATES ON A BLESSING FOR ALICE.
func TestStoryKathyConcentratesOnABlessingForAlice(t *testing.T) {
	runStoryWith(t, kathyAlice, "kathy_concentrates_on_a_blessing_for_alice", "Kathy concentrates on a blessing for Alice: Alice being hurt asks nothing; Kathy being hurt asks Kathy for a Constitution saving throw of 10 or half the damage, the higher, and a failure ends it for Alice.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		hasHitPoints("Kathy", 60),
		benchRolls("Kathy", 14, 9),
		hurtAsking("Alice", 8),
		hurtAsking("Kathy", 8),
		hurtAsking("Kathy", 30),
	)
}

// THE KEEPER GOES DOWN.
func TestStoryTheKeeperGoesDown(t *testing.T) {
	runStoryWith(t, kathyAlice, "the_keeper_goes_down", "Kathy concentrates on a blessing for Alice and is hurt for all she has: it ends for Alice, and no saving throw is asked for that hit.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		hurtAsking("Kathy", 20),
	)
}

// ONE AT A TIME.
func TestStoryOneAtATime(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "one_at_a_time", "Kathy concentrates on one thing at a time: when she gives Bob a second status kept by concentration, the one she gave Alice ends.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		givesFrom("Kathy", "Bob", "Kathys ward", kathysWard),
	)
}

// TWO KEEPERS DO NOT COMPETE.
func TestStoryTwoKeepersDoNotCompete(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "two_keepers_do_not_compete", "Kathy concentrates on a blessing for Alice and Bob concentrates on one for Kathy: each keeps one, and both stand.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		givesFrom("Bob", "Kathy", "Bobs blessing", bobsBlessing),
	)
}

// SHE CONCENTRATES ON HER OWN.
func TestStorySheConcentratesOnHerOwn(t *testing.T) {
	runStoryWith(t, kathyAlice, "she_concentrates_on_her_own", "Alice is given Focus and keeps it up herself: when she is hurt and fails the saving throw, it ends.",
		gives("Alice", "Focus", focusDoc, 0),
		benchRolls("Alice", 4),
		hurtAsking("Alice", 12),
	)
}

// KEPT THROUGH A SAVE AND A LOAD, then lost to a failed saving throw.
func TestStoryConcentrationIsKeptThroughASaveAndALoad(t *testing.T) {
	runStoryWith(t, kathyAlice, "concentration_is_kept_through_a_save_and_a_load", "Kathy concentrates on a blessing for Alice; both sheets are saved and loaded, and Kathy is still asked for her saving throw and still loses it.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		saved("Kathy"),
		benchRolls("Kathy", 6),
		hurtAsking("Kathy", 12),
	)
}

// A PRAYER KEPT ON A WISDOM SAVE.
func TestStoryAPrayerKeptOnAWisdomSave(t *testing.T) {
	runStoryWith(t, kathyAlice, "a_prayer_kept_on_a_wisdom_save", "Kathy keeps a prayer up for Alice by concentration on a Wisdom saving throw: when she is hurt she is asked for Wisdom, and a failure ends it for Alice.",
		givesFrom("Kathy", "Alice", "Kathys prayer", prayerDoc),
		benchRolls("Kathy", 6),
		hurtAsking("Kathy", 8),
	)
}

// ANOTHER SAVE IS STILL ONE AT A TIME: a prayer replaces a blessing of the same keeper.
func TestStoryAnotherSaveIsStillOneAtATime(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "another_save_is_still_one_at_a_time", "Kathy keeps a blessing on a Constitution saving throw for Alice, then gives Bob a prayer kept on a Wisdom saving throw: Alice's ends, replaced, and Bob's stands.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		givesFrom("Kathy", "Bob", "Kathys prayer", prayerDoc),
	)
}
