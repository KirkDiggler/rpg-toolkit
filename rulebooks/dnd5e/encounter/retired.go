// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// retired.go holds the sentences for words the table's side door used, said
// where each is refused (rpg-project#1583, S6b-2): a guard's style must not
// vanish from a site that loads, so each refusal names the word and what to
// write instead. The dialect (dungeonspec) says them too.

const (
	// RetiredPlay is what a row's `play` word is refused with.
	RetiredPlay = "a style of play is a bundle of the table's rows placed on the creature, not a word a row names: " +
		"write a list that states the table's sender (`<list>: { from: <sender>, rows: [ … ] }`) in a behavior definition's `table:`, " +
		"and a step that picks it on the table's moment"

	// RetiredStateAnswers is what a state's `answers` (its `play: <list>` in the dialect) is refused with.
	RetiredStateAnswers = "no state names a list for a sender: his machine is his style, and a step picks the list on the table's moment " +
		"(`do: [ { pick: <list> } ]` on that moment), the list stating its sender (`from: <sender>`)"
)
