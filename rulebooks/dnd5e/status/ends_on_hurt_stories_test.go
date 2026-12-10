// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import "testing"

// Two stories of a status that ends when its holder is hurt (rpg-project#1690).

const (
	// dazed ends at a rest, or when its holder is hurt.
	dazed = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"hurt"}],"again":"ignored"}`
	// asleep is held until a rest, until its holder is hurt, or until its
	// holder is given shaken. Its disadvantage on saving throws stands in for
	// what a sleeper cannot do, which is a later piece.
	asleep = `{"name":"Asleep","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"hurt"},{"ends_when_given":"shaken"}],"again":"ignored"}`
	// shaken is a name only, and ends at its holder's next turn.
	shaken = `{"name":"Shaken","maintenance":[{"ends_on":"next turn"}]}`
)

// HURT ENDS IT: only its own holder's hurt, and only damage that landed.
func TestStoryHurtEndsIt(t *testing.T) {
	runStory(t, "hurt_ends_it", "Dazed ends when its holder is hurt: another's hurt and a hit for nothing leave it held; damage that lands on Alice ends it.",
		gives("Alice", "Dazed", dazed, 0),
		hurt("Bob", 3),
		hitForNothing("Alice"),
		hurt("Alice", 4),
	)
}

// ASLEEP UNTIL HURT OR SHAKEN, told from pieces that exist.
func TestStoryAsleepUntilHurtOrShaken(t *testing.T) {
	runStory(t, "asleep_until_hurt_or_shaken", "Asleep until hurt or shaken. (Its disadvantage on saving throws stands in for what a sleeper cannot do, which is a later piece.)",
		gives("Alice", "Asleep", asleep, 0),
		gives("Bob", "Asleep", asleep, 0),
		gives("Alice", "Shaken", shaken, 0),
		hurt("Bob", 3),
		turnStarts("Alice"),
	)
}

const (
	// asleepComposed takes away everything a sleeper cannot do; it ends at a
	// rest, when its holder is hurt, or when its holder is given shaken.
	asleepComposed = `{"name":"Asleep","changes":[{"cannot":["move","act","notice","speak"]}],"maintenance":[{"ends_on":"rest"},{"ends_on":"hurt"},{"ends_when_given":"shaken"}],"again":"ignored"}`
	// hushed takes away speaking only; it ends at a rest.
	hushed = `{"name":"Hushed","changes":[{"cannot":["speak"]}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
)

// ASLEEP, COMPOSED: it takes the four things away, and the sheet says so.
func TestStoryAsleepComposed(t *testing.T) {
	runStory(t, "asleep_composed", "Asleep, composed: it takes away moving, acting, noticing and speaking, and ends at a rest, when its holder is hurt, or when its holder is given shaken. The bench asks each sheet.",
		gives("Alice", "Asleep", asleepComposed, 0),
		gives("Bob", "Asleep", asleepComposed, 0),
		asks("Alice"),
		asks("Bob"),
		gives("Alice", "Shaken", shaken, 0),
		asks("Alice"),
		asks("Bob"),
		hurt("Bob", 3),
		asks("Bob"),
	)
}

// A STATUS THAT ONLY SILENCES: one thing taken, three left.
func TestStoryAStatusThatOnlySilences(t *testing.T) {
	runStory(t, "a_status_that_only_silences", "Hushed takes away speaking and nothing else; the bench asks the sheet, and a rest ends it.",
		gives("Alice", "Hushed", hushed, 0),
		asks("Alice"),
		rests("Alice"),
		asks("Alice"),
	)
}
