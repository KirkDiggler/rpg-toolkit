// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A GAME NAMES ITS THINGS (rpg-project#1716, S28a): the written game's `words` are the
// author's forms for the pot, the hand, the button and the turn, carried as written
// and omitted when none are written. The table derives nothing from a name.

// contestWords is the contest written with the words the design's example gives
// (placeholders of ours).
const contestWords = `"words": {"pot": {"one": "kitty"}, "hand": {"one": "round", "many": "rounds", "a": "a round"}, "button": {"one": "first pour"}, "turn": {"one": "go"}}`

func contestWithWords(words string) string {
	if words == "" {
		return writtenContestJSON
	}

	return strings.Replace(writtenContestJSON, `"tie": "split"`, `"tie": "split", `+words, 1)
}

func gameOf(t *testing.T, written string) (tableplay.Game, error) {
	t.Helper()

	return tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "drinking-contest", Name: "The drinking contest (placeholder)", Written: json.RawMessage(written)})
}

// wordsOn is the `words` the JSON of a game, a view's game or a sitting's settings holds.
func wordsOn(t *testing.T, raw []byte) map[string]map[string]string {
	t.Helper()
	var doc struct {
		Words map[string]map[string]string `json:"words"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))

	return doc.Words
}

func marshalled(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)

	return raw
}

var contestWordsWant = map[string]map[string]string{
	"pot":    {"one": "kitty"},
	"hand":   {"one": "round", "many": "rounds", "a": "a round"},
	"button": {"one": "first pour"},
	"turn":   {"one": "go"},
}

func TestAGamesWordsAreReadAsWritten(t *testing.T) {
	plain, err := gameOf(t, contestWithWords(""))
	require.NoError(t, err)
	require.Empty(t, wordsOn(t, marshalled(t, plain)), "positive first: a game with no words carries none")
	require.NotContains(t, string(marshalled(t, plain)), `"words"`, "and the key is left out")

	g, err := gameOf(t, contestWithWords(contestWords))
	require.NoError(t, err)
	require.Equal(t, contestWordsWant, wordsOn(t, marshalled(t, g)), "every form as the author wrote it: no plural, article or capital is made")
}

// A GAME'S WORDS REACH EVERY VIEW UNCHANGED: the view carries the game, so the whole
// read, a seat's read, a bystander's and a step's view all hold the same words. They are
// public, so nothing is widened and no per-viewer test is needed.
func TestAGamesWordsReachEveryViewUnchanged(t *testing.T) {
	g, err := gameOf(t, contestWithWords(contestWords))
	require.NoError(t, err)
	data, _ := contestPlayers(t, func(s *tableplay.Settings) { s.Game = g })
	plain, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.Equal(t, contestWordsWant, wordsOn(t, marshalled(t, plain.Game)), "the whole read")
	for _, viewer := range []string{"alice", "bram", "guard-a", "a-stranger", ""} {
		view, err := tableplay.ViewFor(data, viewer, allKinds)
		require.NoError(t, err)
		require.Equal(t, contestWordsWant, wordsOn(t, marshalled(t, view.Game)), "viewer %q", viewer)
	}
	out, _, err := drinkBy(t, data, "alice", 15)
	require.NoError(t, err)
	require.NotEmpty(t, out.Steps)
	for _, step := range out.Steps {
		require.Equal(t, contestWordsWant, wordsOn(t, marshalled(t, step.View.Game)), "a %s step's view", step.Kind)
	}
	require.Equal(t, contestWordsWant, wordsOn(t, marshalled(t, out.Data.Settings.Game)), "and the saved sitting")
}

// THE SAME REFUSALS AT EVERY DOOR: each word the table cannot carry is refused by name,
// saying what to write, when the game is built, when it is handed straight to NewSitting
// and when a saved sitting holding it is read.
func TestAGamesWordsAreRefusedByNameAtEveryDoor(t *testing.T) {
	good := `"words": {"hand": {"one": "round", "many": "rounds", "a": "a round"}}`
	_, err := gameOf(t, contestWithWords(good))
	require.NoError(t, err, "positive first: the words the table carries build")

	cases := []struct{ name, words, reason string }{
		{"a thing it does not know", `"words": {"table": {"one": "board"}}`, `the game's words name "table"`},
		{"a hand with no many", `"words": {"hand": {"one": "round", "a": "a round"}}`, "the game's word for the hand is written without `many`"},
		{"a hand with no a", `"words": {"hand": {"one": "round", "many": "rounds"}}`, "the game's word for the hand is written without `a`"},
		{"a hand with neither", `"words": {"hand": {"one": "round"}}`, "the game's word for the hand is written without `many` and `a`"},
		{"a thing with no one", `"words": {"pot": {}}`, "the game's word for the pot has no `one`"},
		{"a one that begins with the", `"words": {"pot": {"one": "the kitty"}}`, `begins with an article`},
		{"a one that begins with A", `"words": {"button": {"one": "A first pour"}}`, `begins with an article`},
		{"a many that begins with an", `"words": {"hand": {"one": "round", "many": "an innings", "a": "a round"}}`, `begins with an article`},
		{"an a that begins with no article", `"words": {"hand": {"one": "round", "many": "rounds", "a": "round"}}`, `does not begin with a lower-case "a " or "an "`},
		{"an a that begins with the", `"words": {"hand": {"one": "round", "many": "rounds", "a": "the round"}}`, `does not begin with a lower-case "a " or "an "`},
		{"an a that begins with a capital", `"words": {"hand": {"one": "innings", "many": "innings", "a": "An innings"}}`, `does not begin with a lower-case "a " or "an "`},
		{"a many on the pot", `"words": {"pot": {"one": "kitty", "many": "kitties"}}`, "the game's word for the pot writes `many`, and the pot takes `one` only"},
		{"an a on the button", `"words": {"button": {"one": "first pour", "a": "a first pour"}}`, "the game's word for the button writes `a`, and the button takes `one` only"},
		{"a many on the turn", `"words": {"turn": {"one": "go", "many": "goes"}}`, "the game's word for the turn writes `many`, and the turn takes `one` only"},
		{"a blank one", `"words": {"pot": {"one": "   "}}`, "the game's `one` form for the pot is blank"},
		{"a one with white space before it", `"words": {"pot": {"one": " kitty"}}`, "has white space at its start or end"},
		{"a one with white space after it", `"words": {"pot": {"one": "kitty "}}`, "has white space at its start or end"},
		{"an article followed by a tab", `"words": {"pot": {"one": "the\tkitty"}}`, "holds a character that cannot be shown"},
		{"an a with two spaces after its article", `"words": {"hand": {"one": "round", "many": "rounds", "a": "a  round"}}`, "after its article"},
		{"an a with a second article", `"words": {"hand": {"one": "round", "many": "rounds", "a": "a the round"}}`, "after its article"},
		{"an a with nothing after its article", `"words": {"hand": {"one": "round", "many": "rounds", "a": "a "}}`, "after its article"},
		{"a line break inside a word", `"words": {"pot": {"one": "kit\nty"}}`, "holds a character that cannot be shown"},
		{"a tab inside a word", `"words": {"pot": {"one": "kit\tty"}}`, "holds a character that cannot be shown"},
		{"a lone zero-width space", `"words": {"pot": {"one": "\u200b"}}`, "holds a character that cannot be shown"},
		{"a zero-width space after an article", `"words": {"pot": {"one": "the\u200bkitty"}}`, "holds a character that cannot be shown"},
		{"a byte order mark", `"words": {"button": {"one": "\ufefffirst pour"}}`, "holds a character that cannot be shown"},
		{"a control character in an a form", `"words": {"hand": {"one": "round", "many": "rounds", "a": "a rou\u0007nd"}}`, "holds a character that cannot be shown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := gameOf(t, contestWithWords(c.words))
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			require.ErrorContains(t, err, c.reason, "WrittenGame")

			// the game handed straight to NewSitting, and a saved sitting holding it: the
			// words are put on the game as JSON, since it is the JSON a save holds
			settings := contestSettings()
			settings.Game = mustGame(t, contestWithWords(""))
			var handed tableplay.Settings
			require.NoError(t, json.Unmarshal(withWords(t, marshalled(t, settings), c.words), &handed))
			_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: handed, Host: anyHost})
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			require.ErrorContains(t, err, c.reason, "NewSitting")
			saved := newTable(t, contestSettings(), "alice")
			var loaded tableplay.SittingData
			require.NoError(t, json.Unmarshal(withWords(t, marshalled(t, saved), c.words), &loaded))
			_, err = tableplay.ViewOf(loaded, allKinds)
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			require.ErrorContains(t, err, c.reason, "a load")
		})
	}
}

