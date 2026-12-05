// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// state_play_test.go is `play:` ON A STATE (ruling 20 on rpg-project#851): the
// list a game's ask is answered from while the creature is in that state. The
// machine's own word is `answers: { table: <list> }`; `play:` is the content
// spelling, lowered to it. Played on the smallest site.

// gamblerRoutine is a routine `plays` whose two states name a list each, with
// the lists given (empty for the default).
func gamblerRoutine(lists string) string {
	if lists == "" {
		lists = "      steady: [ { play: careful } ]\n      wild: [ { weight: 3, play: reckless }, { weight: 1, play: best-two } ]\n"
	}

	return "behaviorDefinitions:\n  plays:\n    recipe:\n      ref: site:behaviors:plays\n      initial: sober\n" +
		"      states:\n        sober:\n          play: steady\n          transitions:\n            - on: time\n              do:\n                - pick: time\n" +
		"        drunk:\n          play: wild\n          transitions:\n            - on: time\n              do:\n                - pick: time\n" +
		"    table:\n      time: [ { hold: {} } ]\n" + lists
}

// gamblerSite is the small site with a gambler seated beside nobody: no games,
// so its rows are judged against the built-in ways.
func gamblerSite(routine string) string {
	return v4With(calmWorld+routine,
		"    propBindings:\n      table: { holdable: true }\n    monsterBindings:\n      goblin-1:\n        faction: watch\n"+usesPlays)
}

func gamblerAnswer(t *testing.T, source string, initial string, face int) (string, *encounter.Encounter) {
	t.Helper()
	compiled := loadSource(t, source)
	members := []encounter.MemberInput{{ID: "hero", Kind: encounter.KindPlayer, Position: compiled.PartyStart[0].At}}
	for _, m := range compiled.Monsters {
		if m.MemberID == "goblin-1" && initial != "" {
			m.Behaviors.Instances[0].Instance.Recipe.Initial = initial
		}
		members = append(members, encounter.MemberInput{
			ID: encounter.MemberID(m.MemberID), Kind: encounter.KindMonster, Position: m.At,
			Faction: encounter.FactionID(m.Faction), Behaviors: m.Behaviors,
		})
	}
	sheets := statusSheets{held: map[encounter.MemberID][]string{}}
	caps := facingCapabilities()
	caps.Sheets = sheets
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: compiled.Field, Members: members, Retention: encounter.RetentionUnbounded,
		Endings:      []encounter.EndingInput{{Key: "stop", Trigger: encounter.TriggerExternal{}}},
		Capabilities: caps,
	})
	require.NoError(t, err)
	out, err := enc.AnswerNow(&encounter.AnswerNowInput{Creature: "goblin-1", Key: encounter.AnswerTable, Die: slDie(face)})
	require.NoError(t, err)

	return out.Value, enc
}

// slDie rolls one face for every die.
type slDie int

func (d slDie) Roll(_ context.Context, _ int) (int, error) { return int(d), nil }
func (d slDie) RollN(_ context.Context, count, _ int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = int(d)
	}

	return out, nil
}

func TestAStateNamesTheListAGamesAskIsAnsweredFrom(t *testing.T) {
	source := gamblerSite(gamblerRoutine(""))
	require.Empty(t, refusals(t, source), "positive first: the routine compiles")

	compiled := loadSource(t, source)
	states := monsterNamed(t, compiled, "goblin-1").Behaviors.Instances[0].Instance.Recipe.States
	require.Equal(t, map[string]string{"table": "steady"}, states["sober"].Answers, "`play:` is lowered to the machine's own word")
	require.Equal(t, map[string]string{"table": "wild"}, states["drunk"].Answers)

	sober, _ := gamblerAnswer(t, source, "", 1)
	require.Equal(t, "careful", sober, "in the state he starts in, he answers from its list")
	drunk, _ := gamblerAnswer(t, source, "drunk", 1)
	require.Equal(t, "reckless", drunk, "in the other state, from the other list")
	last, _ := gamblerAnswer(t, source, "drunk", 400)
	require.Equal(t, "best-two", last, "a weighted list rolls with the caller's die")
}

func TestAStateWhoseListTheRoutineLacksIsRefusedAtItsPath(t *testing.T) {
	const at = "behaviorDefinitions.plays.recipe.states.drunk.play"
	source := gamblerSite(gamblerRoutine("      steady: [ { play: careful } ]\n"))
	errs := refusals(t, source)
	requireExactDefectPrefix(t, errs, at, `the state "drunk" answers a game's ask from the list "wild", and this routine has no such list: its lists are steady, time`)
	require.Empty(t, refusals(t, gamblerSite(gamblerRoutine(""))), "the same routine with its lists compiles")
}

func TestANamedListHoldsPlayRowsAndNothingElse(t *testing.T) {
	errs := refusals(t, gamblerSite(gamblerRoutine("      steady: [ { play: careful } ]\n      wild: [ { hold: {} } ]\n")))
	requireExactDefectPrefix(t, errs, "behaviorDefinitions.plays.table.wild[0].hold", "the `table` key asks how a seat plays and takes only `play`")
}

func TestAPlayWordOnARowIsStillARowsAndNotAStates(t *testing.T) {
	source := gamblerSite(gamblerRoutine(""))
	compiled := loadSource(t, source)
	instance := monsterNamed(t, compiled, "goblin-1").Behaviors.Instances[0].Instance
	require.Equal(t, "careful", instance.Table["steady"][0].Play, "a row's play is its way")
	require.Equal(t, "reckless", instance.Table["wild"][0].Play)
}

// A way the guard's game lacks is refused in every list a state names, judged
// against the game he sits at.
func TestAWayInANamedListIsJudgedAgainstTheGuardsGame(t *testing.T) {
	const at = "behaviorDefinitions.plays.table.wild[0].play"
	ok := gamblerRoutine("      steady: [ { play: careful } ]\n      wild: [ { play: threes } ]\n")
	require.Empty(t, refusals(t, waysSite(t, ladyWays, "", "", ok, true, false, false)),
		"positive first: guard-1 sits at the game that defines threes")
	errs := refusals(t, waysSite(t, ladyWays, "", "", ok, false, false, true))
	requireExactDefectPrefix(t, errs, at, `"threes" is not a way for creature "guard-3", which sits at no table`)
	require.False(t, strings.Contains(refusalsText(errs), `"guard-1"`))
}

func refusalsText(errs []dungeonspec.FieldError) string {
	var b strings.Builder
	for _, e := range errs {
		b.WriteString(e.Path + ": " + e.Message + "\n")
	}

	return b.String()
}

// A list name that is only whitespace is no list: the routine has none such,
// and the refusal says so (the machine itself would carry it).
func TestAStateNamingABlankListIsRefused(t *testing.T) {
	source := strings.Replace(gamblerSite(gamblerRoutine("")), "play: wild", `play: " "`, 1)
	errs := refusals(t, source)
	requireExactDefectPrefix(t, errs, "behaviorDefinitions.plays.recipe.states.drunk.play", `the state "drunk" answers a game's ask from the list " ", and this routine has no such list`)
}

// An empty `play:` is refused at the state's own path, not through the seating.
func TestAStateWithAnEmptyPlayIsRefusedAtItsPath(t *testing.T) {
	source := strings.Replace(gamblerSite(gamblerRoutine("")), "play: wild", `play: ""`, 1)
	errs := refusals(t, source)
	requireExactDefectPrefix(t, errs, "behaviorDefinitions.plays.recipe.states.drunk.play", `the state "drunk" answers a game's ask from the list "", and this routine has no such list`)
}
