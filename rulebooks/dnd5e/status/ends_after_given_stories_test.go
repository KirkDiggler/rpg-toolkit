// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// Five stories of a status that ends a number of its holder's turns AFTER its
// holder is given another (rpg-project#1678): it waits, starts a count of its
// own when it hears the name, and at the end of the count it ends itself.

const (
	// drunkAfterCoffee is Drunk: disadvantage on saving throws; it ends at a
	// rest, or 4 of its holder's turns after its holder is given coffee.
	drunkAfterCoffee = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}}],"again":"ignored"}`
	// drunkComposed is Drunk composed from every piece there is: disadvantage on
	// saving throws and on attacks; it ends at a rest, or 4 of its holder's turns
	// after its holder is given coffee. (It is given for 6 of its holder's turns
	// by the one who gives it.)
	drunkComposed = `{"name":"Drunk","changes":[{"disadvantage":"saves"},{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}}],"again":"ignored"}`
	// coffee is what Drunk waits for; it says nothing of Drunk.
	coffee = `{"name":"Coffee","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`
)

// FOUR TURNS AFTER COFFEE: nothing is counting until the coffee; then only her
// own turns count, and at the last one Drunk ends and says why.
func TestStoryFourTurnsAfterCoffee(t *testing.T) {
	runStory(t, "four_turns_after_coffee", "Drunk ends 4 of Alice's turns after she is given coffee: nothing counts until the coffee, and only her own turns count.",
		gives("Alice", "Drunk", drunkAfterCoffee, 0),
		turnEnds("Alice"),
		turnEnds("Alice"),
		gives("Alice", "Coffee", coffee, 0),
		turnEnds("Bob"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
	)
}

// THE COFFEE NEVER COMES: the rest ends it, as it always did.
func TestStoryTheCoffeeNeverComes(t *testing.T) {
	runStory(t, "the_coffee_never_comes", "The coffee never comes: Alice's turns end and nothing is counted, and a rest ends Drunk.",
		gives("Alice", "Drunk", drunkAfterCoffee, 0),
		turnEnds("Alice"),
		turnEnds("Alice"),
		rests("Alice"),
	)
}

// A SECOND CUP CHANGES NOTHING: the count keeps running.
func TestStoryASecondCupChangesNothing(t *testing.T) {
	runStory(t, "a_second_cup_changes_nothing", "A second cup of coffee does not start the count again: it keeps running from the first.",
		gives("Alice", "Drunk", drunkAfterCoffee, 0),
		gives("Alice", "Coffee", coffee, 0),
		turnEnds("Alice"),
		gives("Alice", "Coffee", coffee, 0),
	)
}

// KEPT THROUGH A SAVE AND A LOAD, while it waits and while it counts.
func TestStoryAfterGivenIsKeptThroughASaveAndALoad(t *testing.T) {
	runStory(t, "after_given_kept_through_save", "Alice's sheet is saved and loaded twice: while Drunk waits for the coffee, and while it counts.",
		gives("Alice", "Drunk", drunkAfterCoffee, 0),
		turnEnds("Alice"),
		saved("Alice"),
		gives("Alice", "Coffee", coffee, 0),
		turnEnds("Alice"),
		saved("Alice"),
		turnEnds("Alice"),
	)
}

// DRUNK, COMPOSED: two changes, a rest, six of her turns, and four turns after
// the coffee. Each count says its own left, and the ending says which ran out.
func TestStoryDrunkComposed(t *testing.T) {
	runStory(t, "drunk_composed", "Drunk, composed: disadvantage on saving throws and on attacks; it ends at a rest, after 6 of Alice's turns, or 4 of her turns after the coffee. Whichever runs out first ends it.",
		givesFor("Alice", "Drunk", drunkComposed, 0, 6),
		turnEnds("Alice"),
		gives("Alice", "Coffee", coffee, 0),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
		turnEnds("Alice"),
	)
}
