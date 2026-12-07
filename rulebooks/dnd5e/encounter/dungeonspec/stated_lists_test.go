// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// stated_lists_test.go holds S6b-1 of the one-door story (rpg-project#1583,
// ruling 25 on rpg-project#851): a list STATES ITS SENDER, a row of it is
// decoded and judged by that sender, and the senders reach the site check
// through a factory from the compiled game tables. The sender is an in-test
// `cards`: no table, die or game word lives in the dungeonspec package.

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
)

// cards is a sender whose row is `{ card: N }`, N from 1 to 9, and which
// refuses a seven for the creature named `g2`.
type cards struct{}

func (cards) Name() encounter.SenderName { return "cards" }
func (cards) Moments() []encounter.BeatWord {
	return []encounter.BeatWord{
		{Word: "dealt", Written: encounter.Written{In: encounter.WrittenInOn}, Picks: true, Names: true, Label: "is dealt a hand"},
		{Word: "tallied", Written: encounter.Written{In: encounter.WrittenInOn}, Picks: true, Label: "is tallied"},
	}
}
func (cards) Notices() []string                          { return []string{"pot", "stake"} }
func (cards) Kind(*behavior.Answer) string               { return "" }
func (cards) Open(*behavior.Answer, behavior.Facts) bool { return true }

func (cards) Decode(raw []byte) (json.RawMessage, error) {
	var in map[string]any
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	for key := range in {
		if key != "card" {
			return nil, fmt.Errorf("`%s` is not a word of cards: a row is { card: N }", key)
		}
	}
	n, ok := in["card"].(float64)
	if !ok || n < 1 || n > 9 {
		return nil, fmt.Errorf("a row is { card: 1 to 9 }")
	}

	return json.Marshal(map[string]int{"card": int(n)})
}

func (cards) CheckRow(in *encounter.CheckRowInput) error {
	if in.Creature == "g2" && string(in.Row.Host) == `{"card":7}` {
		return fmt.Errorf("answer %q entry %d: the seat g2 sits at deals no seven: %w", in.Key, in.Index, encounter.ErrBadAnswer)
	}
	if len(in.Row.Host) == 0 {
		return fmt.Errorf("answer %q entry %d: a row of cards is a card: %w", in.Key, in.Index, encounter.ErrBadAnswer)
	}

	return nil
}

func (cards) Words(in *encounter.RowWordsInput) (*encounter.RowWords, error) {
	var row struct{ Card int }
	_ = json.Unmarshal(in.Row.Host, &row)
	words := fmt.Sprintf("plays card %d", row.Card)

	return &encounter.RowWords{Full: words, Folded: words}, nil
}

func cardsFor(calls *int, seen *[]dungeonspec.CompiledGameTable) dungeonspec.SendersFor {
	return func(tables []dungeonspec.CompiledGameTable) ([]encounter.Sender, error) {
		*calls++
		if seen != nil {
			*seen = tables
		}

		return []encounter.Sender{cards{}}, nil
	}
}

const (
	machineSite  = "readback/testdata/machine-site.yaml"
	barredStep   = "            - on: barred\n              to: alert\n              do:\n                - pick: barred\n"
	postTable    = "    table:\n      post:\n"
	handList     = "      hand:\n        from: cards\n        rows:\n          - { card: 3, weight: 2 }\n          - { card: 7 }\n"
	dealtOnHand  = "            - on: dealt\n              do:\n                - pick: hand\n"
	secondGuard  = "      - id: g2\n        ref: dnd5e:monsters:guard\n        startingCell: { location: { q: 1, r: 0 }, facing: e }\n"
	secondBinder = "      g2:\n        faction: watch\n        behaviors:\n          - id: policy\n            use: watch\n"
)

// statedSite is the machine site with a `hand` list that states `cards`, a
// step that picks it when a hand is dealt, and the edits given.
func statedSite(t *testing.T, edits ...func(string) string) string {
	t.Helper()
	raw, err := os.ReadFile(machineSite)
	require.NoError(t, err)
	source := string(raw)
	for _, want := range []string{barredStep, postTable} {
		require.Contains(t, source, want, "the fixture still has the lines these scenes edit")
	}
	source = strings.Replace(source, barredStep, barredStep+dealtOnHand, 1)
	source = strings.Replace(source, postTable, "    table:\n"+handList+"      post:\n", 1)
	for _, edit := range edits {
		source = edit(source)
	}

	return source
}

