// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Five stories of a status that ends when its holder is given another, by
// name (rpg-project#1675). The curse knows the name of what lifts it; what
// lifts it knows nothing of the curse.

const (
	// cursed changes something and has one ending: Kathy's blessing.
	cursed = `{"name":"Cursed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_when_given":"blessing-of-kathy"}],"again":"refused"}`
	// kathysBlessing is the status that lifts it. It has its own ending and
	// says nothing of the curse.
	kathysBlessing = `{"name":"Blessing of Kathy","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`
	// cursedUntilProne waits on a condition of the rulebook's own.
	cursedUntilProne = `{"name":"Cursed","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_when_given":"prone"}],"again":"refused"}`
)
