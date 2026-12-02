// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// weighedSentence is what the author reads about a checked line's waiting
// roll (rpg-project#989, #1438).
const weighedSentence = "While its roll waits, the line is not offered again to those who caught it, and saying it to them is refused."

// TestACheckedLinesCheckSaysItIsNotOfferedAgainWhileItsRollWaits: every
// checked line's check statement carries the rule, and a plain line's none.
func TestACheckedLinesCheckSaysItIsNotOfferedAgainWhileItsRollWaits(t *testing.T) {
	raw, err := os.ReadFile(conversationsPath)
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	checks := 0
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLineCheck {
			checks++
			require.True(t, strings.HasSuffix(st.Sentence, weighedSentence), "%s: %s", st.Path, st.Sentence)
		}
	}
	require.Positive(t, checks, "precondition: the site has checked lines")
}

// doneSentence and lockSentence are what the author reads about a checked
// thing done and about a lock (rpg-project#989, #1441).
const (
	doneSentence = "While its roll waits, it is not offered again at this thing, and doing it is refused."
	lockSentence = "While someone's roll on its lock waits, nobody else is offered the lock or may try it."
)

// TestTheCastleReadBackSaysEachWaitingRuleOnce: on the castle, a checked line
// SAID keeps its sentence and a checked thing DONE (the altar's examine) says
// it in doing words, each once, and a locked door says the lock rule.
func TestTheCastleReadBackSaysEachWaitingRuleOnce(t *testing.T) {
	_, rb := theCastle(t)

	said, done, lock, doneChecks := 0, 0, 0, 0
	for _, st := range rb.Statements() {
		switch st.Kind {
		case readback.KindLineCheck:
			switch {
			case strings.HasSuffix(st.Sentence, doneSentence):
				done++
				require.NotContains(t, st.Sentence, weighedSentence, "%s says it once", st.Path)
			case strings.HasSuffix(st.Sentence, weighedSentence):
				said++
				require.NotContains(t, st.Sentence, doneSentence, "%s says it once", st.Path)
			default:
				require.Fail(t, "a checked line says neither rule", "%s: %s", st.Path, st.Sentence)
			}
			if strings.Contains(st.Path, "altar") {
				doneChecks++
				require.True(t, strings.HasSuffix(st.Sentence, doneSentence), "the altar's examine is done: %s", st.Sentence)
			}
		case readback.KindDoor:
			if strings.Contains(st.Sentence, "starts locked") {
				lock++
				require.Equal(t, 1, strings.Count(st.Sentence, lockSentence), "%s: %s", st.Path, st.Sentence)
			} else {
				require.NotContains(t, st.Sentence, lockSentence, "an unlocked door has no lock to work: %s", st.Path)
			}
		}
	}
	require.Positive(t, said, "precondition: the castle has checked lines said")
	require.Positive(t, done, "precondition: and checked things done")
	require.Equal(t, 1, doneChecks, "the altar's examine")
	require.Positive(t, lock, "precondition: and a locked door")
}
