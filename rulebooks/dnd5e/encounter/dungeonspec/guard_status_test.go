// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// guard_status_test.go is `status:` in a routine's GUARD words
// (rpg-project#1561): a transition's `when` asks whether the creature itself
// holds a site status, through the same facts a table's `status` condition
// reads. Played on the smallest site.

// statusGuard is the native guard that asks whether the creature holds id.
func statusGuard(id string) string {
	return `{ fact: { name: "status:` + id + `", op: eq, value: true } }`
}

// guardSite is the small site with a routine that moves ready -> loud on
// `time` while its guard holds, with the statuses given.
func guardSite(statuses, when string) string {
	return v4With(statuses+calmWorld+"behaviorDefinitions:\n  moody:\n    recipe:\n      ref: site:behaviors:moody\n"+
		"      initial: ready\n      states:\n        ready:\n          transitions:\n"+
		"            - { on: time, when: "+when+", to: loud }\n"+
		"            - { on: time, do: [{ pick: time }] }\n"+
		"        loud:\n          transitions:\n            - { on: time, do: [{ pick: time }] }\n"+
		"    table: { time: [ { hold: {} } ] }\n",
		"    propBindings:\n      table: { holdable: true }\n"+
			"    monsterBindings:\n      goblin-1:\n        faction: watch\n        behaviors:\n          - id: mood\n            use: moody\n")
}

// calmWorld keeps the creature and the party at peace, so the world's time can
// pass for it with no fight to hold it.
const calmWorld = "factions:\n  - id: watch\ndispositions:\n  - between: [watch, party]\n    stance: neutral\n"

// passes lets one round of the world's time pass for the creature, which asks
// every `time` step its guard.
func passes(t *testing.T, enc *encounter.Encounter) {
	t.Helper()
	_, err := enc.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{"goblin-1"}, Rounds: 1})
	require.NoError(t, err)
}

func TestARoutineMovesWhileItsCreatureHoldsTheStatus(t *testing.T) {
	enc, sheets, _ := statusPlay(t, guardSite(drunkStatuses, statusGuard("drunk")))
	require.Equal(t, "ready", stateOf(t, enc, "goblin-1"))
	passes(t, enc)
	require.Equal(t, "ready", stateOf(t, enc, "goblin-1"), "holding none, it stays")

	sheets.held["goblin-1"] = []string{"drunk"}
	passes(t, enc)
	require.Equal(t, "loud", stateOf(t, enc, "goblin-1"), "positive: holding drunk, the next round moves it")
}

func TestARoutineReadsItsOwnStatusAndNotAnotherMembers(t *testing.T) {
	enc, sheets, _ := statusPlay(t, guardSite(drunkStatuses, statusGuard("drunk")))
	sheets.held["goblin-2"] = []string{"drunk"}
	sheets.held["hero"] = []string{"drunk"}
	passes(t, enc)
	require.Equal(t, "ready", stateOf(t, enc, "goblin-1"), "another member holding it does not move this one")

	sheets.held["goblin-1"] = []string{"drunk"}
	passes(t, enc)
	require.Equal(t, "loud", stateOf(t, enc, "goblin-1"), "its own does")
}

func TestANotStatusGuard(t *testing.T) {
	enc, sheets, _ := statusPlay(t, guardSite(drunkStatuses, `{ not: `+statusGuard("drunk")+` }`))
	sheets.held["goblin-1"] = []string{"drunk"}
	passes(t, enc)
	require.Equal(t, "ready", stateOf(t, enc, "goblin-1"), "drunk: the `not` does not hold")
	sheets.held["goblin-1"] = nil
	passes(t, enc)
	require.Equal(t, "loud", stateOf(t, enc, "goblin-1"), "not drunk: it holds")
}

func TestAGuardNamingAnUndeclaredStatusIsRefusedAtItsPath(t *testing.T) {
	const at = "behaviorDefinitions.moody.recipe.states.ready.transitions[0].when"
	require.Empty(t, refusals(t, guardSite(drunkStatuses, statusGuard("drunk"))), "positive first: a declared id compiles")

	errs := refusals(t, guardSite(drunkStatuses, statusGuard("tipsy")))
	requireExactDefect(t, errs, at, "`status:tipsy` names a status this site does not declare: the statuses declared are drunk, sober-ish")
	errs = refusals(t, guardSite(drunkStatuses, statusGuard("Drunk")))
	requireExactDefect(t, errs, at, "`status:Drunk` names a status this site does not declare: the statuses declared are drunk, sober-ish")
	errs = refusals(t, guardSite(drunkStatuses, `{ not: `+statusGuard("tipsy")+` }`))
	requireExactDefect(t, errs, at, "`status:tipsy` names a status this site does not declare: the statuses declared are drunk, sober-ish")
	errs = refusals(t, guardSite("", statusGuard("drunk")))
	requireExactDefect(t, errs, at, "`status:drunk` names a status this site does not declare: this site declares no statuses")
}

