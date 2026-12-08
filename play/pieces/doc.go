// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package pieces holds pieces with a face and a value, and the places they sit in.
//
// A Board gives each player the same places. A piece comes from a source (a
// die, whose faces are named and each carry a stated value), sits in a place,
// and shows one of its source's faces or none (NoFace). A place states who
// may see its pieces (Seen), whether a view shows only a count (CountOnly),
// and how long after a roll filled it a reveal must wait (ShownAfterSeconds).
// The verbs are Roll, Reveal, Move and Turn; Pieces is the whole truth, ViewFor
// is what one viewer may see, and Sum adds the stated values of a place.
//
// The package deliberately does not do these things:
//   - roll a die: every face arrives from the caller (R7);
//   - read a clock: every time arrives from the caller (R6);
//   - decide whose go it is, or what a game is: a game above the board says
//     which verb comes next;
//   - hold decks, finite supplies, deals or draws, match patterns or find a
//     best subset: each waits for the game that brings it (design R16 of
//     rpg-project ideas/base-game/design.md);
//   - judge a turned face: Turn changes a face and reports the old one, and
//     whether that was allowed or noticed belongs to the composition;
//   - know any rulebook word, or publish an event.
//
// Milestones carry the whole truth, hidden faces included (a rolled cup, a
// turned face): like Pieces they are for the host, never for a viewer. What a
// viewer may see comes only from ViewFor.
//
// Every verb takes one Input and returns the milestones it caused in its
// Output (R3, R4); a refused verb leaves the board unchanged (R5). State
// round-trips through ToData and LoadBoard (R8), and LoadBoard refuses state
// no verb can produce (R9).
//
// The numbered contract is docs/ideas/play/pieces/design.md.
package pieces
