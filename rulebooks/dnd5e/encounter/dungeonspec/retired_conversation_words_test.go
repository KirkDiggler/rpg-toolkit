// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// retired_conversation_words_test.go is THE OLD CONVERSATION'S WORDS RETIRED
// (rpg-project#1390, road step 8 of rpg-project#989): a conversation is no
// longer one machine for the whole run, so a site that still says the root
// `interactions:`, a line's `advance:` or a line's `requires: - interaction:`
// is refused where it is read, at its own line, in a sentence that says what
// to write now. `conversations:` (lines written once, said with `- use:`) is
// not retired and still loads.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const (
	interactionsRetired = "`interactions` is retired: a conversation is no longer one machine for the whole run. " +
		"Give each speaker a routine (`behaviors:`, `behaviorDefinitions:`) whose states give notes and statuses, " +
		"write the lines once under `conversations:`, and let a line ask `noted:` and give with `heard_by`"
	advanceRetired = "`advance` is retired: a line no longer steps a conversation. " +
		"A speaker's own routine hears the line (`on: heard`, `heard.claim`) and steps itself, " +
		"or the line's row gives a note (`give:`)"
	interactionRequirementRetired = "`interaction` is retired as a requirement: " +
		"ask what the one spoken to has noted, `noted: <topic>` or `noted: { topic, as, about }`"
)

// anOldLine is a second line on the goblin, said with the words under test.
func anOldLine(words string) string {
	return "          - id: old\n            say: Come in.\n" + words
}

func TestRetiredConversationWords_ARootInteractionsIsRefusedAtItsLine(t *testing.T) {
	source := strings.Replace(outcomesSite(), "\nroom:\n  version: 3",
		"\ninteractions:\n  gate:\n    recipe: { ref: site:interactions:gate, initial: fresh, states: { fresh: {} } }\nroom:\n  version: 3", 1)
	_, err := dungeonspec.Load([]byte(source))
	require.Error(t, err)
	require.Contains(t, err.Error(), fmt.Sprintf("line %d: %s", lineOf(t, source, "interactions:\n  gate:"), interactionsRetired))
}

func TestRetiredConversationWords_ALinesAdvanceIsRefusedAtItsLine(t *testing.T) {
	source := outcomesSiteWith(outcomesStates, outcomesBlock,
		anOldLine("            advance: { interaction: gate, success: admitted }\n"))
	_, err := dungeonspec.Load([]byte(source))
	require.Error(t, err)
	require.Contains(t, err.Error(), fmt.Sprintf("line %d: %s", lineOf(t, source, "advance: {"), advanceRetired))
}

func TestRetiredConversationWords_ALinesInteractionRequirementIsRefusedAtItsLine(t *testing.T) {
	for name, requires := range map[string]string{
		"plain":  "            requires: [{ interaction: { id: gate, in: [fresh] } }]\n",
		"in not": "            requires: [{ not: { interaction: { id: gate, in: [fresh] } } }]\n",
	} {
		t.Run(name, func(t *testing.T) {
			source := outcomesSiteWith(outcomesStates, outcomesBlock, anOldLine(requires))
			_, err := dungeonspec.Load([]byte(source))
			require.Error(t, err)
			require.Contains(t, err.Error(),
				fmt.Sprintf("line %d: %s", lineOf(t, source, "requires: ["), interactionRequirementRetired))
		})
	}
}

func TestRetiredConversationWords_ASiteThatSaysNoneOfThemStillLoads(t *testing.T) {
	_, err := dungeonspec.Load([]byte(outcomesSiteWith(outcomesStates, outcomesBlock, anOldLine(""))))
	require.NoError(t, err)
}

func TestRetiredConversationWords_LinesWrittenOnceStillLoad(t *testing.T) {
	source := strings.Replace(outcomesSiteWith(outcomesStates, outcomesBlock, "          - use: greeting\n"),
		"\nroom:\n  version: 3",
		"\nconversations:\n  greeting:\n    lines:\n      - { id: hello, say: Come in. }\nroom:\n  version: 3", 1)
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	var said []string
	for _, m := range compiled.Monsters {
		for _, o := range m.Options {
			said = append(said, string(o.ID))
		}
	}
	require.Contains(t, said, "hello", "the line written once is on the one who uses it")
}
