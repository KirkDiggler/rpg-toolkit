// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// naming_moments_test.go: S6b-3 of the one-door story (rpg-project#1583): the
// site's load check reads a `noted:` guard on a SENDER's naming moment as bind
// does, when the load was given the senders.

const guardedOn = "            - on: %s\n              when:\n                fact:\n                  name: noted:cheat\n                  op: eq\n                  value: true\n" +
	"              to: posted\n              reason: caught cheating\n"

// guardedStep adds a step on moment guarded by `noted:cheat`, and the outcome
// that gives the topic (so nothing but the guard's beat is in question).
func guardedStep(moment string) func(string) string {
	return func(s string) string {
		s = strings.Replace(s, dealtOnHand, dealtOnHand+strings.Replace(guardedOn, "%s", moment, 1), 1)

		return strings.Replace(s, "    recipe:\n      ref: site:behaviors:watch\n",
			"    outcomes:\n      alert:\n        - give: { topic: cheat, to: itself, about: the_one_named }\n    recipe:\n      ref: site:behaviors:watch\n", 1)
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

func TestAGuardOnASendersMomentKeepsItsOldRefusalWithPlainLoad(t *testing.T) {
	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)
	_, err = dungeonspec.Load(raw)
	require.NoError(t, err, "positive first: the site without the step")

	site := strings.Replace(string(raw), barredStep, barredStep+strings.Replace(guardedOn, "%s", "dealt", 1), 1)
	_, err = dungeonspec.Load([]byte(site))
	require.Error(t, err, "no senders: `dealt` is nobody's word")
	require.Contains(t, err.Error(), "`noted:cheat` asks about the one this beat is about, and `dealt` is about nobody: it is read on heard, seen, topic, topic:, barred and approached")
	require.NotContains(t, err.Error(), "and dealt")
}
