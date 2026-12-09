// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// naming_moments_test.go: S6b-3 of the one-door story (rpg-project#1583): the
// site's load check reads a `noted:` guard on a SENDER's naming moment as bind
// does, when the load was given the senders.

const guardedOn = "            - on: %s\n              when:\n                fact:\n                  name: noted:cheat\n                  op: eq\n                  value: true\n" +
	"              to: posted\n              reason: caught cheating\n"

// guardedStep adds a step on moment guarded by `noted:cheat` that enters
// `alert`, and `alert` gives the topic about the one named: the guard and the
// state outcome both ask what the moment names.
func guardedStep(moment string) func(string) string {
	return func(s string) string {
		s = strings.Replace(s, dealtOnHand, dealtOnHand+strings.Replace(guardedOn, "%s", moment, 1), 1)

		return strings.Replace(s, "    recipe:\n      ref: site:behaviors:watch\n", outcomeOnAlert+"    recipe:\n      ref: site:behaviors:watch\n", 1)
	}
}

const outcomeOnAlert = "    outcomes:\n      alert:\n        - give: { topic: cheat, to: itself, about: the_one_named }\n"

// outcomeOnly is a state entered on moment, with its outcome and no guard.
func outcomeOnly(moment string) func(string) string {
	return func(s string) string {
		step := "            - on: " + moment + "\n              to: alert\n              reason: seen at cards\n"
		s = strings.Replace(s, dealtOnHand, dealtOnHand+step, 1)

		return strings.Replace(s, "    recipe:\n      ref: site:behaviors:watch\n", outcomeOnAlert+"    recipe:\n      ref: site:behaviors:watch\n", 1)
	}
}

func TestAGuardOnASendersNamingMomentLoadsWithTheSendersAndIsRefusedWithout(t *testing.T) {
	var calls int
	withSenders := func(edit func(string) string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edit)), SendersFor: cardsFor(&calls, nil)})

		return err
	}
	require.NoError(t, withSenders(func(s string) string { return s }), "positive first: the site as it is")
	require.NoError(t, withSenders(guardedStep("dealt")), "a naming moment of a sender the load was given")

	err := withSenders(guardedStep("tallied"))
	require.Error(t, err, "a moment of the sender that names nobody")
	require.Contains(t, err.Error(), "`noted:cheat` asks about the one this beat is about, and `tallied` is about nobody")
	require.Contains(t, err.Error(), "barred, approached and dealt", "the sentence lists the sender's naming moments too")
	require.Contains(t, err.Error(), "behaviorDefinitions.watch.recipe.states.posted.transitions[")
	require.Equal(t, 1, strings.Count(err.Error(), "`tallied` is about nobody"), "told once")
}

// THE SAME ROUTINE, one verdict, at authored-file load: a guard on the sender's
// moment and an outcome about the one named, on its naming moment and on its
// non-naming one; and with plain `Load` the old refusal stands for each.
func TestTheSameRoutineGetsTheSameVerdictAtAuthoredFileLoad(t *testing.T) {
	var calls int
	for name, tc := range map[string]struct {
		edit    func(string) string
		refused string
	}{
		"a guard and an outcome on the naming moment":     {guardedStep("dealt"), ""},
		"an outcome on the naming moment":                 {outcomeOnly("dealt"), ""},
		"a guard and an outcome on the non-naming moment": {guardedStep("tallied"), "`tallied` is about nobody"},
		"an outcome on the non-naming moment":             {outcomeOnly("tallied"), "`tallied`, which names nobody"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, tc.edit)), SendersFor: cardsFor(&calls, nil)})
			if tc.refused == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.refused)
			require.Contains(t, err.Error(), "barred, approached and dealt", "the sentence lists the sender's naming moments")
		})
	}

	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)
	plain := strings.Replace(string(raw), barredStep, barredStep+"            - on: dealt\n              to: alert\n              reason: seen at cards\n", 1)
	for name, edit := range map[string]func(string) string{
		"a guard": func(s string) string {
			return strings.Replace(s, "            - on: dealt\n", strings.Replace(guardedOn, "%s", "dealt", 1), 1)
		},
		"an outcome": func(s string) string {
			return strings.Replace(s, "    recipe:\n      ref: site:behaviors:watch\n", outcomeOnAlert+"    recipe:\n      ref: site:behaviors:watch\n", 1)
		},
	} {
		_, err := dungeonspec.Load([]byte(edit(plain)))
		require.Error(t, err, "%s: plain Load, `dealt` is nobody's word", name)
		require.NotContains(t, err.Error(), "and dealt", "%s: the old sentence", name)
	}
}

