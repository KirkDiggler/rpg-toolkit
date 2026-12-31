// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// decided is a dice roller whose faces are decided, never rolled: a pair of
// d20s comes back as first and second, a single d20 as single.
type decided struct{ first, second, single int }

func (d decided) Roll(_ context.Context, _ int) (int, error) { return d.single, nil }
func (d decided) RollN(_ context.Context, count, _ int) ([]int, error) {
	if count != 2 {
		return nil, context.Canceled
	}
	return []int{d.first, d.second}, nil
}

var _ dice.Roller = decided{}

// A READER IS ONE FUNCTION: each returns the d20 trace of one roll made through
// the module's own door, with a status held by B and nobody else. An absence is
// asserted with the SAME reader that, in the same test, first returned the
// rule.

// 9. REFUSALS, each with its sentence.
func (s *statusSuite) TestDisadvantageRefusals() {
	doc := func(changes string) string {
		return `{"name":"Cursed","changes":[` + changes + `],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	}
	for name, tc := range map[string]struct{ changes, want string }{
		"a value that is not one of the four": {`{"disadvantage":"sneezes"}`, `changes[0].disadvantage: "sneezes" is not one of`},
		"a when word the value does not take": {`{"disadvantage":"checks","when":{"attack":"melee"}}`, "changes[0].when.attack: disadvantage cannot be narrowed by attack; it can use ability"},
		"advantage then disadvantage, same":   {`{"advantage":"checks"},{"disadvantage":"checks"}`, "changes[1]: disadvantage: checks cancels advantage: checks at changes[0], which has the same value and the same when: the roll is made with one d20 and neither does anything; remove one of the two entries"},
		"disadvantage then advantage, same":   {`{"disadvantage":"saves","when":{"ability":"strength"}},{"advantage":"saves","when":{"ability":"strength"}}`, "changes[1]: advantage: saves cancels disadvantage: saves at changes[0], which has the same value and the same when: the roll is made with one d20 and neither does anything; remove one of the two entries"},
	} {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "cursed", Status: json.RawMessage(doc(tc.changes))})
			s.Require().Error(err)
			s.T().Log(err.Error())
			s.Contains(err.Error(), tc.want)
		})
	}
	// The same pair with a different when compiles, and so do two of one word.
	for name, changes := range map[string]string{
		"different when":       `{"advantage":"checks","when":{"ability":"strength"}},{"disadvantage":"checks","when":{"ability":"dexterity"}}`,
		"one with a when":      `{"advantage":"checks"},{"disadvantage":"checks","when":{"ability":"strength"}}`,
		"different value":      `{"advantage":"checks"},{"disadvantage":"saves"}`,
		"two disadvantages":    `{"disadvantage":"checks"},{"disadvantage":"checks"}`,
		"two advantages today": `{"advantage":"checks"},{"advantage":"checks"}`,
	} {
		s.Run("compiles: "+name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "cursed", Status: json.RawMessage(doc(changes))})
			s.NoError(err)
		})
	}
}

// 10. WHAT A PERSON READS: the say text uses the table's labels, and Words()
// lists the word with its four values and their when words.
func (s *statusSuite) TestDisadvantageIsSaidAndPublished() {
	out, err := s.say("cursed", `{"name":"Cursed","changes":[{"disadvantage":"checks","when":{"ability":"strength"}},{"disadvantage":"attacks"},{"disadvantage":"saves"},{"disadvantage":"attacks against you","when":{"attack":"melee"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)
	s.Require().NoError(err)
	s.Equal("disadvantage on checks, only when the ability is strength", out.Parts[0].Text)
	s.Equal("disadvantage on attacks", out.Parts[1].Text)
	s.Equal("disadvantage on saving throws", out.Parts[2].Text)
	s.Equal("attacks against the holder have disadvantage, only for melee attacks", out.Parts[3].Text)

	var found *status.Word
	words := status.AllWords(&status.WordsInput{}).Words
	for i := range words {
		if words[i].Word == "disadvantage" {
			found = &words[i]
		}
	}
	s.Require().NotNil(found, "the table lists disadvantage")
	s.Equal(status.PlaceChange, found.Place)
	s.Equal("disadvantage on {value}", found.Label)
	var got []string
	for _, v := range found.Values {
		got = append(got, v.Word+" | "+v.Label+" | "+strings.Join(v.When, ","))
	}
	s.Equal([]string{
		"checks | disadvantage on checks | ability",
		"saves | disadvantage on saving throws | ability",
		"attacks | disadvantage on attacks | ability,attack,target_holds",
		"attacks against you | attacks against the holder have disadvantage | ability,attack",
	}, got)
	// The advantage row beside it is as it was.
	for _, w := range words {
		if w.Word == "advantage" {
			s.Equal("advantage on {value}", w.Label)
			s.Require().Len(w.Values, 4)
			s.Equal("attacks against the holder have advantage", w.Values[3].Label)
		}
	}
}
