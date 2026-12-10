// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// AnswerSuite is the table's answer: the keys an author writes on a row, read,
// written canonically, judged against a game and said in words.
type AnswerSuite struct{ suite.Suite }

func TestAnswerSuite(t *testing.T) { suite.Run(t, new(AnswerSuite)) }

func (s *AnswerSuite) TestDecodeIsCanonical() {
	for name, spellings := range map[string][]string{
		"a keep of faces":        {`{"keep":{"faces":[5,3]}}`, `{ "keep" : { "faces" : [3, 5] } }`},
		"a make then a keep":     {`{"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best":2}}`, `{"keep":{"best":2},"make":{"Palm":{"to":[3],"pick":"highest"}}}`},
		"a watch":                {`{"watch":true}`, "{\n\t\"watch\": true\n}"},
		"a false watch dropped":  {`{"keep":{"best_scores":2},"watch":false}`, `{"keep":{"best_scores":2}}`},
		"best scores":            {`{"keep":{"best_scores":3}}`, `{"keep" :{"best_scores" :3}}`},
		"all three parts of one": {`{"watch":true,"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best":1}}`, `{"keep":{"best":1},"make":{"Palm":{"pick":"highest","to":[3]}},"watch":true}`},
	} {
		s.Run(name, func() {
			first, err := tableplay.DecodeAnswer([]byte(spellings[0]))
			s.Require().NoError(err)
			for _, other := range spellings[1:] {
				again, err := tableplay.DecodeAnswer([]byte(other))
				s.Require().NoError(err)
				s.Equal(string(first), string(again), "two spellings, one answer, identical bytes")
			}
			twice, err := tableplay.DecodeAnswer(first)
			s.Require().NoError(err)
			s.Equal(string(first), string(twice), "decoding canonical bytes changes nothing")
		})
	}
	canon, err := tableplay.DecodeAnswer([]byte(`{"watch":true,"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"faces":[5,3]}}`))
	s.Require().NoError(err)
	s.Equal(`{"keep":{"faces":[3,5]},"make":{"Palm":{"pick":"highest","to":[3]}},"watch":true}`, string(canon), "fixed key order, keep faces ascending")
	canon, err = tableplay.DecodeAnswer([]byte(`{"keep":{"best_scores":2}}`))
	s.Require().NoError(err)
	s.Equal(`{"keep":{"best_scores":2}}`, string(canon))
}

func (s *AnswerSuite) TestDecodeRefusesEachFaultByItsReason() {
	_, err := tableplay.DecodeAnswer([]byte(`{"keep":{"best":2}}`))
	s.Require().NoError(err, "positive first: a good answer decodes")
	for _, tc := range []struct{ name, raw, says string }{
		{"not JSON", `{`, "not one valid JSON value"},
		{"a repeated key", `{"keep":{"best":1},"keep":{"best":2}}`, "not one valid JSON value"},
		{"more than one value", `{"watch":true} {"watch":true}`, "not one valid JSON value"},
		{"says nothing", `{}`, "it says nothing: write `keep`, `make` or `watch`"},
		{"a false watch alone", `{"watch":false}`, "it says nothing"},
		{"an unknown key", `{"flee":true}`, "write `keep`, `make` and `watch` and nothing else"},
		{"a keep naming no rule", `{"keep":{}}`, "`keep` names 0 rules"},
		{"a keep naming two", `{"keep":{"best":1,"best_scores":1}}`, "`keep` names 2 rules"},
		{"a count below one", `{"keep":{"best":0}}`, "`best` counts dice: 0 is below 1"},
		{"a negative score count", `{"keep":{"best_scores":-1}}`, "`best_scores` counts scores: -1 is below 1"},
		{"no faces", `{"keep":{"faces":[]}}`, "names no face"},
		{"a face twice", `{"keep":{"faces":[3,3]}}`, "lists a face twice"},
		{"the old turn key, by name", `{"turn":"best"}`, "`turn: best` is not a key any more"},
	} {
		s.Run(tc.name, func() {
			out, err := tableplay.DecodeAnswer([]byte(tc.raw))
			s.Require().ErrorIs(err, tableplay.ErrBadAnswer)
			s.Contains(err.Error(), tc.says)
			s.Nil(out)
		})
	}
}

