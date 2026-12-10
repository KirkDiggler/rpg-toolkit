// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The status words built low are held back from sites until they are released
// (rpg-project#1697): a caller that does not say it works below the line gets
// the words, the values and the compiler a site had before this lane's first
// word.

const heldBackSentence = `status: not a status this engine can run: %s: "%s" is built in the rules and not yet released to sites`

// keptOnlyDoc writes the held-back kept_by and no other held-back word.
const (
	keptOnlyDoc     = `{"name":"Kept","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	keptOnlyLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"kept":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"user","maintenance":[{"key":"ends-0","part":"ends-0"},{"key":"empty","part":"empty"}],"name":"Kept"}},"parts":{"change-0":{"kind":"advantage","params":{"on":"saving_throw"}},"empty":{"kind":"until_empty"},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

// cannotLibrary is the library Compile gives the Asleep status that takes away
// one thing and ends at a rest, by exact text.
func cannotLibrary(what string) string {
	return `{"benefit_sets":{"changes":["change-0"]},"definitions":{"asleep":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Asleep"}},"parts":{"change-0":{"kind":"cannot","params":{"what":["` + what + `"]}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
}

// heldBackCases is each of the eleven held-back words and values: a status
// that writes it, where, and what it compiles to below the line.
func (s *statusSuite) heldBackCases() []struct {
	name, id, doc, path, word, library string
	until                              *status.Until
} {
	return []struct {
		name, id, doc, path, word, library string
		until                              *status.Until
	}{
		{"ends_when_given", "cursed", cursedDoc, "maintenance[0].ends_when_given", "ends_when_given", cursedLibrary, nil},
		{"ends_after_given", "drunk", drunkAfterCoffeeOnlyDoc, "maintenance[0].ends_after_given", "ends_after_given", drunkAfterCoffeeOnlyLibrary, nil},
		{"turns_halve_when_given", "drunk", drunkHalvesDoc, "maintenance[1].turns_halve_when_given", "turns_halve_when_given", drunkHalvesLibrary, &status.Until{Turns: turns(8)}},
		{"ends_on hurt", "dazed", dazedDoc, "maintenance[1].ends_on", "hurt", dazedLibrary, nil},
		{"cannot act", "asleep", s.cannotDoc(`["act"]`), "changes[0].cannot[0]", "act", cannotLibrary("act"), nil},
		{"cannot notice", "asleep", s.cannotDoc(`["notice"]`), "changes[0].cannot[0]", "notice", cannotLibrary("notice"), nil},
		{"cannot speak", "asleep", s.cannotDoc(`["speak"]`), "changes[0].cannot[0]", "speak", cannotLibrary("speak"), nil},
		{"kept_by", "kept", keptOnlyDoc, "kept_by", "kept_by", keptOnlyLibrary, nil},
		{"concentration", "focus", focusDoc, "maintenance[0].concentration", "concentration", focusLibrary, nil},
		{"one_at_a_time", "kathys-song", songDoc, "maintenance[0].one_at_a_time", "one_at_a_time", songLibrary, nil},
		{"save_when", "fear", fearDoc, "maintenance[0].save_when", "save_when", fearLibrary, nil},
	}
}

// 1. EACH HELD-BACK WORD, WRITTEN BELOW THE LINE, IS WHAT IT WAS; WRITTEN ABOVE
// IT, IT IS REFUSED BY ITS SENTENCE.
func (s *statusSuite) TestEachHeldBackWordIsRefusedByDefaultAndCompilesBelowTheLine() {
	for _, tc := range s.heldBackCases() {
		s.Run(tc.name, func() {
			below, err := status.Compile(&status.CompileInput{ID: tc.id, Status: json.RawMessage(tc.doc), Until: tc.until, AllowUnreleased: true})
			s.Require().NoError(err, "below the line it compiles")
			s.Equal(tc.library, string(below.Library))

			_, err = status.Compile(&status.CompileInput{ID: tc.id, Status: json.RawMessage(tc.doc), Until: tc.until})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(strings.Replace(strings.Replace(heldBackSentence, "%s", tc.path, 1), "%s", tc.word, 1), err.Error())
		})
	}
}

// Saying a status follows the same line.
func (s *statusSuite) TestSayingAHeldBackWordFollowsTheSameLine() {
	below, err := status.Say(&status.SayInput{ID: "dazed", Status: json.RawMessage(dazedDoc), AllowUnreleased: true})
	s.Require().NoError(err)
	s.Equal("Dazed: disadvantage on attacks. It ends at the next rest, or ends when its holder is hurt. A second giving is ignored.", below.Sentence)

	_, err = status.Say(&status.SayInput{ID: "dazed", Status: json.RawMessage(dazedDoc)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Equal(`status: not a status this engine can run: maintenance[1].ends_on: "hurt" is built in the rules and not yet released to sites`, err.Error())
}

// 2. A STATUS THAT WRITES NO HELD-BACK WORD COMPILES THE SAME EITHER WAY.
func (s *statusSuite) TestAStatusInReleasedWordsCompilesTheSameWithTheFlagSetOrNot() {
	for name, doc := range map[string]string{
		"drunk (rest)": drunkPlainDoc, "dazed without hurt": dazedPlainDoc, "cook": cook, "held (move)": s.cannotDoc(`["move"]`),
		"held fast": heldFastDoc,
	} {
		s.Run(name, func() {
			above, err := status.Compile(&status.CompileInput{ID: "t", Status: json.RawMessage(doc)})
			s.Require().NoError(err)
			below, err := status.Compile(&status.CompileInput{ID: "t", Status: json.RawMessage(doc), AllowUnreleased: true})
			s.Require().NoError(err)
			s.NotEmpty(above.Library, "it compiled to something")
			s.Equal(string(above.Library), string(below.Library))
		})
	}
	// The giver's numbers are fields a caller sets, not words a site writes: not gated.
	out, err := status.Compile(&status.CompileInput{ID: "held-fast", Status: json.RawMessage(heldFastDoc), Until: &status.Until{Turns: turns(3), Save: &status.UntilSave{Ability: "constitution", DC: 13}}})
	s.Require().NoError(err)
	s.Contains(string(out.Library), `"save":{"kind":"end_on_save"`)
}

// 3. WORDS() IS THE TABLE A SITE HAD BEFORE THIS LANE'S FIRST WORD, EXACTLY: the
// words of rulebooks/dnd5e v0.288.0 (the same table v0.286.8 has), as JSON.
func (s *statusSuite) TestWordsIsExactlyTheReleasedTable() {
	raw, err := os.ReadFile("testdata/released_words.json")
	s.Require().NoError(err)
	got, err := json.Marshal(status.Words(&status.WordsInput{}))
	s.Require().NoError(err)
	s.JSONEq(string(raw), string(got))
}

// words listed by place and word, with values under them, for a comparison.
func wordKeys(words []status.Word) (rows, values []string) {
	for _, w := range words {
		rows = append(rows, string(w.Place)+" "+w.Word)
		for _, v := range w.Values {
			values = append(values, string(w.Place)+" "+w.Word+"="+v.Word)
		}
	}
	return rows, values
}

// The whole table holds what Words() has, and exactly the held-back rows and
// values more.
func (s *statusSuite) TestAllWordsHoldsTheReleasedTableAndExactlyTheHeldBackMore() {
	releasedRows, releasedValues := wordKeys(status.Words(&status.WordsInput{}).Words)
	s.Require().NotEmpty(releasedRows)
	allRows, allValues := wordKeys(status.AllWords(&status.WordsInput{}).Words)

	var moreRows, moreValues []string
	for _, r := range allRows {
		if !contains(releasedRows, r) {
			moreRows = append(moreRows, r)
		}
	}
	for _, v := range allValues {
		if !contains(releasedValues, v) {
			moreValues = append(moreValues, v)
		}
	}
	s.ElementsMatch([]string{
		"maintenance rule ends_when_given", "maintenance rule ends_after_given", "ends after given status", "ends after given turns",
		"maintenance rule turns_halve_when_given", "status kept_by", "maintenance rule concentration", "maintenance rule one_at_a_time", "maintenance rule save_when", "change body_does", "change drawn_on",
		"save when on", "save when ability", "save when dc", "save when ends_on",
	}, moreRows)
	s.ElementsMatch([]string{
		"change cannot=act", "change cannot=notice", "change cannot=speak", "maintenance rule ends_on=hurt", "status kept_by=giver", "maintenance rule concentration=strength", "maintenance rule concentration=dexterity", "maintenance rule concentration=constitution", "maintenance rule concentration=intelligence", "maintenance rule concentration=wisdom", "maintenance rule concentration=charisma",
		"save when on=turn ends", "save when on=hurt", "save when ability=strength", "save when ability=dexterity", "save when ability=constitution",
		"save when ability=intelligence", "save when ability=wisdom", "save when ability=charisma", "save when dc=half the damage",
		"save when ends_on=success", "save when ends_on=failure",
	}, moreValues)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// 4. THE LIST OF HELD-BACK WORDS IS PINNED EXACTLY: a release is deleting a line
// of it, and that is one deliberate edit of this test too.
func (s *statusSuite) TestTheHeldBackListIsPinnedExactly() {
	s.Equal([]status.HeldBack{
		{Place: status.PlaceMaintenance, Word: "ends_when_given"},
		{Place: status.PlaceMaintenance, Word: "ends_after_given"},
		{Place: status.PlaceMaintenance, Word: "turns_halve_when_given"},
		{Place: status.PlaceMaintenance, Word: "ends_on", Value: "hurt"},
		{Place: status.PlaceChange, Word: "cannot", Value: "act"},
		{Place: status.PlaceChange, Word: "cannot", Value: "notice"},
		{Place: status.PlaceChange, Word: "cannot", Value: "speak"},
		{Place: status.PlaceStatus, Word: "kept_by"},
		{Place: status.PlaceMaintenance, Word: "concentration"},
		{Place: status.PlaceMaintenance, Word: "one_at_a_time"},
		{Place: status.PlaceMaintenance, Word: "save_when"},
		{Place: status.PlaceChange, Word: "body_does"},
		{Place: status.PlaceChange, Word: "drawn_on"},
	}, status.HeldBackWords())
}

// EVERY WORD AND VALUE OF THE WHOLE TABLE IS ON ONE SIDE ON PURPOSE: released
// (in the released table) or held back (on the list), never both and never
// neither. A word added later without a decision fails here.
func (s *statusSuite) TestEveryWordAndValueIsReleasedOrHeldBackOnPurpose() {
	releasedRows, releasedValues := wordKeys(status.Words(&status.WordsInput{}).Words)
	s.Require().NotEmpty(releasedValues)
	held := status.HeldBackWords()
	heldKeys := map[string]bool{}
	for _, h := range held {
		key := string(h.Place) + " " + h.Word
		if h.Value != "" {
			key += "=" + h.Value
		}
		heldKeys[key] = true
	}
	allRows, allValues := wordKeys(status.AllWords(&status.WordsInput{}).Words)
	// A row whose place is the object a held-back word holds (the words an
	// ends_after_given or a save_when is written with) is held with it.
	for _, row := range allRows {
		isReleased, isHeld := contains(releasedRows, row), heldKeys[row] || strings.HasPrefix(row, "ends after given ") || strings.HasPrefix(row, "save when ")
		s.NotEqual(isReleased, isHeld, "%s must be released or held back, on purpose, and not both", row)
	}
	for _, value := range allValues {
		row := strings.SplitN(value, "=", 2)[0]
		isReleased, isHeld := contains(releasedValues, value), heldKeys[value] || heldKeys[row] || strings.HasPrefix(value, "save when ")
		s.NotEqual(isReleased, isHeld, "%s must be released or held back, on purpose, and not both", value)
	}
}
