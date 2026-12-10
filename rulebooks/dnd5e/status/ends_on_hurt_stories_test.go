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
