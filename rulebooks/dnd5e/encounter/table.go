// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/sound"
)

// table.go is THE CREATURE'S TABLE, and this file is the RULEBOOK'S HALF of
// it (rpg-project#465, ideas/creature-table/design.md).
//
// A creature decides by rolling on an authored weighted table, and four things
// load that die: the rulebook's default for its kind, the author's orders, its
// own temperament, and what it has seen and suffered.
//
// # The evaluator moved, and the move is the point
//
// The table is not a D&D idea. Kirk, 2026-09-18: "that it is not dnd specific
// makes it a welcome addition to the mind package which can be used in any
// rulebook and is good validation of its composability." So the policy
// primitive lives in mind/behavior beside mind/perception — perception says
// what a creature KNOWS, behavior says what it DOES with that — and what is
// left here is everything that knows D&D:
//
//   - building the [Facts] from this composition's own board: reach, sight,
//     memory and the deeds done to a member (facts.go);
//   - executing the words: a swing through the [Striker], a walk through
//     [Encounter.Route] and the step that provokes (tabledriver.go, clocks.go);
//   - naming the two verdicts an option is answered under, and refusing a
//     word under a key it is not legal on (below);
//   - the authoring dialect (dungeonspec), the persistence (data.go) and the
//     beats (answer.go).
//
// # Why the names are aliased rather than re-declared
//
// Every type below is the SAME type mind/behavior owns, under the name this
// module and its callers already say. An alias is not a second representation
// — it is one type with a local spelling — and it keeps `MemberInput.Table`,
// `MonsterView.Temper` and `Decision.Pick` reading as they always have. A
// wrapper struct would have been the dual representation this repo bans.

// The creature's policy and its parts, as mind/behavior declares them.
//
// A caller that only ever touches this composition need not know the module
// exists; a caller that wants to build a table without a board can import it
// directly and hand the result to [MemberInput.Table].
type (
	// AnswerKey is one trigger of a creature's table.
	AnswerKey = behavior.AnswerKey

	// Table is one creature's whole policy, keyed by what happened.
	Table = behavior.Table

	// Answer is ONE entry in a trigger's table.
	Answer = behavior.Answer

	// When is a condition on what this creature holds.
	When = behavior.When

	// HeardWhen is a `heard: { kind, within }` condition (rpg-project#569 R4).
	HeardWhen = behavior.HeardWhen

	// Sound is one heard report: a kind, where it was made, and when — never
	// who made it (R4). What a creature holds on the sounds channel, projected
	// onto [MonsterView.Sounds] and [Facts.Sounds].
	Sound = sound.Sound

	// EnemyWord is a `when: { enemy: … }` band.
	EnemyWord = behavior.EnemyWord

	// ThreatWord is a `when: { threat: … }` condition's value: who else
	// could reach the cell a row lands on (rpg-project#671, dash.go).
	ThreatWord = behavior.ThreatWord

	// DeedScope says whose deed a `when: { <deed>: … }` condition is about:
	// the creature itself (the default), its own side, or the creature as
	// the doer (rpg-toolkit#1883).
	DeedScope = behavior.DeedScope

	// Selector names what a word acts on.
	Selector = behavior.Selector

	// Search is `search: { distance: N, heading: <word> }`: how far on from
	// a lost trail the creature walks before it gives up (rpg-project#668
	// R4), and which heading it follows (rpg-project#679 R10).
	Search = behavior.Search

	// SearchHeading is the sealed word a search follows: went, faced, left
	// or right.
	SearchHeading = behavior.SearchHeading

	// SelectorWord is a selector's word.
	SelectorWord = behavior.SelectorWord

	// Temper is the temperament loading a creature's die.
	Temper = behavior.Temper

	// TemperProfile is what a temperament word multiplies by.
	TemperProfile = behavior.TemperProfile

	// Facts is what a [When] reads — built here, in facts.go, against this
	// composition's own board.
	Facts = behavior.Facts

	// HeldDeed is one deed a creature holds against itself.
	HeldDeed = behavior.HeldDeed

	// Candidate is one eligible entry as the die saw it.
	Candidate = behavior.Candidate

	// Pick is one roll on one key: who was eligible, what the die said, and
	// which entry fired.
	Pick = behavior.PickOutput
)

// Layer returns `over` laid on `base`: for each key, the nearer layer wins
// WHOLESALE. Re-exported so a host that only imports this composition can
// stack the rulebook's default under an author's orders.
var Layer = behavior.Layer

