// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package handplay is a dice table's game on the play leaves: play/game runs
// the steps and says what it waits on, play/pieces carries each move out on
// the dice, and a play/clock Turn keeps whose go it is.
//
// A Table is built from Rules: the pieces' rules, the game's definition, and
// MoveVerbs that say which piece verb each move of the game is. The caller
// deals the players in play order (Deal), the stakes land (Paid), and then
// every move is one verb (Move, Answer, Fold, Settle). Each verb returns the
// events it caused, in the order play/tablegame emits them for the same play,
// and the game's next wait as a value; each is atomic, so a refused verb
// leaves the table as it was.
//
// A game may keep no pieces at all: Rules with no pieces, no Kept and no verbs
// deal no board, and a hand is the game and its clock. Its seats show whose go
// is over and the pot, counts are empty, every total is zero, and a move that
// asks may put its asker out (the game's own out-below rule), which takes the
// seat off the clock as a fold does. Only the game and the clock are saved.
//
// What the game's effects ask for (play/game's Definition.On) comes out of each
// verb as Output.Requested, in the order the moments happened, each request's
// body byte for byte. The table reads none of it: the caller carries each out.
// The first deal is a NewTable then a NextHand, so the first hand's own effects
// are returned too.
//
// A face is its position in its source counting from 1, which is the number a
// table's faces have always been; a piece is its place in a list counting from
// 0. A time is always handed in, and a die is never rolled here: faces and
// totals arrive from the caller.
//
// The package deliberately does not do these things:
//   - hold a coin, a purse or a wallet: a payment is an amount the caller
//     says landed, and winnings leave as shares;
//   - roll a die or make a rulebook roll: an ask is a key, and its answer is
//     a number the caller hands in (design R24);
//   - read a clock: every time arrives in the move;
//   - keep a seat's button, a door, a checker or a teller: the table is a
//     value for the layer above to drive.
//
// Nothing outside this package uses it yet. It sits beside play/tablegame so
// the parity test can play one hand through both and compare their events.
package handplay
