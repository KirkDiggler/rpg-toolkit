// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Five stories of a status that ends a number of its holder's turns AFTER its
// holder is given another (rpg-project#1678): it waits for the named giving,
// starts its own count, and ends when the count runs out.

const (
	// drunkAfterCoffee is Drunk: disadvantage on saving throws; it ends at a
	// rest, or 4 of its holder's turns after its holder is given coffee.
	drunkAfterCoffee = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}}],"again":"refused"}`
	// drunkComposed is Drunk composed from every piece there is: disadvantage on
	// saving throws and on attacks; it ends at a rest, or 4 of its holder's turns
	// after its holder is given coffee. (It is given for 6 of its holder's turns
	// by the one who gives it.)
	drunkComposed = `{"name":"Drunk","changes":[{"disadvantage":"saves"},{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","turns":4}}],"again":"refused"}`
	// coffee is what Drunk waits for; it says nothing of Drunk.
	coffee = `{"name":"Coffee","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`
)