// A state entered on a sender's naming moment carries an outcome about the one
// named in an authored file, and a status to them; one entered on a moment that
// names nobody is refused, naming the sender's naming moments.
func TestAStateEnteredOnASendersMomentMayGiveAboutTheOneNamed(t *testing.T) {
	var calls int
	load := func(edit func(string) string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edit)), SendersFor: cardsFor(&calls, nil)})

		return err
	}
	require.NoError(t, load(outcomeOnly("dealt")), "positive first: a note about the one named, on a naming moment")
	err := load(outcomeOnly("tallied"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "behaviorDefinitions.watch.outcomes.alert[0].give.about")
	require.Contains(t, err.Error(), `"alert" is entered on `+"`tallied`"+`, which names nobody`)
	require.Contains(t, err.Error(), "barred, approached and dealt", "the sender's naming moments are listed")

	status := func(moment string) func(string) string {
		return func(s string) string {
			step := "            - on: " + moment + "\n              to: alert\n              reason: seen at cards\n"
			s = strings.Replace(s, dealtOnHand, dealtOnHand+step, 1)
			s = strings.Replace(s, "\nroom:\n", "\nstatuses:\n  rattled:\n    name: Rattled\n    changes:\n      - advantage: checks\n        when: { ability: charisma }\n    maintenance:\n      - ends_on: rest\n    again: ignored\nroom:\n", 1)

			return strings.Replace(s, "    recipe:\n      ref: site:behaviors:watch\n",
				"    outcomes:\n      alert:\n        - apply_status: { status: rattled, to: the_one_named, until: { rounds: 2 } }\n    recipe:\n      ref: site:behaviors:watch\n", 1)
		}
	}
	require.NoError(t, load(status("dealt")), "positive first: a status to the one named, on a naming moment")
	err = load(status("tallied"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "behaviorDefinitions.watch.outcomes.alert[0].apply_status.to")
	require.Contains(t, err.Error(), "barred, approached and dealt")
}

func TestAGuardOnASendersMomentKeepsItsOldRefusalWithPlainLoad(t *testing.T) {
	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)
	_, err = dungeonspec.Load(raw)
	require.NoError(t, err, "positive first: the site without the step")

	site := strings.Replace(string(raw), barredStep, barredStep+strings.Replace(guardedOn, "%s", "dealt", 1), 1)
	site = strings.Replace(site, "    recipe:\n      ref: site:behaviors:watch\n", outcomeOnAlert+"    recipe:\n      ref: site:behaviors:watch\n", 1)
	_, err = dungeonspec.Load([]byte(site))
	require.Error(t, err, "no senders: `dealt` is nobody's word")
	require.Contains(t, err.Error(), "`noted:cheat` asks about the one this beat is about, and `dealt` is about nobody: it is read on heard, seen, topic, topic:, status_given:, status_ended:, barred and approached")
	require.NotContains(t, err.Error(), "and dealt")
}

// A routine that reads a sender's naming moment and states no list of its own
// (a step that only moves him, guarded by what he has noted) is judged with
// the senders too: decode cannot tell a sender's moment from a typo, so the
// compile judges it, and a typo is still refused there.
func TestAStepOnASendersMomentWithNoListOfItsOwnIsJudgedWithTheSenders(t *testing.T) {
	var calls int
	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)
	noList := func(moment string) string {
		s := strings.Replace(string(raw), barredStep, barredStep+strings.Replace(guardedOn, "%s", moment, 1), 1)

		return strings.Replace(s, "    recipe:\n      ref: site:behaviors:watch\n", outcomeOnAlert+"    recipe:\n      ref: site:behaviors:watch\n", 1)
	}
	_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(noList("dealt")), SendersFor: cardsFor(&calls, nil)})
	require.NoError(t, err, "positive first: his own routine, on the sender's naming moment, with the senders given")

	_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(noList("tallied")), SendersFor: cardsFor(&calls, nil)})
	require.ErrorContains(t, err, "`tallied` is about nobody", "its non-naming moment")

	_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(noList("dealtt")), SendersFor: cardsFor(&calls, nil)})
	require.Error(t, err, "a typo is no sender's moment")

	_, err = dungeonspec.Load([]byte(noList("dealt")))
	require.Error(t, err, "plain Load: `dealt` is nobody's word")
}