func TestAListFromASenderDecodesItsRowsByThatSendersWords(t *testing.T) {
	var calls int
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t)), SendersFor: cardsFor(&calls, nil)})
	require.NoError(t, err, "positive first: the site compiles where the sender is given")

	var guard *dungeonspec.MonsterPlacement
	for i := range compiled.Monsters {
		if compiled.Monsters[i].ID == "g" {
			guard = &compiled.Monsters[i]
		}
	}
	require.NotNil(t, guard)
	bound := guard.Behaviors.Instances[0]
	require.Equal(t, map[behavior.AnswerKey]encounter.SenderName{"hand": "cards"}, bound.Lists, "the list says its sender, and the world's lists say none")
	rows := bound.Instance.Table["hand"]
	require.Len(t, rows, 2)
	require.Equal(t, json.RawMessage(`{"card":3}`), rows[0].Host, "the sender's canonical bytes")
	require.Equal(t, 2, rows[0].Weight, "a shared key is the row's own")
	require.Empty(t, bound.Instance.Table["post"][0].Host, "a bare list is the world's, as it was")
}

func TestASiteWithASendersListLoadsOnlyWithThatSenderGiven(t *testing.T) {
	source := []byte(statedSite(t))
	_, err := dungeonspec.Load(source)
	require.Error(t, err)
	require.Contains(t, err.Error(), `the list "hand" states the sender "cards"`)
	require.Contains(t, err.Error(), "LoadWith")

	var calls int
	_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: source, SendersFor: cardsFor(&calls, nil)})
	require.NoError(t, err)
	require.Equal(t, 1, calls, "the factory is asked once per compile")
}

func TestASendersListRefusesAWorldWordAndABadCard(t *testing.T) {
	var calls int
	load := func(edit string) error {
		source := statedSite(t, func(s string) string { return strings.Replace(s, "          - { card: 7 }\n", edit, 1) })
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: cardsFor(&calls, nil)})
		return err
	}
	require.NoError(t, load("          - { card: 7 }\n"), "positive first")

	err := load("          - { card: 7, hold: {} }\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "`hold` is not a word of cards")
	err = load("          - { card: 12 }\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "a row is { card: 1 to 9 }")
}

func TestASeatedCreaturesRowsAreJudgedAgainstHisSeat(t *testing.T) {
	var calls int
	two := func(s string) string {
		s = strings.Replace(s, "    monsterDeclarations:\n", "    monsterDeclarations:\n"+secondGuard, 1)

		return strings.Replace(s, "    monsterBindings:\n", "    monsterBindings:\n"+secondBinder, 1)
	}
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t)), SendersFor: cardsFor(&calls, nil)})
	require.NoError(t, err, "positive first: g alone, any card")

	_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, two)), SendersFor: cardsFor(&calls, nil)})
	require.Error(t, err, "the same definition on g2, whom the sender judges differently")
	require.Contains(t, err.Error(), "the seat g2 sits at deals no seven")
	require.Contains(t, err.Error(), "monsterBindings.g2", "refused at his own behaviors path")
}

func TestAStepPickingAStatedListOnAnotherSendersMomentIsRefused(t *testing.T) {
	var calls int
	load := func(edit func(string) string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edit)), SendersFor: cardsFor(&calls, nil)})
		return err
	}
	require.NoError(t, load(func(s string) string { return s }), "positive first: `hand` is picked on cards' own moment")

	err := load(func(s string) string {
		return strings.Replace(s, "            - on: time\n              do:\n                - pick: post\n            - on: fact", "            - on: time\n              do:\n                - pick: hand\n            - on: fact", 1)
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), `the world's moment "time" picks only from the world's lists, and the list "hand" answers to cards`)

	err = load(func(s string) string { return strings.Replace(s, "- pick: hand\n", "- pick: post\n", 1) })
	require.Error(t, err)
	require.Contains(t, err.Error(), `the moment "dealt" is cards's and picks only from its lists, and the list "post" answers to world`)
}

func TestTheSendersAreBuiltFromTheSitesTables(t *testing.T) {
	raw, err := os.ReadFile("testdata/table-games/site.yaml")
	require.NoError(t, err)
	var calls int
	var seen []dungeonspec.CompiledGameTable
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: raw, SendersFor: cardsFor(&calls, &seen)})
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.NotEmpty(t, seen, "positive first: the site declares a table")
	require.Equal(t, compiled.GameTables, seen, "the factory sees the tables the site compiles")
}

