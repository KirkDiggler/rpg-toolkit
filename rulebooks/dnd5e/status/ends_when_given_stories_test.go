// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// Five stories of a status that ends when its holder is given another, by
// name (rpg-project#1675). The curse knows the name of what lifts it; what
// lifts it knows nothing of the curse.

const (
	// cursed changes something and has one ending: Kathy's blessing.
	cursed = `{"name":"Cursed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_when_given":"blessing-of-kathy"}],"again":"ignored"}`
	// kathysBlessing is the status that lifts it. It has its own ending and
	// says nothing of the curse.
	kathysBlessing = `{"name":"Blessing of Kathy","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"run"}],"again":"ignored"}`
	// cursedUntilProne waits on a condition of the rulebook's own.
	cursedUntilProne = `{"name":"Cursed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_when_given":"prone"}],"again":"ignored"}`
)

// THE CURSE AND KATHY'S BLESSING: a rest and a fight's end do not lift it; the
// blessing does, and the reason names the giving that lifted the curse.
func TestStoryACurseLiftedByKathysBlessing(t *testing.T) {
	runStory(t, "curse_lifted_by_blessing", "Alice is cursed, and only Kathy's blessing lifts it: a rest and the end of a fight do not.",
		gives("Alice", "Cursed", cursed, 0),
		rests("Alice"),
		fightEnds("Alice"),
		gives("Alice", "Blessing of Kathy", kathysBlessing, 0),
	)
}

// THE BLESSING FIRST: a blessing given before the curse does not lift the
// curse given after it.
func TestStoryTheBlessingFirstDoesNotLiftTheCurse(t *testing.T) {
	runStory(t, "blessing_first", "The blessing comes first: Alice holds both, and the curse given after it is not lifted.",
		gives("Alice", "Blessing of Kathy", kathysBlessing, 0),
		gives("Alice", "Cursed", cursed, 0),
		rests("Alice"),
	)
}

// ONLY ITS OWN HOLDER: Bob's blessing lifts Bob's curse and not Alice's.
func TestStoryOnlyTheBlessedHoldersCurseIsLifted(t *testing.T) {
	runStory(t, "curse_lifted_for_its_holder_only", "Alice and Bob are both cursed. Bob is given the blessing: only Bob's curse is lifted.",
		gives("Alice", "Cursed", cursed, 0),
		gives("Bob", "Cursed", cursed, 0),
		gives("Bob", "Blessing of Kathy", kathysBlessing, 0),
	)
}

// FOUND IN ANOTHER ENCOUNTER: the curse is held, saved and loaded, and the
// blessing found later still lifts it.
func TestStoryTheBlessingIsFoundAfterASaveAndALoad(t *testing.T) {
	runStory(t, "curse_lifted_after_a_save", "Alice's curse is kept through a save and a load, and the blessing she finds afterwards still lifts it.",
		gives("Alice", "Cursed", cursed, 0),
		saved("Alice"),
		gives("Alice", "Blessing of Kathy", kathysBlessing, 0),
	)
}

// A RULEBOOK CONDITION LIFTS IT: the author names a condition of the rules by
// its id, and being given that condition ends the status.
func TestStoryARulebookConditionLiftsTheCurse(t *testing.T) {
	runStory(t, "curse_lifted_by_a_rulebook_condition", "A status that waits for a condition of the rules: Alice is knocked prone, and the curse is lifted.",
		gives("Alice", "Cursed", cursedUntilProne, 0),
		rests("Alice"),
		givesRulebook("Alice", "prone"),
	)
}
