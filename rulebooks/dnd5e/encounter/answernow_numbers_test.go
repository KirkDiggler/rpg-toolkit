// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// answernow_numbers_test.go is the numbers an asker hands through the table
// door (rpg-project#1569): this ask's only, read by a row's `number`
// condition, said in the record, told to nobody.

import (
	"encoding/json"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func boundOf(n int) *int { return &n }

func potAtLeast(n int) encounter.When {
	return encounter.When{Number: &behavior.NumberWhen{Name: "pot", AtLeast: boundOf(n)}}
}

// bigPot is a table that plays reckless on a pot of 200 or more, and careful
// otherwise.
func bigPot() encounter.Table {
	small := potAtLeast(200)
	return encounter.Table{encounter.AnswerTable: {
		{Weight: 1, Play: "reckless", When: []encounter.When{potAtLeast(200)}},
		{Weight: 1, Play: "careful", When: []encounter.When{{Not: &small}}},
	}}
}

func (s *AnswerTestSuite) askWith(enc *encounter.Encounter, numbers map[string]int) string {
	out, err := enc.AnswerNow(&encounter.AnswerNowInput{
		Creature: goblin, Key: encounter.AnswerTable, Die: rollsFace{face: 1}, Numbers: numbers,
	})
	s.Require().NoError(err)

	return out.Value
}

func (s *AnswerTestSuite) TestAGuardPlaysByTheNumberTheAskerHands() {
	enc := s.asked(bigPot())
	s.Equal("reckless", s.askWith(enc, map[string]int{"pot": 200}), "at the bound")
	s.Equal("reckless", s.askWith(enc, map[string]int{"pot": 500}), "above it")
	s.Equal("careful", s.askWith(enc, map[string]int{"pot": 199}), "below it")
	s.Equal("careful", s.askWith(enc, map[string]int{"stake": 900}), "another number handed, not the pot")
	s.Equal("careful", s.askWith(enc, nil), "no numbers at all")
}

// The numbers are this ask's only: the next ask without them does not see
// them, and the save holds none.
func (s *AnswerTestSuite) TestHandedNumbersAreNeverKept() {
	enc := s.asked(bigPot())
	s.Equal("reckless", s.askWith(enc, map[string]int{"pot": 500}), "positive first: handed, it reads them")
	s.Equal("careful", s.askWith(enc, nil), "the next ask does not")
	raw, err := json.Marshal(enc.ToData().Members)
	s.Require().NoError(err)
	s.NotContains(string(raw), `"pot":500`, "the members' save holds no handed number")
}

func (s *AnswerTestSuite) TestANumberNameMustNotBeBlank() {
	enc := s.asked(bigPot())
	_, err := enc.AnswerNow(&encounter.AnswerNowInput{
		Creature: goblin, Key: encounter.AnswerTable, Die: rollsFace{face: 1}, Numbers: map[string]int{"": 1},
	})
	s.Require().ErrorIs(err, encounter.ErrBadAnswer)
	s.Contains(err.Error(), "a handed number has no name")
}

// Weighted rows under a number condition still roll among the eligible ones
// with the caller's die: the same facts and numbers, two faces, two picks.
func (s *AnswerTestSuite) TestWeightedRowsUnderANumberRollWithTheCallersDie() {
	enc := s.asked(encounter.Table{encounter.AnswerTable: {
		{Weight: 1, Play: "reckless", When: []encounter.When{potAtLeast(200)}},
		{Weight: 1, Play: "best-two", When: []encounter.When{potAtLeast(200)}},
		{Weight: 5, Play: "careful", When: []encounter.When{{Number: &behavior.NumberWhen{Name: "pot", AtMost: boundOf(10)}}}},
	}})
	ask := func(face int, numbers map[string]int) string {
		out, err := enc.AnswerNow(&encounter.AnswerNowInput{
			Creature: goblin, Key: encounter.AnswerTable, Die: rollsFace{face: face}, Numbers: numbers,
		})
		s.Require().NoError(err)
		return out.Value
	}
	big := map[string]int{"pot": 500}
	s.Equal("reckless", ask(50, big), "a low face: the first eligible row")
	s.Equal("best-two", ask(150, big), "a high face, the same pot: the second")
}

// The `answered` beat says which numbers were handed, sorted by name, and is
// told to nobody. A pick with none says nothing of them.
func (s *AnswerTestSuite) TestTheAnsweredBeatSaysTheNumbersHandedAndIsToldToNobody() {
	enc := s.asked(bigPot())
	s.askWith(enc, nil)
	var plain map[string]any
	for _, beat := range s.recordedAnswers(enc) {
		plain = beat
	}
	s.NotContains(plain, "numbers", "a pick with no numbers writes no key")

	aliceBefore := s.allBeats(enc, alice)
	s.askWith(enc, map[string]int{"stake": 7, "pot": 500})
	recorded := s.recordedAnswers(enc)
	s.Require().Len(recorded, 2)
	s.Equal([]any{
		map[string]any{"name": "pot", "value": float64(500)},
		map[string]any{"name": "stake", "value": float64(7)},
	}, recorded[1]["numbers"], "sorted by name")
	s.Equal(len(aliceBefore), len(s.allBeats(enc, alice)), "told to nobody: alice's story did not grow")
}

// recordedAnswers is every table-key `answered` beat in the record, oldest
// first, each with an empty audience (asserted).
func (s *AnswerTestSuite) recordedAnswers(enc *encounter.Encounter) []map[string]any {
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	var out []map[string]any
	for _, entry := range read.Entries {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == encounter.BeatAnswered && beat["key"] == "table" {
			s.Empty(entry.Audience, "told to no one")
			out = append(out, beat)
		}
	}

	return out
}

func (s *AnswerTestSuite) TestANumberRowSavedAndLoadedStillPicksByTheNumber() {
	enc := s.asked(bigPot())
	s.Equal("reckless", s.askWith(enc, map[string]int{"pot": 300}), "precondition")
	loaded := s.reload(enc)
	s.Equal("reckless", s.askWith(loaded, map[string]int{"pot": 300}), "loaded, a big pot")
	s.Equal("careful", s.askWith(loaded, map[string]int{"pot": 100}), "loaded, a small pot: the row is still a number row")
}

// The `answered` beat's numbers are sorted by name. Twelve names handed out of
// order, so an unsorted list passing by the luck of map order is negligible.
func (s *AnswerTestSuite) TestTheAnsweredBeatSortsAManyNumbersByName() {
	enc := s.asked(bigPot())
	names := []string{"mid", "zed", "alpha", "kilo", "echo", "tango", "bravo", "victor", "hotel", "papa", "delta", "yankee"}
	handed := map[string]int{"pot": 500}
	want := []any{map[string]any{"name": "pot", "value": float64(500)}}
	for i, name := range names {
		handed[name] = i + 1
	}
	s.askWith(enc, handed)

	sorted := append([]string{"pot"}, names...)
	sort.Strings(sorted)
	want = want[:0]
	for _, name := range sorted {
		want = append(want, map[string]any{"name": name, "value": float64(handed[name])})
	}
	recorded := s.recordedAnswers(enc)
	s.Require().Len(recorded, 1)
	s.Equal(want, recorded[0]["numbers"], "every name, in name order")
}
