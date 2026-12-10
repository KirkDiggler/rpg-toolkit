// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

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
	old := 0
	for _, sitting := range sittings {
		// A TABLE SAVED BEFORE THE TABLE CHANGED has no game the table can play, and is
		// refused by name where it is read or moved at (per table): it must not stop the
		// run's other tables from loading, so it hands no words.
		if fromBeforeTheChange(sitting) {
			old++

			continue
		}
		members := make([]string, 0, len(sitting.Settings.Seats))
		for _, seat := range sitting.Settings.Seats {
			members = append(members, seat.Member)
		}
		words = append(words, tableplay.WordsTable{ID: sitting.Settings.ID, Game: sitting.Settings.Game, Members: members})
	}

	if len(words) == 0 && old > 0 {
		// every table is old: the run still loads, and the lists that state the table
		// are judged by no table's words (a vocabulary sender judges nothing)
		return []encounter.Sender{vocabularySender{}}, nil
	}

	return sendersOfWords(words)
}

func sendersOfWords(tables []tableplay.WordsTable) ([]encounter.Sender, error) {
	if len(tables) == 0 {
		return nil, nil
	}
	words, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: tables, Host: readHost()})
	if err != nil {
		return nil, fmt.Errorf("%w: the table's words: %v", ErrInvalidWorld, err)
	}

	return []encounter.Sender{tableSender{words: words, tables: slices.Clone(tables)}}, nil
}

// tableSender is [encounter.Sender] over tableplay's words. It keeps the tables it
// was built from, so it can say, for one creature, what his game does with a moment.
type tableSender struct {
	words  *tableplay.Words
	tables []tableplay.WordsTable
}

var (
	_ encounter.Sender        = tableSender{}
	_ encounter.MomentPickers = tableSender{}
)

// gamesOf is the games a creature sits at, and whether he sits at any: a creature
// seated nowhere is judged against every game the site has.
func (s tableSender) gamesOf(creature encounter.MemberID) (games []tableplay.Game, seated bool) {
	for _, t := range s.tables {
		if slices.Contains(t.Members, string(creature)) {
			games = append(games, t.Game)
		}
	}
	if len(games) > 0 {
		return games, true
	}
	for _, t := range s.tables {
		games = append(games, t.Game)
	}

	return games, false
}

// MomentPicks is the encounter's [encounter.MomentPickers] hook: whether a moment of the
// table picks for this creature, from the game he sits at. `table-turn` asks at a game
// with no pieces and `dealt` and `rolled` at a game of pieces ([tableplay.Moment.AsksAt]);
// a creature seated at several games must be asked at each of them, and one seated
// nowhere at some game of the site. A creature seated at BOTH kinds of table cannot
// occur (a site refuses a creature seated twice), so the branch that would meet it, a
// creature asked at some games and not others, is unreachable: it is here so the answer
// is never wrong, not as a rule about who may sit where. A moment the table never asks is
// not this hook's: it may only narrow what the word allows.
func (s tableSender) MomentPicks(moment string, creature encounter.MemberID) (picks bool, why string) {
	m := tableplay.Moment(moment)
	if moment == turnMoment {
		m = tableplay.MomentTurn
	}
	games, seated := s.gamesOf(creature)
	if len(games) == 0 {
		return true, ""
	}
	asked := 0
	for _, g := range games {
		if m.AsksAt(g) {
			asked++
		}
	}
	if (seated && asked == len(games)) || (!seated && asked > 0) {
		return true, ""
	}
	if tableplay.MomentTurn.AsksAt(games[0]) {
		return false, "a game with no pieces is never told `" + string(m) + "`: a creature at one picks on `" + turnMoment + "`"
	}

	return false, "a game of pieces tells the turn without asking: a creature at one picks on `dealt` and `rolled`"
}

func (tableSender) Name() encounter.SenderName { return TableSender }

// Moments are the table's moments. A moment that asks may pick: `dealt` and `rolled`
// at a game of pieces, `table-turn` at a game with no pieces (the word says it may; the
// sender's [encounter.MomentPickers] hook, [tableSender.MomentPicks], says per creature
// whether it does, from the game he sits at). Every one declares that his step stands
// when no row is open, because his state follows what he was told (D/G2): the table reads
// "no answer" and plays its default (a record-only step says so).
func (s tableSender) Moments() []encounter.BeatWord { return tableMoments() }

