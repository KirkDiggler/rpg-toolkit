// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// statedCards is an in-test sender: a row is `{ card: N }`, and it says "plays
// card N".
type statedCards struct{}

func (statedCards) Name() encounter.SenderName { return "cards" }
func (statedCards) Moments() []encounter.BeatWord {
	return []encounter.BeatWord{{Word: "dealt", Written: encounter.Written{In: encounter.WrittenInOn}, Picks: true, Names: true, Label: "is dealt a hand"}}
}
func (statedCards) Notices() []string                          { return []string{"pot", "stake"} }
func (statedCards) Kind(*behavior.Answer) string               { return "" }
func (statedCards) Open(*behavior.Answer, behavior.Facts) bool { return true }
func (statedCards) CheckRow(*encounter.CheckRowInput) error    { return nil }
func (statedCards) Decode(raw []byte) (json.RawMessage, error) { return raw, nil }
func (statedCards) Words(in *encounter.RowWordsInput) (*encounter.RowWords, error) {
	var row struct{ Card int }
	_ = json.Unmarshal(in.Row.Host, &row)

	return &encounter.RowWords{Full: fmt.Sprintf("plays card %d", row.Card), Folded: fmt.Sprintf("card %d", row.Card)}, nil
}

func TestReadBackSaysAStatedRowInItsSendersWords(t *testing.T) {
	raw, err := os.ReadFile("testdata/machine-site.yaml")
	require.NoError(t, err)
	source := string(raw)
	source = strings.Replace(source, "            - on: barred\n              to: alert\n              do:\n                - pick: barred\n",
		"            - on: barred\n              to: alert\n              do:\n                - pick: barred\n            - on: dealt\n              do:\n                - pick: hand\n", 1)
	source = strings.Replace(source, "    table:\n      post:\n", "    table:\n      hand:\n        from: cards\n        rows:\n          - { card: 3, weight: 2 }\n          - { card: 4, when: [{ number: { name: pot, at_least: 40 } }] }\n          - { card: 5, when: { not: { number: { name: pot, at_least: 10, at_most: 50 } } } }\n      post:\n", 1)

	plain, err := readback.Of(raw)
	require.NoError(t, err)
	require.NotContains(t, plain.Text(), "card", "positive first: the plain site says nothing of cards")

	_, err = readback.Of([]byte(source))
	require.Error(t, err, "the world alone cannot say a list it was not given the sender of")

	given := encounter.SenderSet{"cards": statedCards{}}
	rb, err := readback.OfWith(&readback.OfInput{Raw: []byte(source), Senders: given})
	require.NoError(t, err)
	require.Contains(t, rb.Text(), "plays card 3 (weight 2)", "the full wording is the sender's")
	require.Contains(t, rb.FoldedText(), "Card 3 (weight 2)", "and the folded")
	require.Contains(t, rb.Text(), "the asker's `pot` is at least 40", "a condition on a handed number is said beside the sender's words")
	require.Contains(t, rb.FoldedText(), "If the asker's `pot` is at least 40 → card 4", "and folded")
	require.Contains(t, rb.Text(), "NOT (the asker's `pot` is at least 10 and at most 50)", "a `not` of it too")

	var calls int
	rb, err = readback.OfWith(&readback.OfInput{Raw: []byte(source), SendersFor: func([]dungeonspec.CompiledGameTable) ([]encounter.Sender, error) {
		calls++
		return []encounter.Sender{statedCards{}}, nil
	}})
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Contains(t, rb.Text(), "plays card 3 (weight 2)", "senders built from the site's tables say their rows too")
}

// A stated bundle's rows read back, in the sender's words, where it is used.
func TestReadBackSaysAStatedBundleInItsSendersWords(t *testing.T) {
	raw, err := os.ReadFile("testdata/machine-site.yaml")
	require.NoError(t, err)
	source := string(raw)
	source = strings.Replace(source, "            - on: barred\n              to: alert\n              do:\n                - pick: barred\n",
		"            - on: barred\n              to: alert\n              do:\n                - pick: barred\n            - on: dealt\n              do:\n                - pick: hand\n", 1)
	source = strings.Replace(source, "    table:\n      post:\n", "    table:\n      hand:\n        from: cards\n        rows:\n          - use: fancy\n      post:\n", 1)
	source = strings.Replace(source, "behaviorDefinitions:\n", "bundles:\n  fancy:\n    from: cards\n    rows:\n      - { card: 5 }\nbehaviorDefinitions:\n", 1)

	rb, err := readback.OfWith(&readback.OfInput{Raw: []byte(source), Senders: encounter.SenderSet{"cards": statedCards{}}})
	require.NoError(t, err)
	require.Contains(t, rb.Text(), "plays card 5", "the bundle's row, said in its sender's words where it is used")
}

// A step guarded by `noted:` on a sender's naming moment is said with the one
// the moment names, in the moment's own words (the sender's `About`), not as
// "nobody".
func TestReadBackSaysAGuardOnASendersNamingMomentAboutTheOneItNames(t *testing.T) {
	raw, err := os.ReadFile("testdata/machine-site.yaml")
	require.NoError(t, err)
	source := strings.Replace(string(raw), "            - on: barred\n              to: alert\n              do:\n                - pick: barred\n",
		"            - on: barred\n              to: alert\n              do:\n                - pick: barred\n"+
			"            - on: dealt\n              do:\n                - pick: hand\n"+
			"            - on: dealt\n              when:\n                fact:\n                  name: noted:cheat\n                  op: eq\n                  value: true\n"+
			"              to: posted\n              reason: caught cheating\n", 1)
	source = strings.Replace(source, "    table:\n      post:\n", "    table:\n      hand:\n        from: cards\n        rows:\n          - { card: 3 }\n      post:\n", 1)
	source = strings.Replace(source, "    recipe:\n      ref: site:behaviors:watch\n",
		"    outcomes:\n      alert:\n        - give: { topic: cheat, to: itself, about: the_one_named }\n    recipe:\n      ref: site:behaviors:watch\n", 1)

	rb, err := readback.OfWith(&readback.OfInput{Raw: []byte(source), Senders: encounter.SenderSet{"cards": statedCards{}}})
	require.NoError(t, err)
	require.Contains(t, rb.Text(), "the one `dealt` is about", "the sender's naming moment names someone")
	require.NotContains(t, rb.Text(), "`dealt` is about nobody")
}