// The machine's raw refusal for a word it does not read is an author's
// sentence naming the word and the words that exist.
func TestAnUnknownGuardWordIsRefusedInAnAuthorsSentence(t *testing.T) {
	errs := refusals(t, guardSite(drunkStatuses, `{ status: drunk }`))
	require.NotEmpty(t, errs)
	var found bool
	for _, e := range errs {
		if e.Path == "behaviorDefinitions.moody.recipe" {
			found = true
			require.Equal(t, "`status` is not a word a routine's `when` reads: they are all, any, not, fact, flag, scope, rounds; "+
				"to ask whether the creature holds a status, write { fact: { name: status:<id>, value: true, op: eq } }", e.Message)
			require.NotContains(t, e.Message, "unknown object member")
		}
	}
	require.True(t, found, "%v", errs)

	errs = refusals(t, guardSite(drunkStatuses, `{ mood: calm }`))
	requireExactDefect(t, errs, "behaviorDefinitions.moody.recipe",
		"`mood` is not a word a routine's `when` reads: they are all, any, not, fact, flag, scope, rounds")
}

// The word is in the machine words table, said the way its neighbours are, so
// the read-back and the studio read it from there.
func TestTheStatusGuardWordIsInTheMachineWordsTable(t *testing.T) {
	var found bool
	for _, c := range encounter.MachineWords().Conditions {
		if c.Word == "status:" {
			found = true
			require.Equal(t, encounter.SlotStatus, c.Open)
			require.True(t, c.Fact)
			require.Equal(t, "has the status {id}", c.Label)
			require.Equal(t, "{who} has the status {id}", c.Long)
		}
	}
	require.True(t, found)
}

// A word refused AT a guard of the `when` is told as an unknown guard word,
// wherever the guard stands; a key refused INSIDE a word's body is told at its
// own level, naming that word and the keys it takes (review of 2808).
func TestAKeyInsideAGuardWordsBodyIsToldAtItsOwnLevel(t *testing.T) {
	const words = "all, any, not, fact, flag, scope, rounds"
	for name, c := range map[string]struct{ when, sentence string }{
		"a word at the top":   {`{ mood: calm }`, "`mood` is not a word a routine's `when` reads: they are " + words},
		"a word under not":    {`{ not: { mood: calm } }`, "`mood` is not a word a routine's `when` reads: they are " + words},
		"a word under all":    {`{ all: [ { flag: x }, { mood: calm } ] }`, "`mood` is not a word a routine's `when` reads: they are " + words},
		"a word under any":    {`{ any: [ { mood: calm } ] }`, "`mood` is not a word a routine's `when` reads: they are " + words},
		"fact at the top":     {`{ fact: { nme: "status:drunk", op: eq, value: true } }`, "`nme` is not a key of `fact` in a routine's `when`: it takes name, op, value"},
		"fact under not":      {`{ not: { fact: { nme: a } } }`, "`nme` is not a key of `fact` in a routine's `when`: it takes name, op, value"},
		"fact under all":      {`{ all: [ { flag: x }, { fact: { nme: a } } ] }`, "`nme` is not a key of `fact` in a routine's `when`: it takes name, op, value"},
		"fact under any":      {`{ any: [ { fact: { nme: a } } ] }`, "`nme` is not a key of `fact` in a routine's `when`: it takes name, op, value"},
		"rounds at the top":   {`{ rounds: { atleast: 2 } }`, "`atleast` is not a key of `rounds` in a routine's `when`: it takes op, n"},
		"rounds under not":    {`{ not: { rounds: { atleast: 2 } } }`, "`atleast` is not a key of `rounds` in a routine's `when`: it takes op, n"},
		"rounds under any":    {`{ any: [ { rounds: { atleast: 2 } } ] }`, "`atleast` is not a key of `rounds` in a routine's `when`: it takes op, n"},
		"scope at the top":    {`{ scope: { bogus: 1 } }`, "`bogus` is not a key of `scope` in a routine's `when`: it takes within, regions"},
		"scope under not":     {`{ not: { scope: { bogus: 1 } } }`, "`bogus` is not a key of `scope` in a routine's `when`: it takes within, regions"},
		"scope under all/any": {`{ all: [ { any: [ { scope: { bogus: 1 } } ] } ] }`, "`bogus` is not a key of `scope` in a routine's `when`: it takes within, regions"},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, guardSite(drunkStatuses, c.when)), "behaviorDefinitions.moody.recipe", c.sentence)
		})
	}
}
