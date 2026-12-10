// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// Five stories of a status whose turns are halved when its holder is given
// another (rpg-project#1686). Only the giver's count of turns is halved: the
// count an ends_after_given keeps is its own.

const (
	// drunkBothCoffees is Drunk composed from every piece there is: disadvantage
	// on saving throws and on attacks; it ends at a rest, or 4 of its holder's
	// turns after its holder is given coffee; and its turns halve when its holder
	// is given coffee. The one who gives it sets its count of turns.
	drunkBothCoffees = `{"name":"Drunk","changes":[{"disadvantage":"saves"},{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}},{"turns_halve_when_given":"coffee"}],"again":"ignored"}`
)

// COFFEE HALVES WHAT IS LEFT: 7 left becomes 3, and only her own turns count down the rest.
func TestStoryCoffeeHalvesWhatIsLeft(t *testing.T) {
	runStory(t, "coffee_halves_what_is_left", "Drunk, given for 8 of Alice's turns, is halved by coffee: what is left at that moment is halved, an odd number rounding down.",
		givesFor("Alice", "Drunk", drunkHalvesDoc, 0, 8),
		turnEnds("Alice"),
		gives("Alice", "Coffee", coffee, 0),
		turnEnds("Bob"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
	)
}

// EVERY CUP HALVES AGAIN: 8, 4, 2.
func TestStoryEveryCupHalvesAgain(t *testing.T) {
	runStory(t, "every_cup_halves_again", "Every cup of coffee halves what is left again: 8, then 4, then 2.",
		givesFor("Alice", "Drunk", drunkHalvesDoc, 0, 8),
		gives("Alice", "Coffee", coffee, 0),
		gives("Alice", "Coffee", coffee, 0),
	)
}

// COFFEE ON THE LAST TURN: with one turn left the coffee ends it at once.
func TestStoryCoffeeOnTheLastTurn(t *testing.T) {
	runStory(t, "coffee_on_the_last_turn", "Coffee on the last turn: with one turn left, being given coffee ends Drunk at once.",
		givesFor("Alice", "Drunk", drunkHalvesDoc, 0, 2),
		turnEnds("Alice"),
		gives("Alice", "Coffee", coffee, 0),
	)
}

// KEPT THROUGH A SAVE AND A LOAD: a halved count is the count.
func TestStoryAHalvedCountIsKeptThroughASaveAndALoad(t *testing.T) {
	runStory(t, "halved_count_kept_through_save", "A halved count is the count: Alice's sheet is saved and loaded after the coffee, and the turns left are the same, and count on.",
		givesFor("Alice", "Drunk", drunkHalvesDoc, 0, 8),
		gives("Alice", "Coffee", coffee, 0),
		saved("Alice"),
		turnEnds("Alice"),
	)
}

// DRUNK, BOTH COFFEES: the coffee halves the six and starts the four, each its own.
func TestStoryDrunkBothCoffees(t *testing.T) {
	runStory(t, "drunk_both_coffees", "Drunk, both coffees: given for 6 of Alice's turns, it ends at a rest or 4 of her turns after the coffee, and the coffee halves what is left of the six (5 become 2) and starts the four. Each count is its own.",
		givesFor("Alice", "Drunk", drunkBothCoffees, 0, 6),
		turnEnds("Alice"),
		gives("Alice", "Coffee", coffee, 0),
		turnEnds("Alice"),
		turnEnds("Alice"),
	)
}

// GIVEN UNTIL A REST there is nothing to halve.
func TestStoryGivenUntilARestThereIsNothingToHalve(t *testing.T) {
	runStory(t, "given_until_a_rest_nothing_to_halve", "The same Drunk, given with no count of turns: the coffee has nothing to halve, and a rest ends it.",
		gives("Alice", "Drunk", drunkHalvesDoc, 0),
		gives("Alice", "Coffee", coffee, 0),
		turnEnds("Alice"),
		rests("Alice"),
	)
}

const (
	// drunkHalvedByTea and drunkHalvedByProne are Drunk, whose turns halve when
	// its holder is given a mark (tea: a name and an ending) or a condition of
	// the rules (prone).
	drunkHalvedByTea   = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"turns_halve_when_given":"tea"}],"again":"ignored"}`
	drunkHalvedByProne = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"turns_halve_when_given":"prone"}],"again":"ignored"}`
	// tea is a mark: a name and an ending, no changes.
	tea = `{"name":"Tea","maintenance":[{"ends_on":"rest"}]}`
)

// A MARK HALVES ONCE: what is named is a mark, and the giving is heard once.
func TestStoryAMarkHalvesTheTurnsOnce(t *testing.T) {
	runStory(t, "a_mark_halves_the_turns_once", "Drunk's turns halve when Alice is given tea, which is a mark (a name and an ending, no changes): 8 become 4, once.",
		givesFor("Alice", "Drunk", drunkHalvedByTea, 0, 8),
		gives("Alice", "Tea", tea, 0),
	)
}

// A RULEBOOK CONDITION HALVES ONCE: what is named is a condition of the rules.
func TestStoryARulebookConditionHalvesTheTurnsOnce(t *testing.T) {
	runStory(t, "a_rulebook_condition_halves_the_turns_once", "Drunk's turns halve when Alice is knocked prone, a condition of the rules: 8 become 4, once.",
		givesFor("Alice", "Drunk", drunkHalvedByProne, 0, 8),
		givesRulebook("Alice", "prone"),
	)
}
