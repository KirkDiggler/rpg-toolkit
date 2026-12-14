// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// The seven stories of what the rules do today. Each is a scenario that
// prints its story and checks it whole against a file under testdata/stories.

// drunk is an author's status: it changes something while held and ends at a
// rest.
const drunk = `{"name":"Drunk","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`

// A STATUS GIVEN FOR A NUMBER OF ROUNDS is ended by its rounds: nothing in the
// status counts for itself, the world says when they are up.
func TestStoryGivenForRoundsEndedByItsRounds(t *testing.T) {
	runStory(t, "rounds_end_it", "An author's status, given for three rounds, ends when the world says they are up.",
		gives("Alice", "Drunk", drunk, 3),
		turnEnds("Alice"),
		turnEnds("Alice"),
		roundsUp("Alice", "Drunk"),
	)
}

// THE SAME STATUS, ended by a rest before its rounds are up.
func TestStoryGivenForRoundsEndedByARest(t *testing.T) {
	runStory(t, "rest_ends_it", "The same status, ended by a rest before its rounds are up.",
		gives("Alice", "Drunk", drunk, 3),
		turnEnds("Alice"),
		rests("Alice"),
		roundsUp("Alice", "Drunk"),
	)
}

// A MARK is a status that is only a name and an end.
func TestStoryAMark(t *testing.T) {
	runStory(t, "a_mark", "A mark: a name and an end, and nothing else.",
		gives("Alice", "Marked", `{"name":"Marked","maintenance":[{"ends_on":"fight ends"}]}`, 0),
		turnEnds("Alice"),
		fightEnds("Alice"),
	)
}

// A STATUS THAT ONLY ACTS ONCE does what it does when given and holds nothing.
func TestStoryAStatusThatActsOnce(t *testing.T) {
	runStory(t, "acts_once", "A status that only acts once: it is given, and nothing is held.",
		gives("Alice", "Marched to the cells", `{"name":"Marched to the cells","when_given":["fade_out",{"words":"The guards march you to the cells."},{"rounds":5},{"relocate":"the cells"},"fade_in"]}`, 0),
		turnEnds("Alice"),
	)
}

// durationLibrary is a definition as the rulebook's own code composes it, not
// as an author writes it: it ends at a rest, or when three of its holder's
// turns have ended.
const durationLibrary = `{"parts":{"clock":{"kind":"duration","params":{"turn_ends":3}},
 "rest":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}},
 "definitions":{"counted":{"name":"Counted","coordinator":"recipient","maintenance":[{"key":"clock","part":"clock"},{"key":"rest","part":"rest"}]}}}`

// A RULEBOOK CONDITION THAT COUNTS FOR ITSELF loses a turn end only at its
// holder's turn ends.
func TestStoryACountingStatus(t *testing.T) {
	runStory(t, "counts_itself", "A status that counts its own turn ends: only its holder's turns count.",
		givesLibrary("Alice", "Counted", "counted", durationLibrary),
		turnEnds("Bob"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
	)
}

// TWO HOLDERS of the same status: a rest ends only the resting holder's.
func TestStoryTwoHolders(t *testing.T) {
	runStory(t, "two_holders", "The same status on two people: when Bob rests, only Bob's ends.",
		gives("Alice", "Drunk", drunk, 0),
		gives("Bob", "Drunk", drunk, 0),
		rests("Bob"),
	)
}

// DAMAGED: no ending an author writes names taking damage; dropping to zero does.
func TestStoryDamaged(t *testing.T) {
	runStory(t, "damaged", "A holder takes damage: nothing ends until the hit takes the last hit point.",
		gives("Alice", "Shaken", `{"name":"Shaken","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"dropped to zero"}],"again":"ignored"}`, 0),
		takesDamage("Alice", 5),
		takesDamage("Alice", 10),
		takesDamage("Alice", 5),
	)
}
