// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Five stories of a status whose turns are halved when its holder is given
// another (rpg-project#1686). Only the giver's count of turns is halved: the
// count an ends_after_given keeps is its own.

const (
	// drunkBothCoffees is Drunk composed from every piece there is: disadvantage
	// on saving throws and on attacks; it ends at a rest, or 4 of its holder's
	// turns after its holder is given coffee; and its turns halve when its holder
	// is given coffee. The one who gives it sets its count of turns.
	drunkBothCoffees = `{"name":"Drunk","changes":[{"disadvantage":"saves"},{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}},{"turns_halve_when_given":"coffee"}],"again":"refused"}`
)

const (
	// drunkHalvedByTea and drunkHalvedByProne are Drunk, whose turns halve when
	// its holder is given a mark (tea: a name and an ending) or a condition of
	// the rules (prone).
	drunkHalvedByTea   = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"turns_halve_when_given":"tea"}],"again":"refused"}`
	drunkHalvedByProne = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"turns_halve_when_given":"prone"}],"again":"refused"}`
)
