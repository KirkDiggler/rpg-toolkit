// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
)

// words.go is THE TABLE'S WORDS, BUILT FROM THE TABLES IT REFEREES.
//
// A host that registers the table as a sender cannot hand over one fixed list:
// the per-face numbers (`showing.<face>`) depend on the die, and whether an
// answer is possible depends on which die. So the sender is built from plain
// data, each table's game and the members seated at it, and answers from them.
//
// TWO LEVELS OF LEGALITY, kept apart:
//
//  1. [Words.CheckRow] with no creature, or one seated at no table: what a row
//     alone can say. The shape, and that a face or a count is possible on SOME
//     game the site has. A face no die on the site has is refused.
//  2. [Words.CheckRow] with a creature seated at a table: what is legal on the
//     game he is seated at, and at every table he is seated at. A `faces: [7]`
//     row on a guard seated at a six-sided game is refused here, by a sentence
//     naming the die, never accepted at seating to fail at play.
//
// [CheckAnswer] is the same judgement for one game, for a host that already
// knows the seat's game.

// WordsTable is one table the site has, as plain data: its id, its game, and
// the members seated at it.
type WordsTable struct {
	// ID is the table's id ([Settings.ID]).
	ID string
	// Game is the game the table referees.
	Game Game
	// Members are the members seated at it.
	Members []string
}

// NewWordsInput is the tables the table's words are built from.
type NewWordsInput struct {
	Tables []WordsTable

	// Host is required: it must answer every kind each table's game and the
	// table's own rules name, and a game that names one it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// Words is the table as a sender: its moments, notices, decode, row check,
// openness, mood kind and words, for the tables it was built from.
type Words struct {
	tables []WordsTable
	seated map[string][]int // member -> indexes into tables
	// notices are every number name the tables may hand, worked out once where the
	// words are built (the encounter asks at every landing). Never saved.
	notices []string
}

// NewWords builds the words from the tables a site has. It returns
// [ErrNilInput] for a nil input or no table, and [ErrBadSettings] for a table
// with no id, a repeated id, or a game whose rules cannot be played.
func NewWords(in *NewWordsInput) (*Words, error) {
	if in == nil || len(in.Tables) == 0 || in.Host == nil {
		return nil, fmt.Errorf("%w: NewWords", ErrNilInput)
	}
	w := &Words{seated: map[string][]int{}}
	ids := map[string]bool{}
	for i, t := range in.Tables {
		switch {
		case t.ID == "":
			return nil, fmt.Errorf("%w: table %d has no id", ErrBadSettings, i)
		case ids[t.ID]:
			return nil, fmt.Errorf("%w: table %q is listed twice", ErrBadSettings, t.ID)
		}
		ids[t.ID] = true
		rules, err := rulesOf(Settings{Game: t.Game})
		if err != nil {
			return nil, fmt.Errorf("%w: table %q: %w", ErrBadSettings, t.ID, err)
		}
		if err := checkKinds(Settings{Game: t.Game}, rules, in.Host); err != nil {
			return nil, fmt.Errorf("table %q: %w", t.ID, err)
		}
		t.Game = cloneGame(t.Game)
		t.Members = slices.Clone(t.Members)
		w.tables = append(w.tables, t)
		for _, m := range t.Members {
			w.seated[m] = append(w.seated[m], len(w.tables)-1)
		}
	}

	w.notices = noticesOf(w.tables)

	return w, nil
}

// noticesOf is the union of what each table's game hands, sorted and compact.
func noticesOf(tables []WordsTable) []string {
	var out []string
	for _, t := range tables {
		out = append(out, NoticesFor(t.Game)...)
	}
	sort.Strings(out)

	return slices.Compact(out)
}

// Moments is every moment the table tells.
func (w *Words) Moments() []MomentWord { return Moments() }

// Notices is every number name the table may hand, exactly: the union of what
// each table's game hands ([NoticesFor]), sorted. A telling hands only the names
// of its seat's own game.
func (w *Words) Notices() []string { return slices.Clone(w.notices) }

// Retired says what to write instead of a number name a row may not use any
// more ([RetiredNumber]).
func (w *Words) Retired(name string) (instead string, ok bool) { return RetiredNumber(name) }

// Decode reads the keys an author wrote on a row and writes the answer
// canonically ([DecodeAnswer]).
func (w *Words) Decode(raw []byte) (json.RawMessage, error) { return DecodeAnswer(raw) }

// CheckRow judges an answer, at level 1 for a creature that is "" or seated at
// no table, at level 2 for one seated at a table. See the file's comment.
func (w *Words) CheckRow(raw json.RawMessage, creature string) error {
	if _, err := readAnswer(raw); err != nil {
		return err
	}
	seats := w.seated[creature]
	if creature == "" || len(seats) == 0 {
		var first error
		for _, t := range w.tables {
			err := CheckAnswer(t.Game, raw)
			if err == nil {
				return nil
			}
			if first == nil {
				first = err
			}
		}

		return fmt.Errorf("no game at this site can carry it: %w", first)
	}
	for _, i := range seats {
		if err := CheckAnswer(w.tables[i].Game, raw); err != nil {
			return fmt.Errorf("at the table %q, where %s sits: %w", w.tables[i].ID, creature, err)
		}
	}

	return nil
}

// Open says whether an answer is open from the answer and the numbers handed
// ([AnswerOpen]).
func (w *Words) Open(raw json.RawMessage, numbers map[string]int) bool {
	return AnswerOpen(raw, numbers)
}

// Kind is the mood an answer loads under. A way of playing a game is no
// disposition toward attacking, closing, running or standing still, so the
// table names none: every answer loads at the default.
func (w *Words) Kind(json.RawMessage) string { return "" }

// Words says an answer as a clause that follows the creature ([AnswerWords]).
func (w *Words) Words(raw json.RawMessage) (full, folded string, err error) {
	return AnswerWords(raw)
}
