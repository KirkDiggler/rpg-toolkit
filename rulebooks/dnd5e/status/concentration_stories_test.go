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
	runStoryWith(t, kathyAlice, "kathy_concentrates_on_a_blessing_for_alice", "Kathy concentrates on a blessing for Alice: Alice taking damage asks nothing; Kathy taking damage asks Kathy for a Constitution saving throw of 10 or half the damage, the higher, and a failure ends it for Alice.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		hasHitPoints("Kathy", 60),
		benchRolls("Kathy", 14, 9),
		takesDamageAsking("Alice", 8),
		takesDamageAsking("Kathy", 8),
		takesDamageAsking("Kathy", 30),
	)
}

// THE KEEPER GOES DOWN.
func TestStoryTheKeeperGoesDown(t *testing.T) {
	runStoryWith(t, kathyAlice, "the_keeper_goes_down", "Kathy concentrates on a blessing for Alice and takes damage for all she has: it ends for Alice, and no saving throw is asked for that hit.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		takesDamageAsking("Kathy", 20),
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
	runStoryWith(t, kathyAlice, "she_concentrates_on_her_own", "Alice is given Focus and keeps it up herself: when she takes damage and fails the saving throw, it ends.",
		gives("Alice", "Focus", focusDoc, 0),
		benchRolls("Alice", 4),
		takesDamageAsking("Alice", 12),
	)
}

// KEPT THROUGH A SAVE AND A LOAD, then lost to a failed saving throw.
func TestStoryConcentrationIsKeptThroughASaveAndALoad(t *testing.T) {
	runStoryWith(t, kathyAlice, "concentration_is_kept_through_a_save_and_a_load", "Kathy concentrates on a blessing for Alice; both sheets are saved and loaded, and Kathy is still asked for her saving throw and still loses it.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		saved("Kathy"),
		benchRolls("Kathy", 6),
		takesDamageAsking("Kathy", 12),
	)
}

// A PRAYER KEPT ON A WISDOM SAVE.
func TestStoryAPrayerKeptOnAWisdomSave(t *testing.T) {
	runStoryWith(t, kathyAlice, "a_prayer_kept_on_a_wisdom_save", "Kathy keeps a prayer up for Alice by concentration on a Wisdom saving throw: when she takes damage she is asked for Wisdom, and a failure ends it for Alice.",
		givesFrom("Kathy", "Alice", "Kathys prayer", prayerDoc),
		benchRolls("Kathy", 6),
		takesDamageAsking("Kathy", 8),
	)
}

// ANOTHER SAVE IS STILL ONE AT A TIME: a prayer replaces a blessing of the same keeper.
func TestStoryAnotherSaveIsStillOneAtATime(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "another_save_is_still_one_at_a_time", "Kathy keeps a blessing on a Constitution saving throw for Alice, then gives Bob a prayer kept on a Wisdom saving throw: Alice's ends, replaced, and Bob's stands.",
		givesFrom("Kathy", "Alice", "Kathys blessing", concentrationBlessingDoc),
		givesFrom("Kathy", "Bob", "Kathys prayer", prayerDoc),
	)
}

// ---------------------------------------------------------------------------
// A keeper keeps one giving of a named group (rpg-project#1711).

// kathysSong is Kathy's song, kept by its giver, one at a time in the group song.
const kathysSong = songDoc

// bobsSong is another status of the same group, Bob's to give.
const bobsSong = `{"name":"Bob's song","kept_by":"giver","changes":[{"resistance":["fire"]}],"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"ignored"}`

// ONE SONG AT A TIME.
func TestStoryOneSongAtATime(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "one_song_at_a_time", "Kathy keeps one song at a time: when she gives Bob another status of the group song, the one she gave Alice ends and Bob's stands.",
		givesFrom("Kathy", "Alice", "Kathys song", kathysSong),
		givesFrom("Kathy", "Bob", "Kathys second song", `{"name":"Kathy's second song","kept_by":"giver","changes":[{"resistance":["fire"]}],"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"ignored"}`),
	)
}

// A SONG AND A SPELL TOGETHER.
func TestStoryASongAndASpellTogether(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "a_song_and_a_spell_together", "Kathy keeps a song on Alice and a blessing kept by concentration on Bob: a song and a spell are different groups, so both stand; a second concentration then ends the blessing and the song stands.",
		givesFrom("Kathy", "Alice", "Kathys song", kathysSong),
		givesFrom("Kathy", "Bob", "Kathys blessing", concentrationBlessingDoc),
		givesFrom("Kathy", "Alice", "Kathys ward", kathysWard),
	)
}

// TWO SINGERS.
func TestStoryTwoSingers(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "two_singers", "Kathy keeps a song on Alice and Bob keeps a song on Kathy: each keeps one of the group, and both stand.",
		givesFrom("Kathy", "Alice", "Kathys song", kathysSong),
		givesFrom("Bob", "Kathy", "Bobs song", bobsSong),
	)
}

// KEPT THROUGH A SAVE AND A LOAD, then replaced.
func TestStoryASongIsKeptThroughASaveAndALoad(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "a_song_is_kept_through_a_save_and_a_load", "Kathy keeps a song on Alice; all sheets are saved and loaded, and a second song of Kathy's still replaces the first.",
		givesFrom("Kathy", "Alice", "Kathys song", kathysSong),
		saved("Kathy"),
		givesFrom("Kathy", "Bob", "Kathys second song", `{"name":"Kathy's second song","kept_by":"giver","changes":[{"resistance":["fire"]}],"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"ignored"}`),
	)
}