func TestMachineWordsWithServesASendersMoments(t *testing.T) {
	set, err := encounter.NewSenderSet(&encounter.NewSenderSetInput{Senders: []encounter.Sender{cards{}}})
	require.NoError(t, err)
	has := func(words encounter.MachineWordsTable, sender encounter.SenderName) bool {
		for _, b := range words.Beats {
			if b.Word == "dealt" && b.Sender == sender {
				return true
			}
		}
		return false
	}
	require.False(t, has(encounter.MachineWords(), "cards"), "positive first: the one-argument form is the world's")
	require.True(t, has(encounter.MachineWordsWith(&encounter.MachineWordsWithInput{Senders: set}), "cards"))
}

// A stated list is written where a sender's routine is: a definition's table.
func TestAStatedListOutsideADefinitionsTableIsRefusedByWhereItGoes(t *testing.T) {
	var calls int
	load := func(edit string) error {
		source := statedSite(t, func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", edit+"behaviorDefinitions:\n", 1)
		})
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: cardsFor(&calls, nil)})
		return err
	}
	require.NoError(t, load("tables:\n  drill:\n    time:\n      - say: Steady.\n"), "positive first: a bare list in a root table")

	err := load("tables:\n  drill:\n    time:\n      from: cards\n      rows:\n        - { card: 3 }\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "tables.drill.on.time")
	require.Contains(t, err.Error(), "is written in a behavior definition's `table:`")
}

const statedBundle = "bundles:\n  fancy:\n    from: cards\n    rows:\n      - { card: 5 }\n"

// A bundle states whose words it holds, and is used only in a list of that
// sender.
func TestABundleStatesWhoseWordsItHolds(t *testing.T) {
	var calls int
	load := func(edits ...func(string) string) (dungeonspec.Compiled, error) {
		edits = append([]func(string) string{func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", statedBundle+"behaviorDefinitions:\n", 1)
		}}, edits...)

		return dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edits...)), SendersFor: cardsFor(&calls, nil)})
	}
	inHand := func(s string) string {
		return strings.Replace(s, "          - { card: 7 }\n", "          - { card: 7 }\n          - use: fancy\n", 1)
	}
	compiled, err := load(inHand)
	require.NoError(t, err, "positive first: a cards bundle in a cards list")
	var rows []encounter.Answer
	for _, m := range compiled.Monsters {
		if m.ID == "g" {
			rows = m.Behaviors.Instances[0].Instance.Table["hand"]
		}
	}
	require.Len(t, rows, 3)
	require.Len(t, rows[2].Rows, 1, "the bundle is a group")
	require.Equal(t, json.RawMessage(`{"card":5}`), rows[2].Rows[0].Host, "its row is decoded by the sender")

	_, err = load(func(s string) string {
		return strings.Replace(s, "      post:\n        - say: All quiet.\n", "      post:\n        - use: fancy\n", 1)
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), `bundle "fancy" holds cards's words, and this list is the world's`)

	_, err = load(inHand, func(s string) string {
		return strings.Replace(s, "bundles:\n  fancy:\n    from: cards\n", "bundles:\n  fancy:\n", 1)
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), `bundle "fancy" holds the world's words, and this list is cards's`)
}

// A sequence's native body holds the world's lists as arrays; a stated list
// has no word there, and the refusal says where it is written. A root `tables:`
// and an `on:` hold the world's lists too, and say so.
func TestAFormThatHoldsTheWorldsListsRefusesFromByWhereASendersListIsWritten(t *testing.T) {
	var calls int
	load := func(edit string) error {
		source := statedSite(t, func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", edit+"behaviorDefinitions:\n", 1)
		})
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: cardsFor(&calls, nil)})
		return err
	}
	err := load("tables:\n  drill:\n    time:\n      from: cards\n      rows:\n        - { card: 3 }\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "this form holds the world's lists, keyed by the world's own triggers")
	require.Contains(t, err.Error(), "written in a behavior definition's `table:`")
}

