// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_words_test.go: a game names its things (rpg-project#1716, slice
// 28b). `games.<id>.words` gives the game's own word for the table's pot, hand,
// button and turn; the compiler reads it as written and derives nothing. Every
// name here is a PLACEHOLDER OF OURS. Each refusal starts from a game that
// compiles and changes ONE thing, on a fresh input.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// contestWords is the words block of the design's example, written under the
// contest's name.
const contestWords = `    name: The drinking contest
    words:
      pot:    { one: kitty }
      hand:   { one: round, many: rounds, a: a round }
      button: { one: first pour }
      turn:   { one: go }
`

const contestName = "    name: The drinking contest\n"

// withWords is the contest with the words block given in place of its name line's
// words (the lines after `name:` are the block).
func withWords(t *testing.T, block string) string {
	t.Helper()

	return changed(t, contest, contestName, contestName+"    words:\n"+block, false)
}

func TestWrittenGame_TheContestWithWordsCompilesToTheExpectedGame(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(changed(t, contest, contestName, contestWords, false)))
	require.NoError(t, err, "positive first: the contest with its words compiles")
	written := compiled.GameTables[0].Game.Written
	require.NotNil(t, written)

	raw, err := json.Marshal(written)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"words":{"button":{"one":"first pour"},"hand":{"one":"round","many":"rounds","a":"a round"},"pot":{"one":"kitty"},"turn":{"one":"go"}}`)
}

func TestWrittenGame_AGameWithNoWordsCompilesWithNoWordsKey(t *testing.T) {
	var sites []string
	require.NoError(t, filepath.WalkDir("testdata", func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".yaml") {
			sites = append(sites, path)
		}

		return err
	}))
	compiledSome := 0
	for _, site := range sites {
		raw, err := os.ReadFile(site)
		require.NoError(t, err)
		compiled, err := dungeonspec.Load(raw)
		if err != nil {
			continue // a refusal fixture, or a site this test does not compile
		}
		out, err := json.Marshal(compiled.GameTables)
		require.NoError(t, err)
		require.NotContains(t, string(out), `"words"`, "%s writes none, so the compiled game carries none", site)
		compiledSome++
	}
	require.Greater(t, compiledSome, 10, "positive first: the sweep compiled sites")
	for _, game := range []string{lady, contest} {
		compiled, err := dungeonspec.Load([]byte(writtenGameSource(t, game)))
		require.NoError(t, err)
		raw, err := json.Marshal(compiled.GameTables[0].Game.Written)
		require.NoError(t, err)
		require.NotContains(t, string(raw), `"words"`)
	}
}

func TestWrittenGame_WordsAreRefusedByTheirReason(t *testing.T) {
	_, err := dungeonspec.Load([]byte(changed(t, contest, contestName, contestWords, false)))
	require.NoError(t, err, "positive first: the contest with its words compiles")

	const at = "games.drinking-contest.words."
	cases := []struct{ name, block, path, message string }{
		{"a thing outside the four", "      deal: { one: deal }\n", at + "deal",
			`"deal" is not a thing a game names: the things are button, hand, pot, turn`},
		{"a form outside one, many and a", "      pot: { one: kitty, plural: kitties }\n", at + "pot.plural",
			`"plural" is not a key this build reads: they are a, many, one`},
		{"a hand with no many", "      hand: { one: round, a: a round }\n", at + "hand.many",
			"a hand's word needs its plural: write `many: <the plural>` (the screen never adds an s)"},
		{"a hand with no a", "      hand: { one: round, many: rounds }\n", at + "hand.a",
			"a hand's word needs the form that follows a or an: write `a: <the word with its article>`, as `a: a round`"},
		{"many on a pot", "      pot: { one: kitty, many: kitties }\n", at + "pot.many",
			"`many` is not written for the pot: the pot takes `one` only"},
		{"a on a button", "      button: { one: first pour, a: a first pour }\n", at + "button.a",
			"`a` is not written for the button: the button takes `one` only"},
		{"many on a turn", "      turn: { one: go, many: goes }\n", at + "turn.many",
			"`many` is not written for the turn: the turn takes `one` only"},
		{"an empty name", "      pot: { one: \"\" }\n", at + "pot.one",
			"a name is written: write `one: <the word>`"},
		{"a thing with no name", "      pot: {}\n", at + "pot.one",
			"a name is written: write `one: <the word>`"},
		{"a name that begins with the", "      pot: { one: the kitty }\n", at + "pot.one",
			`"the kitty" begins with the article "the": write the bare noun, because the sentence keeps its own article`},
		{"a name that begins with a", "      button: { one: a first pour }\n", at + "button.one",
			`"a first pour" begins with the article "a": write the bare noun, because the sentence keeps its own article`},
		{"a name that begins with an", "      turn: { one: an old go }\n", at + "turn.one",
			`"an old go" begins with the article "an": write the bare noun, because the sentence keeps its own article`},
		{"a plural that begins with the", "      hand: { one: round, many: the rounds, a: a round }\n", at + "hand.many",
			`"the rounds" begins with the article "the": write the bare noun, because the sentence keeps its own article`},
		{"an a that does not begin with a or an", "      hand: { one: round, many: rounds, a: round }\n", at + "hand.a",
			`"round" does not begin with a lower-case "a " or "an ": write the whole form, as ` + "`a: a round` or `a: an innings`"},
		{"an a that begins with a capital", "      hand: { one: round, many: rounds, a: An innings }\n", at + "hand.a",
			`"An innings" does not begin with a lower-case "a " or "an ": write the whole form, as ` + "`a: a round` or `a: an innings`"},
		{"an a that begins with the", "      hand: { one: round, many: rounds, a: the round }\n", at + "hand.a",
			`"the round" does not begin with a lower-case "a " or "an ": write the whole form, as ` + "`a: a round` or `a: an innings`"},
		{"a capital article on a name", "      pot: { one: The kitty }\n", at + "pot.one",
			`"The kitty" begins with the article "the": write the bare noun, because the sentence keeps its own article`},
		{"a name of white space only", "      pot: { one: \"  \" }\n", at + "pot.one",
			"a name is written: write `one: <the word>`"},
		{"a name that starts with white space", "      pot: { one: \" kitty\" }\n", at + "pot.one",
			`" kitty" starts or ends with white space: write the name without it`},
		{"a name that ends with white space", "      button: { one: \"first pour \" }\n", at + "button.one",
			`"first pour " starts or ends with white space: write the name without it`},
		{"a plural that ends with white space", "      hand: { one: round, many: \"rounds \", a: a round }\n", at + "hand.many",
			`"rounds " starts or ends with white space: write the name without it`},
		{"an a that starts with white space", "      hand: { one: round, many: rounds, a: \" a round\" }\n", at + "hand.a",
			`" a round" starts or ends with white space: write the name without it`},
		{"an a with two spaces after its article", "      hand: { one: round, many: rounds, a: \"a  round\" }\n", at + "hand.a",
			`"a  round": the word after "a " is " round", which starts or ends with white space: write the name without it`},
		{"an a whose word begins with an article", "      hand: { one: round, many: rounds, a: a the round }\n", at + "hand.a",
			`"a the round": the word after "a " is "the round", which begins with the article "the": write the bare noun, because the sentence keeps its own article`},
		{"a line break in a name", "      pot: { one: \"kit\\nty\" }\n", at + "pot.one",
			`"kit\nty" holds a control or format character (a line break, a tab, a zero-width space): write the name in plain letters`},
		{"a tab inside a name", "      pot: { one: \"kit\\tty\" }\n", at + "pot.one",
			`"kit\tty" holds a control or format character (a line break, a tab, a zero-width space): write the name in plain letters`},
		{"a zero-width space in a name", "      button: { one: \"first\\u200Bpour\" }\n", at + "button.one",
			`"first\u200bpour" holds a control or format character (a line break, a tab, a zero-width space): write the name in plain letters`},
		{"a byte order mark in a plural", "      hand: { one: round, many: \"\\uFEFFrounds\", a: a round }\n", at + "hand.many",
			`"\ufeffrounds" holds a control or format character (a line break, a tab, a zero-width space): write the name in plain letters`},
		{"a line break in an a form", "      hand: { one: round, many: rounds, a: \"a ro\\nund\" }\n", at + "hand.a",
			`"a ro\nund" holds a control or format character (a line break, a tab, a zero-width space): write the name in plain letters`},
		{"a plural of white space only", "      hand: { one: round, many: \"  \", a: a round }\n", at + "hand.many",
			"a hand's word needs its plural: write `many: <the plural>` (the screen never adds an s)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, withWords(t, c.block)), c.path, c.message)
		})
	}
}

// THE FIRST WORD IS JUDGED AS THE TABLE JUDGES IT: a name's first word (split on any
// white space, the no-break space and the ideographic space included, in any case) is
// never "the", "a" or "an", whether or not anything follows it. The table refuses each of
// these, so the compiler refuses it first, at its path.
func TestWrittenGame_TheFirstWordIsJudgedAsTheTableJudgesIt(t *testing.T) {
	const at = "games.drinking-contest.words."
	bare := func(shown, article string) string {
		return shown + " begins with the article " + `"` + article + `"` + ": write the bare noun, because the sentence keeps its own article"
	}
	rest := func(whole, word, article string) string {
		return whole + `: the word after "a " is ` + word + ", which begins with the article " + `"` + article + `"` + ": write the bare noun, because the sentence keeps its own article"
	}
	cases := []struct{ name, block, path, message string }{
		{"one that is the", "      pot: { one: the }\n", at + "pot.one", bare(`"the"`, "the")},
		{"one that is THE", "      pot: { one: THE }\n", at + "pot.one", bare(`"THE"`, "the")},
		{"one that is a", "      button: { one: a }\n", at + "button.one", bare(`"a"`, "a")},
		{"one that is an", "      turn: { one: an }\n", at + "turn.one", bare(`"an"`, "an")},
		{"many that is THE", "      hand: { one: round, many: THE, a: a round }\n", at + "hand.many", bare(`"THE"`, "the")},
		{"the, a no-break space, then a word", "      pot: { one: \"the\\u00A0kitty\" }\n", at + "pot.one", bare(`"the\u00a0kitty"`, "the")},
		{"the, an ideographic space, then a word", "      pot: { one: \"the\\u3000kitty\" }\n", at + "pot.one", bare(`"the\u3000kitty"`, "the")},
		{"an a form of a and the", "      hand: { one: round, many: rounds, a: a the }\n", at + "hand.a", rest(`"a the"`, `"the"`, "the")},
		{"an a form of a and an", "      hand: { one: round, many: rounds, a: a an }\n", at + "hand.a", rest(`"a an"`, `"an"`, "an")},
		{"an a form of a, the, a no-break space, and a word", "      hand: { one: round, many: rounds, a: \"a the\\u00A0round\" }\n", at + "hand.a", rest(`"a the\u00a0round"`, `"the\u00a0round"`, "the")},
	}
	require.Len(t, cases, 10)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, withWords(t, c.block)), c.path, c.message)
		})
	}
}

// WHAT PASSES: the article check needs the space, so a name that only starts like
// an article is a name, and an a form begins with a lower-case article.
func TestWrittenGame_ANameThatOnlyStartsLikeAnArticleIsAName(t *testing.T) {
	for _, one := range []string{"anvil", "theatre", "a-frame", "another", "Tavern"} {
		t.Run(one, func(t *testing.T) {
			require.Empty(t, refusals(t, withWords(t, "      pot: { one: "+one+" }\n")), "%s is a name", one)
		})
	}
	require.Empty(t, refusals(t, withWords(t, "      hand: { one: innings, many: innings, a: an innings }\n")), "positive: an a form with a lower-case an")
	require.Empty(t, refusals(t, withWords(t, "      pot: { one: café }\n")), "positive: letters outside ASCII are letters")
	require.Empty(t, refusals(t, withWords(t, "      hand: { one: round, many: rounds, a: a round }\n")), "positive: an a form with one space")
}

// THE SWEEP: each form on each thing.
func TestWrittenGame_EveryFormOnEveryThing(t *testing.T) {
	forms := map[string]string{"one": "one: word", "many": "many: words", "a": "a: a word"}
	for _, thing := range []string{"pot", "hand", "button", "turn"} {
		for _, form := range []string{"one", "many", "a"} {
			block := "      " + thing + ": { one: word, " + forms[form] + " }\n"
			if form == "one" {
				block = "      " + thing + ": { one: word }\n"
			}
			if thing == "hand" {
				block = "      hand: { one: word, many: words, a: a word }\n"
			}
			t.Run(thing+" "+form, func(t *testing.T) {
				errs := refusals(t, withWords(t, block))
				takes := thing == "hand" || form == "one"
				if takes {
					require.Empty(t, errs, "%s takes %s", thing, form)
				} else {
					require.NotEmpty(t, errs, "%s takes `one` only", thing)
				}
			})
		}
	}
}