// withWords puts a `"words": {...}` key on the game of a settings or a sitting's JSON.
func withWords(t *testing.T, raw []byte, words string) []byte {
	t.Helper()
	require.Equal(t, 1, strings.Count(string(raw), `"authored":`), "the game is written once")

	return []byte(strings.Replace(string(raw), `"authored":`, words+`,"authored":`, 1))
}

func mustGame(t *testing.T, written string) tableplay.Game {
	t.Helper()
	g, err := gameOf(t, written)
	require.NoError(t, err)

	return g
}

// A GAME WITH NO WORDS IS BYTE-IDENTICAL: the saved sitting holds no `words` key
// (the golden hand and the written goldens pin the bytes themselves), and a real save
// from before words loads and shows today's: none.
func TestAGameWithNoWordsSavesAndShowsNone(t *testing.T) {
	data := newTable(t, contestSettings(), "alice")
	require.NotContains(t, string(marshalled(t, data)), `"words"`)

	older := []string{"testdata/saved-contest-builtin-v0.298.1.json", "testdata/saved-ladys-favor-v0.298.1-cup-true.json"}
	for _, file := range older {
		raw, err := os.ReadFile(file)
		require.NoError(t, err)
		require.NotContains(t, string(raw), `"words"`, "positive first: %s is a save from before words", file)
		var saved tableplay.SittingData
		require.NoError(t, json.Unmarshal(raw, &saved))
		view, err := tableplay.ViewOf(saved, anyHost)
		require.NoError(t, err)
		require.NotContains(t, string(marshalled(t, view)), `"words"`, file)
		require.NotContains(t, string(marshalled(t, saved)), `"words"`, "%s: read and saved again, still none", file)
	}
}

// A VIEW AND A SITTING DO NOT SHARE THEIR WORDS: changing the words a view holds changes
// nothing of the sitting's. Mutant: drop the clone of the words in cloneGame.
func TestAViewsWordsAreACopyOfTheSittings(t *testing.T) {
	g := mustGame(t, contestWithWords(contestWords))
	data, _ := contestPlayers(t, func(s *tableplay.Settings) { s.Game = g })
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.Equal(t, "kitty", view.Game.Words["pot"].One, "positive first: the view holds the words")
	view.Game.Words["pot"] = tableplay.Forms{One: "changed"}
	delete(view.Game.Words, "hand")
	require.Equal(t, "kitty", data.Settings.Game.Words["pot"].One)
	require.Contains(t, data.Settings.Game.Words, "hand")
	require.Equal(t, "kitty", g.Words["pot"].One, "and the built game's")
}
