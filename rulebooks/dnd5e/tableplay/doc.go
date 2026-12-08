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
// The story is rpg-project#1458 (table games).
package tableplay
