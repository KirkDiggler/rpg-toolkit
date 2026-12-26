// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package status turns a status effect written in an author's words into the
// definition library the conditions package runs.
//
// A status effect is a named piece an author writes and shares — "Well fed",
// say — that changes what a player or an NPC can do (advantage on Charisma
// checks, resistance to fire, a bonus to damage), with rules for how long it
// stays (until the run ends, until the next rest). An author writes its name,
// changes, maintenance and again, and may also write kept_by and when_given.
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
// # Held-back words
//
// The turns key of ends_after_given and the word turns_halve_when_given are
// built in the rules and not released to sites. [Words] lists only released
// words, keys, and values; [Compile] refuses a held-back form unless its input
// sets AllowUnreleased. [HeldBackWords] returns the list.
//
// The cannot values move, act, notice and speak are released. For notice,
// sheets answer zero sight and passive Perception, and the encounter
// withholds spoken words. The next session slice forwards that fact and
// uses the creature sheet's passive Perception answer.
//
// kept_by: giver is released in this compiler: the giver holds the giving's
// own record with its endings until it ends or the last receiver leaves (see
// the [kept-status run record]). The giver must be a member with a sheet to
// hold the record. The next session slice wires the shared giving and its timer.
//
// # The giver's numbers
//
// Three numbers belong to the one who gives a status, not to the status, and
// are not words: [Until].Rounds, [Until].Turns and [Until].Save, set on
// [CompileInput].Until. Each adds one ending to the ones the status writes.
//
// At a site, ends_after_given takes status and rounds. The whole table also
// accepts turns instead of rounds. The rules count the holder's turns; world
// time counts rounds. The round forms are released in the compiler:
// ends_after_given begins a named count and rounds_halve_when_given scales
// only the giver's unnamed round count. A server needs a session that wires
// the begin, scale, and lapse messages before a site can run those words.
//
// The README beside this file is the way in: every word, what it compiles to,
// the stories under testdata/stories, and an order to read the code in. The
// architecture page docs/architecture/components/rulebook-dnd5e-status-effects.md
// follows one status from its words to its ending.
//
// # The kinds and a game's statuses
//
// The package also holds what the 5e rulebook brings to the statuses of
// mechanics/effects (see docs/ideas/statuses-are-data/ at the repository
// root): the events a status hears and the facts its "when" reads, as typed
// constants ([Attack], [FacetReach] and the rest); the kinds a "do" can be,
// answers such as [Mode], [Bonus] and [Resistance] and steps such as
// [Apply], [AskSave] and [DealDamage]; [Decode] and [Encode] for a status
// written as data; [Fill], [Taken], [Rows] and [SayDo] for whoever carries
// the dos out; and [Game], a game's statuses: the rulebook's, written as Go
// values, and a site's, saved with the game, joined by id and checked whole.
// A held status saves as [Data] and loads again through [Game.Load].
//
// The word compiler above ([Compile]) still targets the conditions library;
// it moves onto these statuses in the plan's task 3.
//
// The words the real conditions need are here too: questions such as [Can],
// [Appearance], [Wield] (the "weapon" event) and [Sheet], with the answers
// that belong on them ([Cannot], [Show], [Use], [Compelled], [LeaveAt] on
// [Damaged], [Base], [CritRange]); events the host fires ([FightStart],
// [Targeted], [Rolled], [OtherAttacked], [LeavingReach], [DroppedToZero],
// [Lapsed] and the rest); and the steps an
// author's when_given acts become ([Heal], [Pass], [Relocate], a [Show]
// with a [Screen]). Each kind's godoc is the courier's contract for it.
// [Tally], [ArmorClassOf], [CritFrom], [UseOf], [CannotAny], [CompelledBy]
// and [SeenFrom]
// do the reading, and [Game.Check] refuses a kind on an event that can never
// deliver it.
//
// What a second giving does is one choice per status (rpg-project#1932),
// and the paragraph on again above is superseded by it: again is
// "refused", "starts over", "stacks" or "one applies" ([Again]), the
// leaf's ignore, replace, stack and overlap. A refused one is refused at
// a door a player chose, in words, before anything is paid
// ([Game.RefusesGiving]); "ignored" is no longer a word.
//
// A place is a holder that is not a creature (rpg-project#1932): a
// stretch of the map that a cast opens (Fog Cloud's cloud, under the
// cast's link) or a site places, holding statuses as a creature does.
// Its statuses are given, saved, loaded and ended as a creature's are; a
// place has no sheet, and nothing asked of a place reads one. Where the
// place is, and who stands in it, is the encounter's and is never stored;
// what it holds is the host's, beside the sheets. What a place does is its
// statuses' effects: an [Obscures] answer on [Sight] takes sight away, as
// far as an observer's [SeesThrough] does not counter it ([ReadVeils]);
// steps heard on the occupant events ([Entered], [Left],
// [OccupantTurnStart]) reach the creature with To [PartOccupant]; and what
// a site's place gives a creature records [OriginPlace].
//
// There are no site statuses (rpg-project#1932): a game's statuses are the
// rulebook's and the world's list ([Game.WithWorld]), and every line above
// that joins a site's statuses to a game is superseded by it. An id the
// rulebook does not have is the world's, with no prefix; a world entry
// whose name the rulebook takes is left out ([InertClash]); every held id
// that is not the rulebook's loads inert when it cannot play, and
// [Game.Unknown] keeps an id that is nobody's loud. A site's blocks are
// checked together by [CheckAuthored].
//
// The conditions library is gone, and Compile and CompileOutput with it:
// every line above that names Compile, CompileOutput.HoldsNothing or
// CompileOutput.Again, or says the word compiler targets the conditions
// library, is superseded. [CompileStatus] is the one compiler of an
// author's words; it reads the same [CompileInput] and refuses with the
// same words. The stories under testdata/stories went with the old story
// bench; the statuses tell them again in compile_status_stories_test.go.
//
// relocate is written alone: the place is the giving's, never the
// status's, since a status a world owns names no one site's region. It
// compiles to a [Relocate] whose To is the giving's [PlaceHole], and
// [Game.Give] refuses a giving that names no place, as non-empty text, in
// words ([ErrNothingGiven]). The line above that says relocate names a
// place by its id and takes any non-empty text is superseded. No author
// text may start with "$", the status shape's mark of a hole: written by
// an author it would leave one by accident.
//
// [kept-status run record]: https://github.com/KirkDiggler/rpg-toolkit/blob/main/rulebooks/dnd5e/knowledge/runs/2026-12-10-a-status-can-be-kept-up-by-its-giver.md
package status
