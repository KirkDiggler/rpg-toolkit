// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// row_gives_a_list_test.go is A LINE'S ROW GIVES MORE THAN ONE NOTE
// (rpg-project#1417, story #1408), the compiler's half: `give:` on a line's
// row is one note or a list; a single give compiles as it always did, a list
// compiles to one grant per note keyed to its row, and what a list may not be
// is refused with a sentence at the path of the note. Played on the small site
// (castletest/testdata/row-gives-a-list-site.yaml), never on the castle.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func rowGivesSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../castletest/testdata/row-gives-a-list-site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// rowGivesWith is the small site with the one place it says old written new.
func rowGivesWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := rowGivesSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the site says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

// The two places the site writes a list, as the author wrote them.
const (
	missList = `            give:
              - { topic: tried, to: spoken_to, about: party_in_sight, heard_by: carriers_who_witnessed }
              - { topic: refused, as: failed, to: spoken_to, about: party_in_sight, heard_by: carriers_who_witnessed }
`
	singleGive = "            give: { topic: lettered, as: held, to: spoken_to, about: speaker }\n"
)

// grantsOnLine is the grants a compiled line carries, from the first guard.
func grantsOnLine(t *testing.T, source, line string) []encounter.RowGrant {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	for _, m := range compiled.Monsters {
		if m.MemberID != "guard-1" {
			continue
		}
		for _, o := range m.Options {
			if o.ID == line {
				return o.Grants
			}
		}
	}
	require.FailNow(t, "the first guard does not offer the line", line)

	return nil
}

// Test 4: a single give compiles to the one grant it always did.
func TestRowGivesAList_ASingleGiveCompilesToOneGrant(t *testing.T) {
	grants := grantsOnLine(t, rowGivesSource(t), "single")

	require.Equal(t, []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{Recognize: &encounter.Recognition{
		Topic: "lettered", As: "held", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
	}}}}, grants)
}

// A list compiles to one grant per note, keyed to its row, in the written order.
func TestRowGivesAList_AListCompilesToOneGrantPerNoteInTheWrittenOrder(t *testing.T) {
	grants := grantsOnLine(t, rowGivesSource(t), "miss")

	require.Len(t, grants, 2)
	for _, g := range grants {
		require.True(t, g.Failure, "both hang on the failure row")
		require.Equal(t, 0, g.Row)
	}
	require.Equal(t, encounter.TopicID("tried"), grants[0].Consequence.Recognize.Topic)
	require.Equal(t, encounter.TopicID("refused"), grants[1].Consequence.Recognize.Topic)
	require.Equal(t, "failed", grants[1].Consequence.Recognize.As)
	require.Equal(t, encounter.RecognitionCarriersWhoWitnessed, grants[1].Consequence.Recognize.HeardBy)
}

// Test 5: what a list may not be is refused, each with its sentence at the
// note's own path.
func TestRowGivesAList_RefusalsNameTheNote(t *testing.T) {
	const verdict = "conversations.the-notes.lines[0].failure[0]"
	for name, tc := range map[string]struct {
		old, replacement, path, message string
	}{
		"an empty list": {missList, "            give: []\n",
			verdict + ".give", "a give lists at least one note: write `give: { topic: ... }` or a list of them"},
		"the same note twice": {missList, strings.Replace(missList, "topic: refused, as: failed", "topic: tried", 1),
			verdict + ".give[1]", "this note is the one written at give[0]: the second would only replace the first"},
		"an unknown who-word in the second note": {missList,
			strings.Replace(missList, "{ topic: refused, as: failed, to: spoken_to", "{ topic: refused, as: failed, to: nobody", 1),
			verdict + ".give[1].to", "a topic is given `to: spoken_to`, the creature the line was said to"},
		"from in a list entry": {missList, strings.Replace(missList, "{ topic: refused, as: failed,", "{ topic: refused, from: gate-book, as: failed,", 1),
			verdict + ".give[1].from", "a line's row gives a note to the creature the line was said to and cannot read a thing: omit from"},
		"a list beside tells": {missList, missList + "            tells: cellar\n",
			verdict, "a row grants one thing: `give`, `tells`, `relocate`, `apply_status`, `open_place` or `close_place`, not two"},
	} {
		t.Run(name, func(t *testing.T) {
			errs := refusals(t, rowGivesWith(t, tc.old, tc.replacement))
			requireExactDefect(t, errs, tc.path, tc.message)
		})
	}
}

// A list is a line's row's, not a table row's: a routine's row grants nothing.
func TestRowGivesAList_ATableRowRefusesAList(t *testing.T) {
	errs := refusals(t, strings.Replace(rowGivesSource(t),
		"behaviorDefinitions:\n", "behaviorDefinitions:\n  quiet:\n    table:\n      time:\n        - say: Hm.\n          give:\n            - { topic: tried, to: spoken_to, about: speaker }\n", 1))
	require.NotEmpty(t, errs)
	require.Contains(t, errs, dungeonspec.FieldError{
		Path:    "behaviorDefinitions.quiet.table.time[0].give",
		Message: "give is only on a line's success or failure row: a table row grants nothing",
	})
}

// Test 6: a list under a routine state's `give:` is refused with the sentence
// that says to write each give as its own entry.
func TestRowGivesAList_AStateRefusesAList(t *testing.T) {
	source := rowGivesSource(t) + "    outcomes:\n      read-the-earlier:\n" +
		"        - give:\n            - { topic: tried, to: itself, about: party_in_sight }\n"
	_, err := dungeonspec.Load([]byte(source))

	require.Error(t, err)
	require.Contains(t, err.Error(), "a state gives one note in each entry: write each give as its own entry under the state")
	require.NotContains(t, err.Error(), "cannot unmarshal")
}

// Test 7: a check that asks whether anything gives a topic sees every note of
// a list.
func TestRowGivesAList_ATopicGivenAsTheSecondNoteIsGiven(t *testing.T) {
	asked := rowGivesWith(t, "        say: I carry a letter.\n", "        say: I carry a letter.\n        requires:\n          - not: { noted: refused }\n")
	_, err := dungeonspec.Load([]byte(asked))
	require.NoError(t, err, "`refused` is given, as the second note of a list")

	nothing := rowGivesWith(t, "        say: I carry a letter.\n", "        say: I carry a letter.\n        requires:\n          - not: { noted: nobody-gives-this }\n")
	errs := refusals(t, nothing)
	require.NotEmpty(t, errs, "a topic nothing gives is still refused")
	requireRefusedAt(t, errs, "conversations.the-notes.lines[2].requires.not.noted", "nobody-gives-this", "no line's row and no routine's state gives")
}
