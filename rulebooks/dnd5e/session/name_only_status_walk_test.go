// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// name_only_status_walk_test.go is THE WALK OWED ON rpg-project#1653 (rulings
// 34-36 on rpg-project#851): a status that is only a name and an end, given by
// a conversation line through the Speak door. It is held on the sheet as a
// mark, told as any held site status is, removed by the rest its author wrote,
// given twice it is held once, and a monster holds it too. Played on
// testdata/a-status-gives-disadvantage-walk.yaml with its `marked` (and, for
// the monster, `steady`) rewritten to be only a name and an end. "Marked" and
// "Steady" are fixtures: our placeholders, not the operator's content.

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const markedMarkChange = "  marked:\n    name: Marked\n    changes:\n      - disadvantage: attacks against you\n    maintenance: [ { ends_on: rest } ]\n    again: ignored\n"
const markedMarkWritten = "  marked:\n    name: Marked (placeholder)\n    maintenance: [ { ends_on: rest } ]\n"
const steadyChange = "  steady:\n    name: Steady\n    changes:\n      - advantage: checks\n        when: { ability: strength }\n    maintenance: [ { ends_on: rest } ]\n    again: ignored\n"
const steadyMarkWritten = "  steady:\n    name: Steady (placeholder)\n    maintenance: [ { ends_on: rest } ]\n"

func newMarkScene(t *testing.T) *disScene {
	t.Helper()

	return newDisScene(t, session.Pass{}, markedMarkChange, markedMarkWritten)
}

func TestAMarkGivenByALineIsHeldOnTheSheetUntilARest(t *testing.T) {
	s := newMarkScene(t)
	require.Empty(t, s.statusesOf("alice"), "positive first: before the line she holds none")
	require.Zero(t, s.holds("alice", "Marked (placeholder)"))

	s.say("alice", "mark-me")
	require.Equal(t, 1, s.holds("alice", "Marked (placeholder)"), "held on the sheet as a mark")
	require.Equal(t, []string{"marked"}, s.statusesOf("alice"), "the status word reads it: it is in the member's statuses")
	require.Empty(t, s.statusesOf("bob"), "bob beside her holds none")

	s.shortRest("alice")
	require.Zero(t, s.holds("alice", "Marked (placeholder)"), "the rest its author wrote removes it")
	require.Empty(t, s.statusesOf("alice"), "and the read goes false")
}

func TestAMarkGivenTwiceIsHeldOnce(t *testing.T) {
	s := newMarkScene(t)
	s.say("alice", "mark-me")
	s.say("alice", "mark-me")
	require.Equal(t, 1, s.holds("alice", "Marked (placeholder)"), "again unwritten is ignored: one mark")
	require.Equal(t, []string{"marked"}, s.statusesOf("alice"))
}

// WHO IS TOLD IS THE SAME AS FOR A STATUS WITH CHANGES: the shape of what each
// member is told, by family and verb, is the one the cursed status's giving
// tells; only the names differ.
func TestAMarkIsToldToTheSameAudienceAsAStatusWithChanges(t *testing.T) {
	shape := func(s *disScene, member string) []string {
		var out []string
		for _, act := range s.acts.of(member) {
			out = append(out, fmt.Sprintf("%s/%s/%T", act.Family, act.Verb, act.Body))
		}

		return out
	}
	marked := newMarkScene(t)
	marked.say("alice", "mark-me")
	cursed := newDisScene(t, session.Pass{})
	cursed.say("alice", "curse-me")

	for _, member := range []string{"alice", "bob"} {
		require.Equal(t, shape(cursed, member), shape(marked, member), "%s is told the same kinds of acts", member)
	}
	require.NotEmpty(t, shape(marked, "alice"), "positive first: the giving told alice something")
}

func TestAMonsterHoldsAMarkToo(t *testing.T) {
	s := newDisScene(t, session.Pass{},
		"      sparrer:\n        faction: sparrers\n", "      sparrer:\n        faction: sparrers\n        options:\n          - use: the-curses\n",
		"apply_status: { status: steady, to: speaker }", "apply_status: { status: steady, to: spoken_to }",
		steadyChange, steadyMarkWritten)
	require.Empty(t, s.statusesOf("sparrer"), "positive first: it holds none")
	s.sayTo("alice", "sparrer", "steady-me")
	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"), "the sparrer holds the mark")
	require.Empty(t, s.statusesOf("alice"), "the speaker does not")

	s.sayTo("alice", "sparrer", "steady-me")
	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"), "given twice it is held once")
}
