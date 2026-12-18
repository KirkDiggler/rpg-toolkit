// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package effects supplies the D&D vocabulary consumed by mechanics/effects.
// It owns mechanical kind meanings, facts, beats, amounts and typed assessment
// contexts, not named conditions, budgets, inventory or persistence.
//
// Bind supplies generic machine/output vocabularies using the same private kind
// table as Assess. A kind validates its complete output before attachment, and
// execution and information use the same domain/guard/amount evaluation. Unknown
// required facts are Depends in information and ErrRuleCannotAnswer in execution;
// a known different domain is not applicable. An absent query describes only.
//
// Origin is immutable provenance from the caller; it is not a stacking address.
// The owning condition supplies End/Changed hooks and decides how to serialize
// its bindings and runtime snapshot. No item package or condition registry is
// imported here, and no Raging implementation or per-source behavior is hidden
// in the vocabulary. Disadvantage is the advantage kind's other direction: the kind
// named is the direction, and one implementation serves both. Save/check advantage, resistance and fixed/class damage
// bonuses are the closed meanings used by the first consumer. Attack advantage
// additionally declares by_holder or against_holder bearing. Target-side execution
// requires exact local identity and captured configuration in authoritative facts;
// it does not relabel the target as the actor. ProjectPartOutput and
// AssessConfiguredOutput carry owned definitions through that same meaning.
// AssessDeclaredPart answers a part declaration through it with no holder's
// runtime; it refuses an invalid ref, an empty holder or display name, and for
// a part against its holder an empty source, as binding does.
//
// PartTemplate describes unbound authored meaning; ValidatePartTemplate reports
// its kind-owned benefit/maintenance class and capabilities without runtime IDs.
// Damage and save/check advantage are independent payload parts alongside
// resistance. Authored guards use supported frame facts, never private state;
// unsupported fields are refused. Templates/declarations own detached copies
// through Clone when crossing binding or snapshot boundaries.
//
// BindPart selects reusable local recipes from that same kind table. Concentration
// requests a saving-throw follow-up (Constitution unless it names another ability) from positive applied damage and has no duration counter;
// duration owns its counter/grace separately. End-on and until-empty policies are
// independent lifecycle parts. Combat-activity upkeep owns attack/applied-damage
// flags and optional first-end grace, not a clock or concentration. End-on selects
// rest, combat-start, combat-end, run-end, next received turn-start or
// dropped-to-zero for its holder.
// Actual last-member loss reports the source-neutral members_empty cause.
// Resistance reuses its existing incoming fold.
// Roll modifiers are query-only, describe signed dice with selection metadata, and
// never subscribe a second roll handler. DescribeRoll and Assess share the kind's
// applicability; RollQuery names an actual recipient roll, not a caster's outgoing
// save-shaped action. InspectPart returns maintenance facts without exposing bag
// interpretation to callers. Registry/transport integration is owned above this
// vocabulary; parts neither select targets nor remove another holder's conditions.
//
// # Parts that end a giving or ask a question
//
// Beyond the first consumer's parts, the kind table holds the endings a status
// is written with: lapse, end_when_given, end_after_given and end_on_save, and
// the benefits disadvantage, hit_point_maximum, initiative_bonus and cannot.
// A part that waits for a giving reacts either to the recipient's application
// or to an event for a giving that attaches nothing. One shared guard
// excludes coordinator records. end_on_save and concentration cannot roll:
// each appends a follow-up question for the layer
// that published the event to answer. Round counts also belong outside the
// rules: a part can describe its committed begin or scale change for the
// record to publish, and only a lapse for its own count ends it. A next-turn
// end_on part also reports its active wait for the record to publish. The
// rules do not arm a count for it; they can end it on its turn start or its
// own named lapse. SayPart and SayEndReason give every part its words.
//
// The vocabulary of parts is in README.md beside this file. How an author's
// words become parts is in the status package's README, and one status is
// followed from its words to its ending in
// docs/architecture/components/rulebook-dnd5e-status-effects.md.
package effects
