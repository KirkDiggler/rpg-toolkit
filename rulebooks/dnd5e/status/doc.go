// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package status turns a status effect written in an author's words into the
// definition library the conditions package runs.
//
// A status effect is a named piece an author writes and shares — "Well fed",
// say — that changes what a player or an NPC can do (advantage on Charisma
// checks, resistance to fire, a bonus to damage), with rules for how long it
// stays (until the run ends, until the next rest). An author writes it with
// four words: name, changes, maintenance and again.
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
// The four top-level words are settled; the words inside them are still
// placeholders. Both are recorded at
// https://github.com/KirkDiggler/rpg-project/issues/1024.
package status
