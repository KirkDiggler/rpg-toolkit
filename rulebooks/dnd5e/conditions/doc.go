// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package conditions holds the effects a creature can have in D&D 5e: the
// named conditions, the data-defined effects authors write, and the readers a
// sheet asks for what they add.
//
// # What is stored, and what is worked out
//
// An effect is stored only when something in play put it there: a spell, a
// status an author gave, a feature a level granted. Its record lives on the
// sheet, is saved with it, and can end. A sheet can also carry a record that
// only keeps a giving for someone else.
//
// What follows from what a creature IS — Dexterity adding its modifier to
// initiative, for every creature, always — is not stored. It is a rule,
// written as data in the same part shape an author's effect compiles to, held
// once in the status package's rules library (status.InitiativeOf), and
// worked out each time it is read.
// So no saved sheet carries it, none needs a migration to gain it, it cannot
// be removed or counted twice, and it is never a status a player "has".
// Ruled on https://github.com/KirkDiggler/rpg-project/issues/990#issuecomment-7034098169.
//
// [Initiative] reads the held effects, each with its source; a sheet adds
// them after the rules.
//
// # A giving, and who holds what
//
// A status given is one giving: the giving's own record, which carries what
// ends it, and one record per receiver, which carries what it changes. Both
// are a [LinkedCondition], with the role LinkedCoordinator or LinkedRecipient.
// [BindDefinition] puts the giving's record on the giver for a status kept up
// by its giver, and on the receiver otherwise. Each receiver has its own
// separate record, even for a mark that changes nothing.
//
// A named entry may instead be kept by its own record, with the role
// LinkedSelfKept: one record on its holder, with no keeper's record beside it,
// no owner and no members. Each of its parts ends only itself or that record,
// so it is bound in an interaction without any owner's claim, and removing it
// removes nothing else. Dodging is written this way; the Dodge ability gives it.
//
// A named entry of parts says how it is told before a roll. By default it
// answers for its holder's own action and is silent for an attack against its
// holder. An entry that declares it answers attacks against its holder is told
// from its one fixed part against its holder, through effects'
// AssessDeclaredPart, the assessment that part's attachment asks at the roll,
// so what is told is what is applied. Such an entry may carry the sentence a
// person wrote for why its row applies, said in place of the part's own
// reason. Dodging declares its bearings: no own action, attacks against its
// holder, and "The target is dodging".
//
// A held record reports its next-turn part's wait on fresh attachment and
// the end of the holder's fight. Attaching a restored record does not report
// another wait. A report leaves the decision to arm a count to world time.
//
// [LinkedCondition.IsHeldByHolder] is true for the receiver's record and for a
// record kept by itself, and false for the giving's record. After [LoadJSON], a caller can ask through the
// optional events.ConditionHoldingProvider without learning the record's role,
// and which application it belongs to through events.ConditionApplicationProvider.
// A condition that does not answer, such as Prone, is held by its holder.
// [DescribeCondition] reads either record back in words. The rulebook's
// Blessed, Baned and Poisoned are written in Go from the same parts an author's
// words compile to; their linked recipient records answer true.
//
// docs/architecture/components/rulebook-dnd5e-status-effects.md follows one
// status from its words to its ending.
package conditions
