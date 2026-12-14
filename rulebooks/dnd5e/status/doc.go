// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package status turns a status effect written in an author's words into the
// definition library the conditions package runs.
//
// A status effect is a named piece an author writes and shares — "Well fed",
// say — that changes what a player or an NPC can do (advantage on Charisma
// checks, resistance to fire, a bonus to damage), with rules for how long it
// stays (until the run ends, until the next rest). An author writes its name,
// changes, maintenance and again, and may also write kept_by and when_given.
//
// A status may instead be only what it does when given: write name and
// a when_given of at least one act and no changes, and the status holds nothing. It writes no
// maintenance (nothing ends it) and no again (every giving does its
// when_given), and compiles to its acts and no library; see
// [CompileOutput.HoldsNothing]. A status writes changes, when_given, or both.
//
// again says what a second giving of a status does: "ignored", or "starts
// over", where a second giving does what a first does and its count of rounds
// starts over. [Compile] returns it as [CompileOutput.Again] for whoever gives
// the status; this package does not act on it.
//
// The engine owns the list of changes and maintenance rules. An author can
// only pick from them, never invent one: every word an author may write, where
// it may appear, its allowed values and its plain-English label are one table
// in this package (see [Words]). [Compile] reads only that table, so renaming
// a word is a one-line change there and nowhere else.
//
// A status may also say what it does when it is given, in
// when_given. It is done at a first giving; done again at a second giving only
// when the status says again: starts over; and done at every giving when the
// status holds nothing. The acts are heal, fade_out, words, rounds, relocate and fade_in, in the order
// written. A fade_out is closed by a fade_in before another opens, and words are
// shown only between them. relocate names a place by its id; this package knows
// no places, so it takes any non-empty text and the host checks that it names
// one. Compile returns these as [WhenGivenAct]s for the caller to run; nothing
// here runs them.
//
// # Held-back words
//
// Three maintenance words are built in the rules and not yet released to
// sites: ends_after_given, turns_halve_when_given, and rounds_halve_when_given.
// [Words] lists only released words and values, and [Compile] refuses a
// held-back word unless its input sets AllowUnreleased.
// [HeldBackWords] returns the list; releasing a word is deleting its line from it.
//
// The cannot values move, act, notice and speak are released. For notice,
// sheets answer zero sight and passive Perception, and the encounter
// withholds spoken words. The next session slice forwards that fact and
// uses the creature sheet's passive Perception answer.
//
// kept_by: giver is released in this compiler: the giver holds the giving's
// own record with its endings until it ends or the last receiver leaves (see
// the [kept-status run record]). The giver must be a member with a sheet to
// hold the record. The next session slice wires the shared giving and its timer.
//
// # The giver's numbers
//
// Three numbers belong to the one who gives a status, not to the status, and
// are not words: [Until].Rounds, [Until].Turns and [Until].Save, set on
// [CompileInput].Until. Each adds one ending to the ones the status writes.
//
// With ends_after_given, write status and exactly one of turns and rounds.
// The holder's turns are counted by the rules. Rounds of world time are counted
// outside the rules: the round form begins a named count, and
// rounds_halve_when_given scales only the giver's unnamed round count. The
// keeper of world time receives begin or scale messages and tells the record
// when the matching count is up.
//
// The README beside this file is the way in: every word, what it compiles to,
// the stories under testdata/stories, and an order to read the code in. The
// architecture page docs/architecture/components/rulebook-dnd5e-status-effects.md
// follows one status from its words to its ending.
//
// [kept-status run record]: https://github.com/KirkDiggler/rpg-toolkit/blob/main/rulebooks/dnd5e/knowledge/runs/2026-12-10-a-status-can-be-kept-up-by-its-giver.md
package status
