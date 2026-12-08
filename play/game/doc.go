// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package game holds a game's definition in the closed step words, and a game
// in progress: who is playing, the moves offered, the scores, an ask that waits
// for the rulebook's roll, and the settle that names winners and splits the pot.
//
// A Definition is authored data. Its steps are written in six words (setup,
// open, turns, round, repeat, settle), its tests in a closed list, with no
// expressions; Check refuses a word outside the lists by name and says what may
// be written. A Game is the definition in play: moves are offered by when-tests
// over counts the caller hands in, a move with uses counts them down, and a
// move with an ask waits on it by an opaque key until Answer hands back a plain
// result. Scores belong to the Game, never the Definition.
//
// The package deliberately does not do these things:
//   - know a rulebook, a die, a coin or how an NPC decides: it imports only
//     core, and a roll is an ask named by a key;
//   - keep a turn order: whose go it is arrives as an input;
//   - hold pieces or places: their counts are handed in by name;
//   - evaluate expressions or compare players beyond the winner rule;
//   - publish, roll, read a clock, or take a context.
//
// While an ask is open, Apply and Settle return ErrWaiting and Offered lists
// nothing, so the list and Apply never disagree. Fold and Add stay allowed: a
// player pulled away must be able to fold, and a payment that landed must be
// countable. Folding the player who was asked cancels the ask, and Answer then
// returns ErrNoAsk.
//
// Every verb returns the milestones it caused as values, never publishes, and is
// atomic: a refused verb leaves the game unchanged. State round-trips through
// ToData and Load, and Load refuses state no verb can produce.
//
// The numbered contract is docs/ideas/play/game/design.md.
package game