func TestASequencesNativeBodyRefusesAStatedListByWhereItIsWritten(t *testing.T) {
	raw, err := os.ReadFile("testdata/behavior-patrol-consumer.yaml")
	require.NoError(t, err)
	_, err = dungeonspec.Load(raw)
	require.NoError(t, err, "positive first: the sequence loads as it is")

	stated := strings.Replace(string(raw), "        move:\n          - {Weight: {$param: weight}, Toward: {At: {$item: true}}}\n",
		"        move:\n          from: cards\n          rows: [{card: 3}]\n", 1)
	require.NotEqual(t, string(raw), stated, "the fixture still has the table this scene edits")
	_, err = dungeonspec.Load([]byte(stated))
	require.Error(t, err)
	require.Contains(t, err.Error(), "a sequence's native body holds the world's lists, each an array of rows")
	require.Contains(t, err.Error(), "written in a recipe definition's `table:`")
}

// talkative owns a `say` key: its row is `{ card: N, say: "…" }`.
type talkative struct{ cards }

func (talkative) Name() encounter.SenderName { return "chatty" }
func (talkative) Decode(raw []byte) (json.RawMessage, error) {
	var in map[string]any
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	for key := range in {
		if key != "card" && key != "say" {
			return nil, fmt.Errorf("`%s` is not a word of chatty", key)
		}
	}
	return json.Marshal(in)
}

// A line, how loudly and an activity are not shared row keys: a landing returns
// only the sender's answer, so they go to the sender, which owns or refuses them.
func TestSayIsTheSendersToOwnOrRefuse(t *testing.T) {
	withSay := func(sender string) string {
		return statedSite(t, func(s string) string {
			s = strings.Replace(s, "from: cards", "from: "+sender, 1)

			return strings.Replace(s, "          - { card: 7 }\n", "          - { card: 7, say: Psst. }\n", 1)
		})
	}
	var calls int
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(withSay("cards")), SendersFor: cardsFor(&calls, nil)})
	require.Error(t, err, "cards owns no `say`")
	require.Contains(t, err.Error(), "`say` is not a word of cards")

	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(withSay("chatty")), SendersFor: func([]dungeonspec.CompiledGameTable) ([]encounter.Sender, error) {
		return []encounter.Sender{talkative{}}, nil
	}})
	require.NoError(t, err, "positive: a sender that owns `say` takes it")
	for _, m := range compiled.Monsters {
		if m.ID == "g" {
			require.JSONEq(t, `{"card":7,"say":"Psst."}`, string(m.Behaviors.Instances[0].Instance.Table["hand"][1].Host))
			require.Empty(t, m.Behaviors.Instances[0].Instance.Table["hand"][1].Say, "the world's line field stays empty: the sender's answer is the sender's")
		}
	}
}

// recorder notes what the encounter hands a sender.
type recorder struct {
	cards
	decoded   *[]string
	creatures *[]string
}

func (r recorder) Decode(raw []byte) (json.RawMessage, error) {
	*r.decoded = append(*r.decoded, string(raw))

	return json.RawMessage(`{"card":1}`), nil
}

func (r recorder) CheckRow(in *encounter.CheckRowInput) error {
	*r.creatures = append(*r.creatures, string(in.Creature))

	return nil
}

func recordingFactory(decoded, creatures *[]string) dungeonspec.SendersFor {
	return func([]dungeonspec.CompiledGameTable) ([]encounter.Sender, error) {
		return []encounter.Sender{recorder{decoded: decoded, creatures: creatures}}, nil
	}
}

func TestTheKeysAreHandedToTheSenderInTheOrderTheFileWroteThem(t *testing.T) {
	var decoded, creatures []string
	source := statedSite(t, func(s string) string {
		s = strings.Replace(s, "          - { card: 7 }\n", "          - { card: 7 }\n          - use: fancy\n", 1)

		return strings.Replace(s, "behaviorDefinitions:\n", "bundles:\n  fancy:\n    from: cards\n    rows:\n      - { zeta: 1, card: 5, alpha: 2, weight: 3 }\nbehaviorDefinitions:\n", 1)
	})
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: recordingFactory(&decoded, &creatures)})
	require.NoError(t, err)
	require.Contains(t, decoded, `{"zeta":1,"card":5,"alpha":2}`, "a bundle's keys arrive in the order the file wrote them, the shared `weight` kept back")
	require.Contains(t, decoded, `{"card":3}`, "positive first: a definition's own rows arrive too (through the native table, whose keys are canonical)")
}

