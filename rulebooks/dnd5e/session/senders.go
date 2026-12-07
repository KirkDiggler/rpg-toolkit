// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// senders.go is the table as a SENDER the encounter knows (rpg-project#1583,
// S6c). The encounter defines [encounter.Sender] and knows no dice; tableplay
// knows dice and no machine. This adapter is the one place that knows both, so
// the encounter never imports a game and tableplay never imports a machine.

// TableSender is the name a list states to answer to the table (`from: table`).
const TableSender encounter.SenderName = "table"

// turnMoment is the word a site writes for the table's "the turn passes to
// him" moment. tableplay calls it `turn`, which is also the world's own moment
// (a creature's turn in a fight), so the table's is declared under its own word
// and mapped back at the door.
const turnMoment = "table-turn"

// SendersFor builds the senders a site's lists may state from the game tables
// it compiled, for [dungeonspec.LoadWith] and for launch. A site with no
// table has no sender but the world's.
func SendersFor(tables []dungeonspec.CompiledGameTable) ([]encounter.Sender, error) {
	words := make([]tableplay.WordsTable, 0, len(tables))
	for _, table := range tables {
		game, err := gameOf(table)
		if err != nil {
			return nil, err
		}
		members := make([]string, 0, len(table.Seats))
		for _, seat := range table.Seats {
			members = append(members, seat.Member)
		}
		words = append(words, tableplay.WordsTable{ID: table.ID, Game: game, Members: members})
	}

	return sendersOfWords(words)
}

// sendersOfSittings builds the same senders from the sittings a run holds, for
// a restore: a stored run has its sittings, not the compiled site. The words
// are the same as launch's because the games are the same.
func sendersOfSittings(sittings []tableplay.SittingData) ([]encounter.Sender, error) {
	words := make([]tableplay.WordsTable, 0, len(sittings))
	for _, sitting := range sittings {
		members := make([]string, 0, len(sitting.Settings.Seats))
		for _, seat := range sitting.Settings.Seats {
			members = append(members, seat.Member)
		}
		words = append(words, tableplay.WordsTable{ID: sitting.Settings.ID, Game: sitting.Settings.Game, Members: members})
	}

	return sendersOfWords(words)
}

func sendersOfWords(tables []tableplay.WordsTable) ([]encounter.Sender, error) {
	if len(tables) == 0 {
		return nil, nil
	}
	words, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: tables})
	if err != nil {
		return nil, fmt.Errorf("%w: the table's words: %v", ErrInvalidWorld, err)
	}

	return []encounter.Sender{tableSender{words: words}}, nil
}

// tableSender is [encounter.Sender] over tableplay's words.
type tableSender struct{ words *tableplay.Words }

var _ encounter.Sender = tableSender{}

func (tableSender) Name() encounter.SenderName { return TableSender }

// Moments are the table's moments. A moment that asks may pick; every one
// declares that his step stands when no row is open, because his state follows
// what he was told (D/G2): the table reads "no answer" and plays its default.
func (s tableSender) Moments() []encounter.BeatWord {
	out := make([]encounter.BeatWord, 0, len(s.words.Moments()))
	for _, m := range s.words.Moments() {
		word := m.Word
		if tableplay.Moment(word) == tableplay.MomentTurn {
			word = turnMoment
		}
		bw := encounter.BeatWord{
			Word: word, Written: encounter.Written{In: encounter.WrittenInOn},
			Picks: m.Asks, Names: m.Names, StepStands: true,
			Label: m.Folded, Short: "when " + m.Folded, Long: "when {who} " + m.Full,
		}
		switch tableplay.Moment(m.Word) {
		case tableplay.MomentCaught:
			bw.About = "the one who turned a die"
		case tableplay.MomentSat:
			bw.About = "the one who sat down"
		}
		out = append(out, bw)
	}

	return out
}

func (s tableSender) Notices() []string { return s.words.Notices() }

func (s tableSender) Decode(raw []byte) (json.RawMessage, error) {
	out, err := s.words.Decode(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", encounter.ErrBadAnswer, err)
	}

	return out, nil
}

// CheckRow judges a leaf row's host answer: level 2 against the game he sits
// at when the creature is seated at a table, level 1 otherwise.
func (s tableSender) CheckRow(in *encounter.CheckRowInput) error {
	if len(in.Row.Host) == 0 {
		return fmt.Errorf("answer %q entry %d: a row of the table's lists carries a keep, a turn or a watch: %w",
			in.Key, in.Index, encounter.ErrBadAnswer)
	}
	if err := s.words.CheckRow(in.Row.Host, string(in.Creature)); err != nil {
		return fmt.Errorf("answer %q entry %d: %w: %w", in.Key, in.Index, encounter.ErrBadAnswer, err)
	}

	return nil
}

// Open reads the answer and the numbers the landing handed and nothing else.
func (s tableSender) Open(row *behavior.Answer, facts behavior.Facts) bool {
	return s.words.Open(row.Host, facts.Numbers)
}

func (s tableSender) Kind(row *behavior.Answer) string { return s.words.Kind(row.Host) }

func (s tableSender) Words(in *encounter.RowWordsInput) (*encounter.RowWords, error) {
	full, folded, err := s.words.Words(in.Row.Host)
	if err != nil {
		return nil, err
	}

	return &encounter.RowWords{Full: full, Folded: folded}, nil
}

// momentWord is the moment as the encounter names it.
func momentWord(m tableplay.Moment) string {
	if m == tableplay.MomentTurn {
		return turnMoment
	}

	return string(m)
}
