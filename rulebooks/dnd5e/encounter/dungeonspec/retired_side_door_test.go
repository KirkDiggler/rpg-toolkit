// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// retired_side_door_test.go holds S6b-2 of the one-door story
// (rpg-project#1583): the table's side door is gone, and each word it used is
// refused by name, with what to write instead, on a fresh compile.

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func machineSiteWith(t *testing.T, edit func(string) string) string {
	t.Helper()
	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)

	return edit(string(raw))
}

func loadWorld(source string) error {
	_, err := dungeonspec.Load([]byte(source))

	return err
}

func TestPlayIsRefusedByNameWithWhereItWent(t *testing.T) {
	require.NoError(t, loadWorld(machineSiteWith(t, func(s string) string { return s })), "positive first: the site as it is")

	err := loadWorld(machineSiteWith(t, func(s string) string {
		return strings.Replace(s, "      post:\n        - say: All quiet.\n", "      post:\n        - say: All quiet.\n        - { play: careful }\n", 1)
	}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "`play` is retired: a style of play is a bundle of the table's rows placed on the creature")
	require.Contains(t, err.Error(), "`<list>: { from: <sender>, rows: [ … ] }`")
}

func TestAStateNamingAListIsRefusedByName(t *testing.T) {
	var calls int
	state := func(list string) func(string) string {
		return func(s string) string {
			return strings.Replace(s, "        posted:\n          transitions:\n", "        posted:\n          play: "+list+"\n          transitions:\n", 1)
		}
	}
	err := loadWorld(machineSiteWith(t, state("post")))
	require.Error(t, err)
	require.Contains(t, err.Error(), "a state's `play: <list>` is retired")
	require.Contains(t, err.Error(), "no state names a list for a sender")
	require.Contains(t, err.Error(), "recipe.states.posted.play")

	// A state naming a STATED list is refused the same way (it compiled before).
	_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, state("hand"))), SendersFor: cardsFor(&calls, nil)})
	require.Error(t, err)
	require.Contains(t, err.Error(), "a state's `play: <list>` is retired")
}

func TestAStateWritingAnswersNativelyIsRefusedByNameEmptyOrNot(t *testing.T) {
	require.NoError(t, loadWorld(machineSiteWith(t, func(s string) string { return s })), "positive first: the site as it is")
	for name, written := range map[string]string{
		"a list named": "answers: { table: post }",
		"an empty map": "answers: {}",
		"no value":     "answers:",
	} {
		t.Run(name, func(t *testing.T) {
			err := loadWorld(machineSiteWith(t, func(s string) string {
				return strings.Replace(s, "        posted:\n          transitions:\n", "        posted:\n          "+written+"\n          transitions:\n", 1)
			}))
			require.Error(t, err)
			require.Contains(t, err.Error(), "a state's `answers` is retired")
			require.Contains(t, err.Error(), "a step picks the list on the table's moment")
			require.Contains(t, err.Error(), "recipe.states.posted.answers")
		})
	}
}

func TestWaysOnAGameAreRefusedByNameEmptyOrNot(t *testing.T) {
	raw, err := os.ReadFile("testdata/table-games/site.yaml")
	require.NoError(t, err)
	require.NoError(t, loadWorld(string(raw)), "positive first: the site as it is")
	require.Contains(t, string(raw), "    tie: split\n", "the fixture still has a written game")
	for name, written := range map[string]string{
		"a mapping":    "    ways: { gambler: { keep: careful } }\n",
		"empty braces": "    ways: {}\n",
		"no value":     "    ways:\n",
	} {
		t.Run(name, func(t *testing.T) {
			err := loadWorld(strings.Replace(string(raw), "    tie: split\n", written+"    tie: split\n", 1))
			require.Error(t, err)
			require.Contains(t, err.Error(), "`ways` on a game is retired")
			require.Contains(t, err.Error(), "the game holds rules only and carries no ways of playing")
		})
	}
}

// picky decodes anything and refuses a `taboo` row in its own CheckRow, so a
// refusal only the check can make is told where a bundle is written.
type picky struct{ cards }

func (picky) Decode(raw []byte) (json.RawMessage, error) { return raw, nil }
func (picky) CheckRow(in *encounter.CheckRowInput) error {
	if strings.Contains(string(in.Row.Host), "taboo") {
		return fmt.Errorf("answer %q entry %d: a row of picky never says taboo: %w", in.Key, in.Index, encounter.ErrBadAnswer)
	}

	return nil
}

func (picky) Words(*encounter.RowWordsInput) (*encounter.RowWords, error) {
	return &encounter.RowWords{Full: "plays picky", Folded: "plays picky"}, nil
}

func TestAnUnusedStatedBundleIsHeldToItsSendersCheckRow(t *testing.T) {
	factory := func([]dungeonspec.CompiledGameTable) ([]encounter.Sender, error) {
		return []encounter.Sender{picky{}}, nil
	}
	load := func(row string) error {
		source := statedSite(t, func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "bundles:\n  spare:\n    from: cards\n    rows:\n      - "+row+"\nbehaviorDefinitions:\n", 1)
		})
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: factory})

		return err
	}
	require.NoError(t, load("{ card: 4 }"), "positive first: a row Decode accepts and CheckRow allows")
	err := load("{ card: 4, taboo: 1 }")
	require.Error(t, err, "Decode accepts it; only CheckRow refuses it")
	require.Contains(t, err.Error(), "bundles.spare")
	require.Contains(t, err.Error(), "a row of picky never says taboo")
}

// An authored stated list and stated bundle refuse the retired `play` in the
// dialect's sentence, with what to write instead: the sender never gets to say
// "`play` is not a word of cards" alone.
func TestPlayInAStatedListOrBundleIsRefusedByTheDialectsSentence(t *testing.T) {
	var calls int
	load := func(edit func(string) string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edit)), SendersFor: cardsFor(&calls, nil)})

		return err
	}
	require.NoError(t, load(func(s string) string { return s }), "positive first: the stated site as it is")
	for name, edit := range map[string]func(string) string{
		"a stated list": func(s string) string {
			return strings.Replace(s, "          - { card: 7 }\n", "          - { card: 7, play: careful }\n", 1)
		},
		"a stated bundle": func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "bundles:\n  fancy:\n    from: cards\n    rows:\n      - { card: 5, play: careful }\nbehaviorDefinitions:\n", 1)
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := load(edit)
			require.Error(t, err)
			require.Contains(t, err.Error(), "`play` is retired: a style of play is a bundle of the table's rows placed on the creature")
			require.Contains(t, err.Error(), "`<list>: { from: <sender>, rows: [ … ] }`")
			require.NotContains(t, err.Error(), "is not a word of cards")
		})
	}
}