func (s *AnswerSuite) TestCheckAnswerJudgesAgainstTheGame() {
	game := tableplay.WrittenDice(ladysFavor, ladysSlots, 0, tableplay.PalmSpec{Name: "Palm"})
	s.Require().NoError(tableplay.CheckAnswer(game, json.RawMessage(`{"keep":{"faces":[6]},"make":{"Palm":{"pick":"highest","to":[3]}}}`)), "positive first")
	for _, tc := range []struct{ raw, says string }{
		{`{"keep":{"faces":[7]}}`, "face 7 is not a face of the die: they are 1 to 6"},
		{`{"keep":{"faces":[0]}}`, "face 0 is not a face of the die"},
		{`{"keep":{"best":6}}`, "the best 6 dice, and the game has 5"},
		{`{"keep":{"best_scores":7}}`, "the best 7 scores, and the die has 6 faces"},
		{`{`, "not one valid JSON value"},
	} {
		err := tableplay.CheckAnswer(game, json.RawMessage(tc.raw))
		s.Require().ErrorIs(err, tableplay.ErrBadAnswer, tc.raw)
		s.Contains(err.Error(), tc.says)
	}
	game = tableplay.WrittenDice(ladysFavor, ladysSlots, 0)
	err := tableplay.CheckAnswer(game, json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`))
	s.Require().ErrorIs(err, tableplay.ErrBadAnswer)
	s.Contains(err.Error(), `game "ladys-favor" has no such face-turning move`)
	s.Require().NoError(tableplay.CheckAnswer(game, json.RawMessage(`{"keep":{"best":1}}`)), "a keep needs no cheat")
}

func (s *AnswerSuite) TestEveryAnswerFormHasWordsFullAndFolded() {
	for _, tc := range []struct{ raw, full, folded string }{
		{`{"keep":{"best":1}}`, "keeps the best die showing and rolls the rest again", "keeps the best die"},
		{`{"keep":{"best":2}}`, "keeps the best 2 dice showing and rolls the rest again", "keeps the best 2 dice"},
		{`{"keep":{"best_scores":1}}`, "keeps every die at the best 1 score a die can score, or the best die when none is", "keeps the best 1 score"},
		{`{"keep":{"best_scores":2}}`, "keeps every die at the best 2 scores a die can score, or the best die when none is", "keeps the best 2 scores"},
		{`{"keep":{"faces":[3]}}`, "keeps every die showing 3 and rolls the rest again", "keeps every die showing 3"},
		{`{"keep":{"faces":[1,3,5]}}`, "keeps every die showing 1, 3 or 5 and rolls the rest again", "keeps every die showing 1, 3 or 5"},
		{`{"make":{"Palm":{"pick":"highest","to":[3]}}}`, "makes Palm on his highest die, to 3", "makes Palm"},
		{`{"watch":true}`, "watches the hand", "watches the hand"},
		{`{"watch":true,"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best":1}}`,
			"watches the hand, then makes Palm on his highest die, to 3, then keeps the best die showing and rolls the rest again",
			"watches the hand, then makes Palm, then keeps the best die"},
	} {
		full, folded, err := tableplay.AnswerWords(json.RawMessage(tc.raw))
		s.Require().NoError(err, tc.raw)
		s.Equal(tc.full, full, tc.raw)
		s.Equal(tc.folded, folded, tc.raw)
		for _, clause := range []string{full, folded} {
			s.NotEmpty(clause)
			s.False(unicode.IsUpper([]rune(clause)[0]), "a clause that follows the creature starts lower-case: %q", clause)
			s.False(strings.HasSuffix(clause, "."), "the reader adds the stop: %q", clause)
			s.Equal(strings.TrimSpace(clause), clause)
		}
	}
	_, _, err := tableplay.AnswerWords(json.RawMessage(`{}`))
	s.Require().ErrorIs(err, tableplay.ErrBadAnswer)
}

func (s *AnswerSuite) TestAnswerOpenClosesAMakeWithNoneLeft() {
	make := json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)
	s.True(tableplay.AnswerOpen(make, map[string]int{"Palm-uses": 1}), "positive first")
	s.False(tableplay.AnswerOpen(make, map[string]int{"Palm-uses": 0}))
	s.True(tableplay.AnswerOpen(make, nil), "a move whose uses are not handed is not limited")
	s.True(tableplay.AnswerOpen(json.RawMessage(`{"keep":{"best":1}}`), map[string]int{"Palm-uses": 0}))
	s.True(tableplay.AnswerOpen(json.RawMessage(`{"watch":true}`), nil))
	s.False(tableplay.AnswerOpen(json.RawMessage(`nope`), map[string]int{"Palm-uses": 3}), "unreadable is closed")
	s.False(tableplay.AnswerOpen(json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best":1}}`), map[string]int{"Palm-uses": 0}),
		"a make with none left closes its whole answer")
}

func (s *AnswerSuite) TestTheMomentsAndTheirWords() {
	var words []string
	for _, m := range tableplay.Moments() {
		words = append(words, m.Word)
		s.NotEmpty(m.Full)
		s.NotEmpty(m.Folded)
	}
	s.Equal([]string{"caught", "dealing", "dealt", "rolled", "sat", "turn"}, words)
	names := map[string]tableplay.MomentWord{}
	for _, m := range tableplay.Moments() {
		names[m.Word] = m
	}
	s.True(names["caught"].Names)
	s.True(names["sat"].Names)
	s.False(names["dealt"].Names)
	s.True(names["dealt"].Asks)
	s.True(names["rolled"].Asks)
	s.False(names["caught"].Asks)
	s.False(names["sat"].Asks)
}
