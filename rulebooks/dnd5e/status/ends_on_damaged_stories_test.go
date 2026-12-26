// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Two stories of a status that ends when its holder takes damage (rpg-project#1690).

const (
	// dazed ends at a rest, or when its holder takes damage.
	dazed = `{"name":"Dazed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"}],"again":"refused"}`
	// asleep is held until a rest, until its holder takes damage, or until its
	// holder is given shaken. Its disadvantage on saving throws stands in for
	// what a sleeper cannot do, which is a later piece.
	asleep = `{"name":"Asleep","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_when_given":"shaken"}],"again":"refused"}`
	// shaken is a name only, and ends at its holder's next turn.
	shaken = `{"name":"Shaken","maintenance":[{"ends_on":"next turn"}]}`
)

const (
	// asleepComposed takes away everything a sleeper cannot do; it ends at a
	// rest, when its holder takes damage, or when its holder is given shaken.
	asleepComposed = `{"name":"Asleep","changes":[{"cannot":["move","act","notice","speak"]}],"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_when_given":"shaken"}],"again":"refused"}`
	// hushed takes away speaking only; it ends at a rest.
	hushed = `{"name":"Hushed","changes":[{"cannot":["speak"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)