func TestOnlyACreatureWhoUsesTheDefinitionIsNamedToTheSender(t *testing.T) {
	var decoded, creatures []string
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t)), SendersFor: recordingFactory(&decoded, &creatures)})
	require.NoError(t, err)
	unplaced, placed := 0, 0
	for _, c := range creatures {
		switch c {
		case "":
			unplaced++
		case "g":
			placed++
		}
	}
	require.Equal(t, 2, placed, "the two rows are judged once against g, who uses the definition")
	require.Equal(t, 4, unplaced, "and twice unplaced: the binding's own check and the check of every definition")
}

const (
	unusedDefinition = "  idle-style:\n    recipe:\n      ref: site:behaviors:idle-style\n      initial: calm\n      states:\n        calm:\n          transitions:\n" +
		"            - on: dealt\n              do:\n                - pick: hand\n    table:\n      hand:\n        from: cards\n        rows:\n          - %s\n"
)

// A definition no creature uses, and a bundle nothing uses, are judged where
// they are written.
func TestAnUnusedStatedDefinitionAndAnUnusedStatedBundleAreJudgedToo(t *testing.T) {
	var calls int
	load := func(edit func(string) string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edit)), SendersFor: cardsFor(&calls, nil)})
		return err
	}
	withDefinition := func(row string) func(string) string {
		return func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "behaviorDefinitions:\n"+fmt.Sprintf(unusedDefinition, row), 1)
		}
	}
	withBundle := func(row string) func(string) string {
		return func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "bundles:\n  spare:\n    from: cards\n    rows:\n      - "+row+"\nbehaviorDefinitions:\n", 1)
		}
	}
	require.NoError(t, load(withDefinition("{ card: 4 }")), "positive first: an unused definition with a good row")
	err := load(withDefinition("{ card: 99, bogus: 1 }"))
	require.Error(t, err, "the same mistake that a world list is refused for")
	require.Contains(t, err.Error(), "behaviorDefinitions.idle-style")
	require.Contains(t, err.Error(), "the list \"hand\" row 1 is not a word of cards")

	require.NoError(t, load(withBundle("{ card: 4 }")), "positive first: an unused bundle with a good row")
	err = load(withBundle("{ card: 99 }"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "bundles.spare")
	require.Contains(t, err.Error(), "is not a word of cards")
}

// from: is refused by where a sender's list is written, in each form that holds
// the world's lists: a root `tables:`, a faction's `on:` and a binding's `on:`.
func TestFromIsRefusedInEveryFormThatHoldsTheWorldsLists(t *testing.T) {
	var calls int
	stated := func(indent string) string {
		return indent + "time:\n" + indent + "  from: cards\n" + indent + "  rows:\n" + indent + "    - { card: 3 }\n"
	}
	cases := map[string]func(string) string{
		"a faction's on": func(s string) string {
			return strings.Replace(s, "factions:\n  - id: watch\n", "factions:\n  - id: watch\n    on:\n"+stated("      "), 1)
		},
		"a binding's on": func(s string) string {
			return strings.Replace(s, "      g:\n        faction: watch\n", "      g:\n        faction: watch\n        on:\n"+stated("          "), 1)
		},
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			source := statedSite(t, edit)
			require.NotEqual(t, statedSite(t), source, "the fixture still has the line this scene edits")
			_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: cardsFor(&calls, nil)})
			require.Error(t, err)
			require.Contains(t, err.Error(), "this form holds the world's lists, keyed by the world's own triggers")
			require.Contains(t, err.Error(), "written in a behavior definition's `table:`")
		})
	}
}

// One mistake, one refusal: a row that does not read is told once, not again on
// the step that picks its list.
func TestABadRowIsRefusedOnceNotAgainOnTheStepThatPicksIt(t *testing.T) {
	var calls int
	load := func(row string) error {
		source := statedSite(t, func(s string) string {
			return strings.Replace(s, "          - { card: 7 }\n", "          - "+row+"\n", 1)
		})
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: cardsFor(&calls, nil)})
		return err
	}
	require.NoError(t, load("{ card: 7 }"), "positive first")
	err := load("{ card: 3, weight: nope }")
	require.Error(t, err)
	require.Contains(t, err.Error(), "cannot unmarshal")
	require.NotContains(t, err.Error(), "selection is only authorized", "the step is not refused for the row's mistake")
	var verr *dungeonspec.ValidationError
	require.ErrorAs(t, err, &verr)
	require.Len(t, verr.Errors, 1)
}
