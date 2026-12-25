// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

// Every interaction records what its machine ends and hands it back in
// Output.Ended, one entry per status ended on one holder, by the status's own
// name with the reason the piece gives (rpg-project#1729).

// poisoned is a status a cure lifts: it ends when the status "lifted" is given.
const poisoned = `{"name":"Poisoned","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"ends_when_given":"lifted"}],"again":"refused"}`

// lifted is the status that cures it.
const lifted = `{"name":"Lifted","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// wary is a status that Dodge lifts: it ends when the rulebook's dodging is
// given.
const wary = `{"name":"Wary","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_when_given":"dodging"}],"again":"refused"}`
