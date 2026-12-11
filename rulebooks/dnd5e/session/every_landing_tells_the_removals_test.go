// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// EVERY LANDING TELLS THE REMOVALS ITS OUTCOME CARRIES (rpg-project#1735,
// rpg-project#1670). The run-and-retreat site with the status and line each
// example needs added to its text.

// removalTold is one condition-removed beat in a story: who held it, its name,
// and the reason it ended.
type removalTold struct{ Holder, Name, Reason string }

// removalsInStory is every condition-removed beat in the member's own story
// after the record sequence given, in order: the one reader here of what was
// told as ended.
func removalsInStory(t *testing.T, s *runWalkScene, member string, afterSeq uint64) []removalTold {
	t.Helper()
	var out []removalTold
	for _, b := range beatsNamed(storyBeatsAfter(t, s.mgr, "sess", member, afterSeq), encounter.BeatActivationResult) {
		result, _ := b.Fields["result"].(map[string]any)
		if kind, _ := result["kind"].(string); kind != string(encounter.ResultConditionRemoved) {
			continue
		}
		holder, _ := b.Fields["actor"].(string)
		name, _ := result["name"].(string)
		reason, _ := result["reason"].(string)
		out = append(out, removalTold{Holder: holder, Name: name, Reason: reason})
	}
	return out
}

// linkedHeld is how many linked-effects conditions (statuses) the NPC's stored
// sheet holds.
func (s *runWalkScene) linkedHeld(id string) int {
	s.t.Helper()
	n := 0
	for _, c := range s.sheet(id).Conditions {
		if strings.Contains(string(c), "linked-effects") {
			n++
		}
	}
	return n
}

// withTheLines adds a status and the one line that gives it to the creature
// spoken to, on the Skirmisher.
func withTheLines(text, statuses, line string) string {
	text = strings.Replace(text, "      skirmisher:\n        faction: garrison\n",
		"      skirmisher:\n        faction: garrison\n        options:\n          - use: the-lines\n", 1)
	return text + "\nstatuses:\n" + statuses + "conversations:\n  the-lines:\n    lines:\n" + line
}

// A driven Disengage ends a status its creature holds: the removal its
// activation carries is told to who sees the creature, once, by the status's
// own name with its reason, and the creature's sheet no longer holds it.
func TestADrivenDisengageThatEndsAStatusIsTold(t *testing.T) {
	s := newRunWalkScene(t, withTheLines(runWalkSite(t),
		"  elusive:\n    name: Elusive\n    maintenance: [ { ends_when_given: disengaging } ]\n    again: ignored\n",
		"      - id: elusive-guard\n        say: Be elusive\n        success:\n          - say: Done.\n            apply_status: { status: elusive, to: spoken_to }\n"))
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "skirmisher", OptionID: "elusive-guard",
	})
	require.NoError(t, err, "alice speaks to the skirmisher")
	require.Positive(t, s.linkedHeld("skirmisher"), "the skirmisher holds the status before its turn")
	mark := lastSeq(storyBeats(t, s.mgr, "sess", "alice"))

	s.play(1)

	require.Zero(t, s.linkedHeld("skirmisher"), "its sheet has lost the status (the reader that showed it held)")
	require.Equal(t, []removalTold{{Holder: "skirmisher", Name: "Elusive", Reason: "given_disengaging"}},
		removalsInStory(t, s, "alice", mark), "alice, who sees it, is told the status ended, once")
}

// A boundary that ends a status and closes the run on the same crossing: the
// verb succeeds and the run is closed; nothing is told after the close.
func TestABoundaryThatEndsAStatusAndTheRunLetsTheVerbSucceed(t *testing.T) {
	text := withTheLines(runWalkSite(t),
		"  fleeting:\n    name: Fleeting\n    maintenance: [ { ends_on: next turn } ]\n",
		"      - id: fleeting-me\n        say: Make me fleeting\n        success:\n          - say: Done.\n            apply_status: { status: fleeting, to: speaker }\n") +
		"endings:\n  - { id: held-out, when: { round: 2 } }\n"
	s := newRunWalkScene(t, text)
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "skirmisher", OptionID: "fleeting-me",
	})
	require.NoError(t, err, "alice speaks to the skirmisher")
	before, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	open, err := before.Status()
	require.NoError(t, err)
	require.True(t, open.Open, "the run is open before the crossing")

	_, err = s.mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: "sess", Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, "sess", "alice"),
	})

	require.NoError(t, err, "the verb whose crossing closed the run succeeds")
	after, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	closed, err := after.Status()
	require.NoError(t, err)
	require.False(t, closed.Open, "and the run is closed")
	require.NotNil(t, closed.Outcome)
	require.Equal(t, "held-out", closed.Outcome.Ending, "by the ending the site wrote")
}
