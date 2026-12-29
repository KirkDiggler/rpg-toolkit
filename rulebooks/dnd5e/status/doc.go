// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package status is every status in the 5e rulebook, and the game that gives
// them.
//
// A status is anything that changes a creature, or a place, for a while or
// until something ends it: a condition of the rules, a spell's lasting
// effect, a feature's running state, a monster's trait, an author's
// blessing, a cloud of fog. Every one is a [Status], which is
// effects.Status[Do] from mechanics/effects with this rulebook's kinds. A
// status is data: it answers what the courier asks of it and says what is
// to be done, and the courier does it. Nothing here touches a bus.
//
// # Where a status lives
//
// A [Game] is two lists joined by id: the rulebook's, written in Go
// ([Rulebook], [RulebookGame]), and the world's, written in an author's
// words ([Game.WithWorld]). A site names a status by id and owns none; an
// id the rulebook does not have is the world's. A world entry is compiled
// the first time it is asked for, so one that does not compile fails its
// own giving ([ErrBroken]) and no other. [CheckWorld] and [CheckAuthored]
// check what an author writes where it is written.
//
// [Game.Give] fills a status's holes from its giving and returns it, or
// refuses in words: [ErrNotInGame], [ErrBroken], [ErrNothingGiven] or
// [ErrCannotRead]. A hole is a string in the status that starts with "$";
// only a giving fills one, and author text that starts with "$" is refused.
// [Game.RefusesGiving] says whether a giving is refused before anything is
// paid. A held status saves as [Data] and is given again by [Game.Load].
//
// A saved status whose id is not the rulebook's loads inert when it cannot
// play: held, answering nothing, blocking nobody. [InertOf] says why, as an
// [InertReason].
//
// # An author's words
//
// An author picks words from one table ([Words]) and cannot invent one.
// [CompileStatus] is the one compiler of an author's words; it refuses the
// first wrong word in its own words. [HeldBackWords] lists the words sites
// cannot write yet, which [CompileInput].AllowUnreleased lets the
// rulebook's own code compile.
//
// What a second giving does is one of four agains ([Again]): refused,
// starts over, stacks or one applies.
//
// # What the courier reads
//
// The events a status hears and the facts its "when" reads are typed
// constants ([Attack], [FacetReach] and the rest). The kinds a "do" can be
// are answers ([Mode], [Bonus], [Resistance] ...) and steps ([Apply],
// [DealDamage], [End] ...); each kind's godoc is the courier's contract for
// it. [Tally], [ArmorClassOf], [CritFrom], [UseOf], [CannotAny],
// [CompelledBy] and [SeenFrom] read the answers; [Rows] and [SayDo] say them
// in a player's words.
//
// The README beside this file is the way in, with worked examples that its
// test compiles and gives.
package status