// The bands and selector words, re-exported so the authoring dialect refuses
// by the same names the evaluator reads.
const (
	// EnemyReach holds when an opposed member is within this creature's reach
	// AND it can attack this pick (R11, rpg-project#569): reach is a statement
	// about striking. With no attack affordable — always, on the world clock —
	// nothing is in reach, and `seen` (or `remembered`) holds instead, so the
	// five bands stay exclusive and a creature that cannot swing still has
	// its alarm and patrol rows.
	EnemyReach = behavior.EnemyReach

	// EnemySeen holds when one is in sight and NONE is in reach.
	EnemySeen = behavior.EnemySeen

	// EnemyRemembered holds when none is in sight but one is held.
	EnemyRemembered = behavior.EnemyRemembered

	// EnemyLost holds when none is in sight or remembered but one is held
	// lost: the creature went to the remembered cell and found nobody
	// (rpg-project#668 R3).
	EnemyLost = behavior.EnemyLost

	// EnemyNone holds when none of the four does.
	EnemyNone = behavior.EnemyNone

	// EnemyWalk holds when a walk this turn puts the foe in reach
	// (rpg-project#671, [moveBuys]).
	EnemyWalk = behavior.EnemyWalk

	// EnemyDash holds when only a dash this turn puts the foe in reach.
	EnemyDash = behavior.EnemyDash

	// EnemyFar holds when not even a dash this turn puts the foe in reach.
	EnemyFar = behavior.EnemyFar

	// ThreatNone holds when nobody but the row's target could reach where
	// the row lands, with a walk or a dash ([threatJudge]).
	ThreatNone = behavior.ThreatNone

	// ThreatWalk holds when another foe could walk into reach of where the
	// row lands, and swing.
	ThreatWalk = behavior.ThreatWalk

	// ThreatDash holds when another foe could reach where the row lands only
	// by dashing.
	ThreatDash = behavior.ThreatDash

	// HeadingWent follows the way the quarry went: its last seen step.
	HeadingWent = behavior.HeadingWent

	// HeadingFaced follows the way the quarry faced when last seen.
	HeadingFaced = behavior.HeadingFaced

	// HeadingLeft turns a quarter left off the held heading.
	HeadingLeft = behavior.HeadingLeft

	// HeadingRight turns a quarter right off the held heading.
	HeadingRight = behavior.HeadingRight

	// SelectorEnemy is the nearest opposed member in sight, else remembered.
	SelectorEnemy = behavior.SelectorEnemy

	// SelectorAttacker is who last landed an attack on this creature.
	SelectorAttacker = behavior.SelectorAttacker

	// SelectorActor is the actor of the deed this entry's `when` named.
	SelectorActor = behavior.SelectorActor

	// SelectorSound is where the freshest sound this creature holds was made
	// (rpg-project#569 R10): legal on `toward` and `away`, refused on
	// `attack`. Resolved here ([TableDriver]); sealed in mind/behavior.
	SelectorSound = behavior.SelectorSound

	// SelectorAlly is the nearest member on a side this creature's own
	// faction is allied with, in sight else remembered (rpg-project#717):
	// legal on `toward`, `dash` and `away`, refused on `attack`. "Follow" is
	// `{ when: { enemy: none }, toward: ally }`. Resolved here
	// ([TableDriver]); sealed in mind/behavior.
	SelectorAlly = behavior.SelectorAlly
)

// EnemyWords and SelectorWords are the sealed vocabularies, for the dialect's
// refusals.
var (
	// EnemyWords is every value `enemy:` takes, nearest band first.
	EnemyWords = behavior.EnemyWords

	// SelectorWords is every selector word.
	SelectorWords = behavior.SelectorWords

	// WhenDeeds is every word a `when: { <deed>: { within: N } }` may name,
	// in the author's own past tense.
	WhenDeeds = behavior.WhenDeeds

	// DeedScopes is every scope a deed condition may name — the creature
	// itself (the empty string, and the default), its own side, or the
	// creature as the doer (rpg-toolkit#1883).
	DeedScopes = behavior.DeedScopes
)

// The three scopes a `when: { <deed>: { within: N, … } }` may carry, read
// from the evaluator's own declaration so a scope the composition fills and a
// scope the dialect refuses cannot drift apart.
const (
	// ScopeSelf is a deed against the creature itself — what omitting the
	// scope means, and what every document written before scopes means.
	ScopeSelf = behavior.ScopeSelf

	// ScopeAlly is a deed against somebody on this creature's own side. WHO
	// that is comes from the stance graph ([Encounter.IsAllied]), so the
	// reading follows a disposition that changes.
	ScopeAlly = behavior.ScopeAlly

	// ScopeActor is a deed the creature did — the fact a pause reads.
	ScopeActor = behavior.ScopeActor
)

// DeedVerbFor is the deed a `when` word reads: the verb the deeds channel
// files it under, for the word the author wrote.
var DeedVerbFor = behavior.DeedVerbFor

