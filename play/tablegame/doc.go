// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package tablegame holds a dice game in progress at a table: seats, the button, dice kept between rolls, the pot, and who is paid.
//
// A Table is pure state with verbs: seats sit and leave, a hand opens at a
// stake, the seat whose turn it is rolls the dice it has not kept and keeps
// some of them, and when every seat still in is done the hand settles and the
// pot is split among the best totals. The shape of the game is data: Rules
// names the dice, the faces, how many dice a seat must keep from each roll,
// how each face scores, and whether the lowest or the highest total wins.
//
// The pot and the carry change only in OpenHand, Settle, AddToPot, TakeFromPot
// and CallOff, and in a Fold that empties the hand (the pot becomes the carry).
// Each conserves coins (R6): what leaves is returned as a value, what enters
// is given by the caller, and the table has no opinion about when AddToPot,
// TakeFromPot or CallOff is used.
//
// The package deliberately does not do these things:
//   - roll a die: every face arrives from the caller (R7);
//   - hold a purse or move coins: the table reports amounts as values and the
//     caller moves them (R6);
//   - judge a changed face: SetFace changes a die and reports what it was and
//     what it is, and whether that was allowed or noticed belongs to the
//     composition (R11);
//   - know the rules of any game above the table, a house pay rule, seats
//     rolling at once, scoring by combinations, event publication, or
//     concurrency safety.
//
// Every verb takes one Input and returns the milestones it caused, in causal
// order, in its Output (R3, R4); it never publishes. A refused verb leaves the
// table unchanged (R5). State round-trips through ToData and LoadTable (R8),
// and LoadTable refuses state no verb can produce (R9).
//
// The numbered contract is docs/ideas/play/tablegame/design.md.
package tablegame
