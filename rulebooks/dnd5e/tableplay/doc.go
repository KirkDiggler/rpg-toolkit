// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package tableplay is what a D&D table adds to a dice game: coins as money, the Door every payment goes through, how a guard plays, and who is dealt in.
//
// The game in progress, its dice and its pot, is a play/game run on
// play/pieces and a play/clock Turn, driven here through the internal
// handplay engine; the authored game is built from the table's settings in
// definition.go. This package keeps the seats and the button, and seats guards
// and players at an authored table,
// takes stakes in coins, plays the guards' seats by one keep rule, and settles
// each hand into wallet changes, for guards as for players. The table holds no coin: a stake and a cheat's use are asked of the host's Door.
//
// It holds no state between calls: every verb takes the sitting's data
// (SittingData) and returns the new data, the steps that happened in causal
// order, and the wallet changes the host must apply. A verb never changes the
// data it was given. It owns no event bus and no repository. Randomness
// arrives as a Roller, so a test scripts every die and the host decides where
// real dice come from. The host applies each WalletChange to the player's
// sheet; the table never touches a sheet.
//
// A table plays either the dice game its settings describe or an AUTHORED game
// ([Game.Authored], a [GameRules]): the game's own steps, moves and scores, read
// as they stand, and named nowhere in this package. [Play] makes a move of an
// authored game whose ask is a saving throw (`save:<ability>`): the save is
// rolled through [Checker.RollSave], the total is answered to the game, and the
// game judges it. A move may name a status to give when its save puts its seat
// out (a give-status effect of the game on the move's ask failing, until the registry of kinds); the table never builds it, it asks the host's
// [Statuses] to give it. A guard in such a game makes the one on-turn move that
// moves no piece the game offers him, inline.
//
// The story is rpg-project#1458 (table games); the authored game is
// rpg-project#1605 (the base game).
package tableplay