// The one trigger an author may write a TABLE for, and the two verdicts an
// OPTION is answered under (rpg-project#569, the mad king use case R2).
//
// A TABLE IS WHAT A CREATURE DOES WITH TIME. Having time is not a D&D idea at
// all, and mind/behavior names it because a creature given time and eligible
// for nothing HELD its turn — a different answer from the silence an
// unmatched event produces.
//
// WHAT A CREATURE ANSWERS WHEN SPOKEN TO LIVES ON THE OPTION THAT WAS SPOKEN.
// The four verb-keyed table keys this replaced (`intimidated`,
// `intimidate_failed`, `persuaded`, `persuade_failed`) keyed the answer by the
// VERB, which meant a creature could answer a threat only one way however it
// was phrased, and a line that rolled any other skill had nowhere to put its
// answer at all. An option carries its own success and failure rows, and the
// verdict is the key the die is rolled under.
//
// FAILURE STILL HAS ROWS OF ITS OWN, and that is still deliberate: "a failed
// Intimidate that raises the alarm makes attempting worse than not
// attempting" (the shenanigans design). An option with no rows for the
// verdict that happened does nothing at all and writes no answer beat —
// absent means absent, not "the creature shrugged".
const (
	// AnswerTime is what the creature does when it has time: its turn in a
	// fight, or a round of the world (worldtime.go).
	//
	// THE ONE TABLE KEY, and the reason there is no `attacked` event key:
	// what a creature does about being attacked is decided when it next has
	// time, reading `attacked: {within: N}` — which is what the retired
	// retaliator preset's grudge did in Go, moved into the author's sight.
	AnswerTime = behavior.KeyTime

	// AnswerTable is what a creature answers when a game table asks how it
	// plays (rpg-project#1560): a seat being asked is a new trigger, so it
	// gets a key. It is asked for with [Encounter.AnswerNow], which rolls the
	// creature's rows with the CALLER's die and tells nobody. It takes one word,
	// `play`, and `play` is legal under no other key.
	AnswerTable AnswerKey = "table"

	// AnswerMove is the key a LIST is judged under when a step on a table beat
	// ([TableBeatDealt], [TableBeatRolled]) picks it (rpg-project#1562, ruling
	// 21): what a creature does at a table game. It is no key an author
	// writes (the list has the author's own name); it is the key the list's
	// rows are judged by. It takes one word, `move`, and `move` is legal under
	// no other key.
	AnswerMove AnswerKey = "move"

	// AnswerSuccess is the verdict an option's [Option.Success] rows are
	// rolled under: the check was beaten. It is the `key` an answered beat
	// reports for that pick.
	AnswerSuccess AnswerKey = "success"

	// AnswerFailure is the verdict an option's [Option.Failure] rows are
	// rolled under: the check was missed.
	AnswerFailure AnswerKey = "failure"
)

// TableKeys is every key a table may name — [AnswerTime] and [AnswerTable]. EXPORTED
// because the authoring dialect refuses every other key by name and must list
// the ones it takes, and a second copy of the list there is the drift this
// variable exists to prevent.
var TableKeys = []AnswerKey{AnswerTime, AnswerTable}

// OptionKeys is the two verdicts an option is answered under, in authored
// order: the beaten one, then the missed one. Exported for [TableKeys]'
// reason.
var OptionKeys = []AnswerKey{AnswerSuccess, AnswerFailure}

// RetiredTableKeys is the four verb-keyed social keys that retired to options
// (rpg-project#569 R2). A key this build once understood is refused BY NAME
// with where it went, never as a bare unknown trigger — the author who wrote
// it had a meaning, and an old blob carrying one is a save from before the
// move. Exported so the authoring dialect refuses the same four by the same
// list.
var RetiredTableKeys = []AnswerKey{"intimidated", "intimidate_failed", "persuaded", "persuade_failed"}

// IsRetiredTableKey reports whether a key is one of [RetiredTableKeys].
func IsRetiredTableKey(key AnswerKey) bool {
	for _, retired := range RetiredTableKeys {
		if key == retired {
			return true
		}
	}

	return false
}

// TemperWords is the three temperaments this build multiplies by, sealed
// HERE as well as in the rulebook that ships their numbers.
//
// mind/behavior SEALS NOTHING: it multiplies any word that arrives with a
// profile, which is what lets a second rulebook ship its own vocabulary. The
// list is a D&D fact, and it lives twice on purpose — the profiles are content
// in rulebooks/dnd5e, this composition cannot import the rulebook (C1), and it
// still has to refuse `temper: brave` on the author's form rather than at the
// table. A test in the module that imports both is where the two agree.
var TemperWords = []string{"soldier", "coward", "aggressive"}

// ValidTemperWord reports whether a word is one of [TemperWords]. Exported
// because the authoring dialect refuses every other word by name.
func ValidTemperWord(word string) bool {
	for _, known := range TemperWords {
		if word == known {
			return true
		}
	}

	return false
}
