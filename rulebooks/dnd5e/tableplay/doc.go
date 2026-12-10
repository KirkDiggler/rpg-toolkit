// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package tableplay is what a D&D table adds to a written game: coins as money, the host every payment goes through, how a guard plays, and who is dealt in.
//
// The game in progress, its dice and its pot, is a play/game run on
// play/pieces and a play/clock Turn, driven here through the internal
// handplay engine; the authored game is built from the table's settings in
// definition.go. This package keeps the seats and the button, and seats guards
// and players at an authored table,
// takes stakes in coins, plays the guards' seats by one keep rule, and settles
// each hand into wallet changes, for guards as for players. The table holds no coin: a stake and a cheat's use are asked of the host.
//
// It holds no state between calls: every verb takes the sitting's data
// (SittingData) and returns the new data, the steps that happened in causal
// order, and the wallet changes the host must apply. A verb never changes the
// data it was given. It owns no event bus and no repository. Randomness
// arrives as a Roller, so a test scripts every die and the host decides where
// real dice come from. The host applies each WalletChange to the player's
// sheet; the table never touches a sheet.
//
// The game's own names for the pot, the hand, the button and the turn ([Game.Words])
// are carried as written to every view; the table derives nothing from a name.
//
// A table plays a WRITTEN game ([Game.Authored], a [GameRules]): the game's own
// steps, moves and scores, read as they stand. A game of pieces is played by the
// table's cup code and a game with none by its written steps alone; README.md
// reads the package in order and lists the behaviours that live in Go. EVERYTHING THE TABLE ASKS ITS
// HOST IS A REQUEST OF A KIND, through the one [Host]: a roll, a passive score
// or the coin a seat holds (each a read), a payment or a status given (each a
// change, asked "would you?" before any roll of the move and "do it" after). The
// kinds a game names are checked against the host's when the table is built, by
// name, and every request carries the run's other members. [Play] makes a move of
// an authored game whose ask is a read request: the host answers it for a total,
// the total is answered to the game, and the game judges it. A move may have the
// game's effects on its ask failing (a change request, such as a status given);
// the table never builds one, it asks the host. A guard in such a game is asked at
// his turn which move to make ([Moment.AsksAt]): a row `make: { <move>: {} }` names
// a move of the game, made through the one path [Play] uses after the checks the
// default runs; with no answer, or one that names a move he cannot make now (the
// skip and its reason are recorded), he makes the first on-turn move the game lists
// that moves no piece and offers him, inline.
package tableplay