// tableMoments is the table's moments as the encounter names them. They depend
// on no game, so the real sender and the vocabulary sender share this one place,
// the `turn` to `table-turn` rename included. The words say a moment MAY pick; which
// game it picks at is [tableSender.MomentPicks], asked per creature when a site loads.
func tableMoments() []encounter.BeatWord {
	words := tableplay.Moments()
	out := make([]encounter.BeatWord, 0, len(words))
	for _, m := range words {
		bw := encounter.BeatWord{
			Word: momentWord(tableplay.Moment(m.Word)), Written: encounter.Written{In: encounter.WrittenInOn},
			// the word picks where the table may ask at all: `turn` asks only at a game with no
			// pieces, which MomentPicks (the hook) says per creature
			Picks: m.Asks || tableplay.Moment(m.Word) == tableplay.MomentTurn, Names: m.Names, StepStands: true,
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

// RetiredNumber is the encounter's [encounter.RetiredNumbers] hook: a row that asks a
// number the table no longer hands is told what to write, not only that it is not handed.
func (tableSender) RetiredNumber(name string) string { return retiredNumberWords(name) }

// retiredNumberWords is what to write instead of a retired number, "" for a name that
// was never retired. `turns_left` was a number only a cheat had; every score is handed
// by its own name now.
func retiredNumberWords(name string) string {
	instead, ok := tableplay.RetiredNumber(name)
	if !ok {
		return ""
	}

	return "write `<move>-uses`: " + instead
}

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
	// A WATCH is the cup's: a game with no pieces has none, so a row that watches is
	// refused for a creature who sits only at such games, never accepted to be skipped.
	var asked struct {
		Watch bool `json:"watch"`
	}
	if err := json.Unmarshal(in.Row.Host, &asked); err == nil && asked.Watch {
		games, _ := s.gamesOf(in.Creature)
		if len(games) > 0 && !slices.ContainsFunc(games, func(g tableplay.Game) bool { return tableplay.MomentRolled.AsksAt(g) }) {
			where := string(in.Creature) + " sits only at games with no pieces"
			if in.Creature == "" {
				where = "every game at this site has no pieces"
			}

			return fmt.Errorf("answer %q entry %d: %s, and a game with no pieces has no watch: %w",
				in.Key, in.Index, where, encounter.ErrBadAnswer)
		}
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

// VocabularySenders is the table as a sender for SERVING WORDS ONLY: the studio
// is handed the machine's words with no site in hand, and the table's moments
// depend on no game. The one sender it returns carries the table's name, its
// moments (with Picks, Names and StepStands as the real sender declares them) and
// the site-independent numbers; it judges nothing. Its Decode, CheckRow and Words
// refuse by reason, so a host that passes it to [dungeonspec.LoadWith] by mistake
// gets every list that states the table refused, never accepted unchecked.
//
// [SendersFor] is the one for a site, and returns no sender at all for a site
// with no game table: a `from: table` list must not load where there is no table.
func VocabularySenders() ([]encounter.Sender, error) {
	return []encounter.Sender{vocabularySender{}}, nil
}

// errVocabularySender is what a vocabulary sender says when asked to judge a row.
var errVocabularySender = errors.New("a vocabulary sender does not judge rows: it only names the table's moments and numbers")

type vocabularySender struct{}

var _ encounter.Sender = vocabularySender{}

func (vocabularySender) Name() encounter.SenderName { return TableSender }

func (vocabularySender) Moments() []encounter.BeatWord { return tableMoments() }

// Notices are the names that do not depend on the die: the faces of a game's
// die are a site's.
func (vocabularySender) Notices() []string { return tableplay.HandedNumbers() }

func (vocabularySender) RetiredNumber(name string) string { return retiredNumberWords(name) }

func (vocabularySender) Decode([]byte) (json.RawMessage, error) {
	return nil, fmt.Errorf("%w: %w", encounter.ErrBadAnswer, errVocabularySender)
}

func (vocabularySender) CheckRow(*encounter.CheckRowInput) error {
	return fmt.Errorf("%w: %w", encounter.ErrBadAnswer, errVocabularySender)
}

func (vocabularySender) Open(*behavior.Answer, behavior.Facts) bool { return false }

func (vocabularySender) Kind(*behavior.Answer) string { return "" }

func (vocabularySender) Words(*encounter.RowWordsInput) (*encounter.RowWords, error) {
	return nil, fmt.Errorf("%w: %w", encounter.ErrBadAnswer, errVocabularySender)
}
