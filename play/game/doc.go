// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package game holds a game's definition in the closed step words, and a game
// in progress: who is playing, the moves offered, the scores, an ask that waits
// for the rulebook's roll, and the settle that names winners and splits the pot.
//
// A Definition is authored data. Its steps are written in seven words (setup,
// open, turns, round, repeat, settle, group), its tests in a closed list, with no
// expressions; Check refuses a word outside the lists by name and says what may
// be written. A Game is the definition in play, and it runs its own steps (R27):
// it keeps where it is (which step, nested inside a repeat), offers only the
// current step's moves, moves on when a step's own test holds, and hands back
// what it waits on as a Wait value: a payment (WaitPay, ended by Paid), a setup
// (WaitSetUp, SetUp), the players' moves (WaitMoves, Apply then Advance), an ask
// by opaque key (WaitAsk, Answer), the counts after a move (WaitCounts,
// Advance), the totals at a settle (WaitSettle, Settle) or the next hand
// (WaitHand, NextHand). Every wait is ended only by the verb named for it, so no
// step can be skipped, and every mutating verb returns Next.
//
// A game plays hand after hand (R28): NextHand resets every PerHand score, the
// once-per-hand marks and the folds, and keeps every other score, so what a
// settle leaves in its From score joins the next hand. EndHand ends a hand
// without a settle.
//
// A group step combines the answers of the players still in, by a named method
// (best or total), into one result read against a shared score, and raises
// another shared score by 1 when the result reaches it. It waits on no one: the
// game resolves it the moment it is entered, in the verb that reached it, and
// emits GroupResolved. Under best the holder of the highest answer wins; a tie
// goes to the higher AnswerInput.Edge, then to the earlier answer. For each
// score a group step reads, the game keeps the edge and the order of each
// player's answer in GameData.Answered; a group step reads only the answers given
// since the last group step read that score, and NextHand clears them too.
//
// Scores belong to the Game, never the Definition. Moves are offered by
// when-tests over counts the caller hands in; a move with uses counts them
// down; a move with an ask waits until Answer hands back a plain result.
//
// The runner always hands back a wait. When nobody is still in, the hand is over
// at once from any step (so Fold always returns); and a repeat whose steps end a
// whole pass without waiting on anyone while its Until does not hold cannot go
// on: the hand is over and a RepeatCouldNotGoOn milestone names the repeat. A go
// in a turns or round step ends only after an OnTurn move, so Check refuses a
// step that offers none, and a repeat's Until reads only players-left or a
// shared score, since it is read after verbs that carry no counts. A player who
// sits a hand out keeps their scores (R28) and finds them when dealt back in.
//
// An Effect may carry When, score tests (reaches and below) that must all hold
// for its request to be handed back. A per-player score is read for the player the
// request goes to; the scores are read as they stand when the verb that caused
// the moment returns; so an effect on HandEnded reads a per-hand score NextHand
// has already reset, and one on Paid or Settled reads the score Settle has
// already written the carry into. StepsEnded is the moment a hand's steps end by play (the
// last step ending, nobody left in, RepeatCouldNotGoOn, a Settle), once, at the
// end of the hand; EndHand, a call-off, does not emit it.
//
// The counts a verb carries apply only to the step that was running when it was
// called; later steps it reaches in the same verb are read with none.
//
// While an ask is open, Apply and Settle return ErrNotNow (wrapping ErrWaiting)
// and Offered lists nothing, so the list and Apply never disagree. Fold and Add
// stay allowed: a player pulled away must be able to fold, and a payment that
// landed must be countable. Folding the player who was asked cancels the ask,
// and Answer then returns ErrNoAsk.
//
// The package deliberately does not do these things:
//   - know a rulebook, a die, a coin or how an NPC decides: it imports only
//     core, and a roll is an ask named by a key;
//   - keep a turn order or read a clock: whose go it is (Active) arrives as an
//     input;
//   - make a payment, a roll or a piece verb: a cost, a setup and an ask are
//     opaque keys the caller carries out;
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
// Every mutating verb returns the milestones it caused as values, never
// publishes, and is atomic: a refused verb leaves the game unchanged. State round-trips through
// ToData and Load, and Load refuses state no verb can produce.
//
// The numbered contract is docs/ideas/play/game/design.md.
package game