// EVERYTHING DECODE DEFERS IS JUDGED AT THE COMPILE, whether or not anything
// uses it: a faction default no placement inherits, and an unused definition,
// are judged with the senders (none given: the world's beats only).
func TestADefinitionNothingUsesIsJudgedAtTheCompile(t *testing.T) {
	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)
	spare := func(on string) string {
		return "  spare:\n    recipe:\n      ref: site:behaviors:spare\n      initial: calm\n      states:\n        calm:\n          transitions:\n" +
			"            - on: " + on + "\n              to: calm\n              reason: nothing in particular\n" +
			"    table:\n      time:\n        - { hold: {} }\n"
	}
	asFactionDefault := func(on string) string {
		s := strings.Replace(string(raw), "factions:\n  - id: watch\n", "factions:\n  - id: watch\n  - id: idle\n    behaviors:\n      - { id: p, use: spare }\n", 1)

		return strings.Replace(s, "behaviorDefinitions:\n", "behaviorDefinitions:\n"+spare(on), 1)
	}
	asUnusedDefinition := func(on string) string {
		return strings.Replace(string(raw), "behaviorDefinitions:\n", "behaviorDefinitions:\n"+spare(on), 1)
	}
	var calls int
	rolled := cardsRolled{}
	for name, site := range map[string]func(string) string{"a faction default no placement inherits": asFactionDefault, "a definition nothing uses": asUnusedDefinition} {
		t.Run(name, func(t *testing.T) {
			_, err := dungeonspec.Load([]byte(site("time")))
			require.NoError(t, err, "positive first: a world beat")

			for _, word := range []string{"herd", "rolled"} {
				_, err = dungeonspec.Load([]byte(site(word)))
				require.Error(t, err, "plain Load: `%s` is no beat", word)
				require.Contains(t, err.Error(), `beat "`+word+`" is not in the vocabulary`)
				_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(site(word)), SendersFor: cardsFor(&calls, nil)})
				require.Error(t, err, "with a sender that declares neither: `%s`", word)
			}

			_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(site("rolled")), SendersFor: func([]dungeonspec.CompiledGameTable) ([]encounter.Sender, error) {
				return []encounter.Sender{rolled}, nil
			}})
			require.NoError(t, err, "a sender that declares `rolled` makes it a beat")
		})
	}
}

// cardsRolled is the `cards` sender with one more moment, `rolled`.
type cardsRolled struct{ cards }

func (cardsRolled) Moments() []encounter.BeatWord {
	return append(cards{}.Moments(), encounter.BeatWord{Word: "rolled", Written: encounter.Written{In: encounter.WrittenInOn}, Label: "rolls"})
}

// A typo'd beat is refused AT THE AUTHOR'S PATH and in the dialect's sentence,
// exactly, wherever the routine is: one a placement uses, a faction default no
// placement inherits, an unused definition, and an unused definition with steps
// and no lists; with senders or without.
func TestATypoedBeatIsRefusedAtTheAuthorsPathInTheDialectsSentence(t *testing.T) {
	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)
	const head = "bad dungeon spec\n  "
	spare := func(on string, withTable bool) string {
		def := "  spare:\n    recipe:\n      ref: site:behaviors:spare\n      initial: calm\n      states:\n        calm:\n          transitions:\n" +
			"            - on: " + on + "\n              to: calm\n              reason: nothing in particular\n"
		if withTable {
			def += "    table:\n      time:\n        - { hold: {} }\n"
		}

		return def
	}
	const herd = "behaviorDefinitions.spare.recipe.states.calm.transitions[0]: beat \"herd\" is not in the vocabulary"
	cases := map[string]struct{ site, refusal string }{
		"a routine a placement uses": {
			strings.Replace(string(raw), "- on: barred\n", "- on: barredd\n", 1),
			"behaviorDefinitions.watch.recipe.states.posted.transitions[2].do[0]: selection is only authorized on time, turn, seen, status_given:, status_ended:, barred or approached, not \"barredd\"",
		},
		"a faction default nobody inherits": {
			strings.Replace(strings.Replace(string(raw), "factions:\n  - id: watch\n", "factions:\n  - id: watch\n  - id: idle\n    behaviors:\n      - { id: p, use: spare }\n", 1),
				"behaviorDefinitions:\n", "behaviorDefinitions:\n"+spare("herd", true), 1), herd,
		},
		"an unused definition":                         {strings.Replace(string(raw), "behaviorDefinitions:\n", "behaviorDefinitions:\n"+spare("herd", true), 1), herd},
		"an unused definition with steps and no lists": {strings.Replace(string(raw), "behaviorDefinitions:\n", "behaviorDefinitions:\n"+spare("herd", false), 1), herd},
	}
	var calls int
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := dungeonspec.Load([]byte(tc.site))
			require.Error(t, err, "plain Load")
			require.Equal(t, head+tc.refusal, err.Error())
			_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(tc.site), SendersFor: cardsFor(&calls, nil)})
			require.Error(t, err, "with a sender that declares neither word")
			require.Equal(t, head+tc.refusal, err.Error())
		})
	}
}