// ---------------------------------------------------------------------------
// A status asks for a saving throw when its keeper takes damage (rpg-project#1712).

// A SONG A HIT MAY BREAK: like concentration, and not concentration.
func TestStoryASongAHitMayBreak(t *testing.T) {
	runStoryWith(t, kathyAlice, "a_song_a_hit_may_break", "Kathy sings a song for Alice that a hit may break: when Kathy takes damage she is asked for a Charisma saving throw of 10 or half the damage, the higher, and a failure ends the song for Alice.",
		givesFrom("Kathy", "Alice", "Kathys song", bardsSongDoc),
		hasHitPoints("Kathy", 60),
		benchRolls("Kathy", 14, 9),
		takesDamageAsking("Alice", 8),
		takesDamageAsking("Kathy", 8),
		takesDamageAsking("Kathy", 30),
	)
}

// SHE SINGS AND CONCENTRATES: one hit asks two saves, one for each.
func TestStorySheSingsAndConcentrates(t *testing.T) {
	runStoryWith(t, kathyAliceBob, "she_sings_and_concentrates", "Kathy keeps a song on Alice and a blessing by concentration on Bob. One hit asks her two saving throws, one for each, in the order the held parts ask: the song's first, then the blessing's.",
		givesFrom("Kathy", "Alice", "Kathys song", bardsSongDoc),
		givesFrom("Kathy", "Bob", "Kathys blessing", concentrationBlessingDoc),
		hasHitPoints("Kathy", 60),
		benchRolls("Kathy", 7, 15),
		takesDamageAsking("Kathy", 20),
	)
}

// A FEAR THROWN OFF WHEN STRUCK: a success ends it.
func TestStoryAFearThrownOffWhenStruck(t *testing.T) {
	runStory(t, "a_fear_thrown_off_when_struck", "Alice is gripped by fear that a hit may shake off: when she takes damage she is asked for a Wisdom saving throw of 12, and a success ends it.",
		gives("Alice", "Fear", fearDoc, 0),
		benchRolls("Alice", 5, 15),
		takesDamageAsking("Alice", 4),
		takesDamageAsking("Alice", 4),
	)
}

// ---------------------------------------------------------------------------
// A status says how its holder is seen (rpg-project#1718).

const (
	// burningDoc draws flames until the fight ends; bubblesDoc draws green-bubbles
	// until a rest.
	burningDoc = `{"name":"On Fire","changes":[{"drawn_on":"dnd5e:visuals:flames"}],"maintenance":[{"ends_on":"fight ends"}],"again":"ignored"}`
	bubblesDoc = `{"name":"Poisoned","changes":[{"drawn_on":"dnd5e:visuals:green-bubbles"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	// slumpedUntilNextTurn: its body does slumped until its holder's next turn.
	slumpedUntilNextTurn = `{"name":"Slumped","changes":[{"body_does":"dnd5e:activities:slumped"}],"maintenance":[{"ends_on":"next turn"}],"again":"ignored"}`
	// tranceDoc is kept up by its giver and says what the body does.
	tranceDoc = `{"name":"Kathy's trance","kept_by":"giver","changes":[{"body_does":"dnd5e:activities:swaying"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
)

// A TIPSY GUARD SWAYS.
func TestStoryATipsyGuardSways(t *testing.T) {
	runStory(t, "a_tipsy_guard_sways", "Bob is given Tipsy: his body does drunken-sway for as long as he holds it, and when he rests he is seen as nothing.",
		gives("Bob", "Tipsy", tipsyDoc, 0),
		seenAs("Bob"),
		rests("Bob"),
		seenAs("Bob"),
	)
}

// DRUNK AND ON FIRE: both together.
func TestStoryDrunkAndOnFire(t *testing.T) {
	runStory(t, "drunk_and_on_fire", "Alice is given Tipsy and then On Fire: her body sways and flames are drawn on her, both at once.",
		gives("Alice", "Tipsy", tipsyDoc, 0),
		gives("Alice", "On Fire", burningDoc, 0),
		seenAs("Alice"),
	)
}

// ON FIRE AND POISONED: both drawn; one ends, the other stays.
func TestStoryOnFireAndPoisoned(t *testing.T) {
	runStory(t, "on_fire_and_poisoned", "Alice is on fire and poisoned: flames and green-bubbles are both drawn on her; when the fight ends the flames go and the bubbles stay.",
		gives("Alice", "On Fire", burningDoc, 0),
		gives("Alice", "Poisoned", bubblesDoc, 0),
		seenAs("Alice"),
		fightEnds("Alice"),
		seenAs("Alice"),
	)
}

// ONE THING AT A TIME FOR THE BODY.
func TestStoryOneThingAtATimeForTheBody(t *testing.T) {
	runStory(t, "one_thing_at_a_time_for_the_body", "Alice is given Tipsy and then Slumped: her body does slumped and the sway waits; when Slumped ends the sway plays again.",
		gives("Alice", "Tipsy", tipsyDoc, 0),
		gives("Alice", "Slumped", slumpedUntilNextTurn, 0),
		seenAs("Alice"),
		turnStarts("Alice"),
		seenAs("Alice"),
	)
}

// ON THE ONE WHO RECEIVED IT.
func TestStoryOnTheOneWhoReceivedIt(t *testing.T) {
	runStoryWith(t, kathyAlice, "on_the_one_who_received_it", "Kathy keeps a trance up for Alice: Alice is seen swaying, and Kathy is seen as nothing because of it.",
		givesFrom("Kathy", "Alice", "Kathys trance", tranceDoc),
		seenAs("Alice"),
		seenAs("Kathy"),
	)
}
