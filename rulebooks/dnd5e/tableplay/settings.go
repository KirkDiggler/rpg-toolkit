// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// maxSeats is how many seats a table has: guards and players together.
const maxSeats = 8

// maxResults is how many settled or voided hands a sitting keeps, newest
// first — the lead's placeholder (rpg-project#1458), not an author setting.
const maxResults = 20

// Settings is one authored table, read once when the run launches.
type Settings struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Game  Game           `json:"game"`
	Stake currency.Money `json:"stake"`
	Seats []GuardSeat    `json:"seats"`

	// Sharing is empty, or "own". It decides only whether a spotted step is
	// marked Shareable: unwritten, it is; "own", it is not. No other step is
	// ever marked shareable. Any other word is ErrBadSettings.
	Sharing string `json:"sharing,omitempty"`

	// CaughtTopic is the topic word a caught turn leaves with the seats that
	// beat the cheat, written on the table. Unwritten, no note is carried. It
	// changes what the compared step records for the host, and nothing any seat
	// can read.
	CaughtTopic string `json:"caught_topic,omitempty"`
}

// Game is the game a table plays: the game the site wrote, as the rules the table
// plays it by, and the words that belong to its pieces.
type Game struct {
	ID   string `json:"id"`
	Name string `json:"name"`

	// Slots are the words that name the dice a seat keeps, one for each, in order:
	// the slots of the written game's place of kept pieces. Nothing of the game's
	// play reads them.
	Slots []string `json:"slots,omitempty"`

	// RollBeatSeconds is how long a roll stays under the cup before it may be
	// shown, in seconds: the written game's `showBeatSeconds`, and its one home.
	// Zero means the game has no beat: a Show is accepted at once and is never slow.
	RollBeatSeconds int `json:"roll_beat_seconds,omitempty"`

	// Words are the author's names for the table's things (the pot, the hand, the
	// button, the turn), carried as written: the table derives no plural, article or
	// capital from a name. They are public, so every view carries them with the game.
	// A game that writes none carries none, and its saved bytes have no `words` key.
	Words map[string]Forms `json:"words,omitempty"`

	// Authored is the game the site wrote, built by [WrittenGame]. A game of pieces
	// is played by the table's cup rules, one with none by its own steps. The table
	// reads it as it reads any game: its dice, its moves that turn a face and its
	// scores are all read off it, and none is stored beside it.
	Authored *GameRules `json:"authored,omitempty"`
}

// Forms are the author's forms of one word: One as it reads mid-line, Many as its
// plural and A as it follows "a" or "an" (written whole: "a round"). The pot, the
// button and the turn take One only; the hand takes all three.
type Forms struct {
	One  string `json:"one,omitempty"`
	Many string `json:"many,omitempty"`
	A    string `json:"a,omitempty"`
}

// hasPieces says the written game keeps pieces: the table plays it by its cup rules.
func (g Game) hasPieces() bool {
	return g.Authored != nil && len(g.Authored.Pieces.Sources) > 0
}

// pieceless says the table plays the written game by its own steps alone, with no cup.
func (g Game) pieceless() bool { return g.Authored != nil && !g.hasPieces() }

// GameRules is an authored game: the pieces' rules, the game's definition, what
// each move does to the pieces, and the place summed at a settle.
type GameRules = handplay.Rules

// GuardSeat is a guard the table plays, and the coins the guard sits down with.
type GuardSeat struct {
	Member string         `json:"member"`
	Purse  currency.Money `json:"purse"`
}

// Cup is the one roll under the cup: whose it is and when it went down. The
// host's clock sets RolledAt, and no client value is ever read.
type Cup struct {
	Seat     string    `json:"seat"`
	RolledAt time.Time `json:"rolled_at"`
}

// beatOf is the game's beat: how long a roll stays under the cup before its
// player may show it. Zero is no beat.
func beatOf(s Settings) time.Duration {
	return time.Duration(s.Game.RollBeatSeconds) * time.Second
}

// notBefore is the first instant the roll under the cup may be shown. Show
// judges it and the offer carries it, so the two read the one instant.
func (c Cup) notBefore(beat time.Duration) time.Time { return c.RolledAt.Add(beat) }

// slowAfter is the instant after which a shown roll is marked slow: twice the
// beat.
func (c Cup) slowAfter(beat time.Duration) time.Time { return c.RolledAt.Add(2 * beat) }

// SittingData is one table for one run: its settings and everything that changes.
type SittingData struct {
	Settings Settings        `json:"settings"`
	Seats    []core.EntityID `json:"seats,omitempty"`  // table order
	Button   core.EntityID   `json:"button,omitempty"` // the seat that acts first in the next hand
	// Play is the game in progress: the steps, the dice and whose go it is. A
	// hand is open when Play.Board is set.
	Play handplay.Data `json:"play,omitzero"`
	// Table is the key a sitting saved before the table ran on the game's
	// steps carries. It is read only to refuse that shape by name (it is never
	// migrated): nothing writes it.
	Table json.RawMessage `json:"table,omitempty"`
	// Purses is the key a sitting saved before the host held the coin carries.
	// It is read only to refuse that shape by name (it is never migrated):
	// nothing writes it, and a guard's coin is the host's.
	Purses     json.RawMessage `json:"purses,omitempty"`
	SittingOut []string        `json:"sitting_out,omitempty"` // player seats not dealt in, sorted
	Hands      int             `json:"hands,omitempty"`       // hands settled or voided so far
	Cup        *Cup            `json:"cup,omitempty"`         // the one roll under the cup, until its Show
	// WatchRolls is the working of each watching seat's roll this hand, which
	// Worsen needs to re-make it: never a total, the game's `watch` score is
	// that. Its keys are the seats that watch, cleared with the hand.
	WatchRolls map[string]json.RawMessage `json:"watch_rolls,omitempty"`
	// OldWatch, OldTurns and OldTurned are the keys a sitting saved before the
	// game's scores became the one record carries (`watch`, `turns`, `turned`).
	// They are read only to refuse that shape by name (never migrated):
	// nothing writes them.
	OldWatch  json.RawMessage `json:"watch,omitempty"`
	OldTurns  json.RawMessage `json:"turns,omitempty"`
	OldTurned json.RawMessage `json:"turned,omitempty"`
	Barred    []string        `json:"barred,omitempty"`  // members who may not sit, sorted
	Closed    bool            `json:"closed,omitempty"`  // the table seats no one and deals no hand
	Results   []HandResult    `json:"results,omitempty"` // settled or voided hands, newest first, at most maxResults
}

// NewSittingInput is the input to NewSitting.
type NewSittingInput struct {
	Settings Settings

	// Host is required: it must answer every kind the table asks and the game
	// names, and a game that names a kind it does not list is ErrBadSettings, by
	// name. No sitting is built unchecked (and it is judged again at every verb and
	// every view).
	Host Host
}

// NewSittingOutput is the result of NewSitting. Steps and Wallets are nil.
type NewSittingOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// NewSitting starts a table from its authored settings: every guard sits in
// Settings.Seats order (the first takes the button) and the purse its settings name, which the host's Door holds from then on. It returns
// ErrNilInput on a nil input and ErrBadSettings, naming the cause, for rules
// the leaf refuses, a stake under one copper, no guard seat, an empty or
// repeated member, a negative purse, or more than eight guard seats. A game that
// names no pot takes no stake and needs no guard: its stake must be 0, and with no
// guard the table has no button until the first player sits.
func NewSitting(_ context.Context, in *NewSittingInput) (*NewSittingOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: NewSitting", ErrNilInput)
	}
	if in.Host == nil {
		return nil, fmt.Errorf("%w: NewSitting: no Host", ErrNilInput)
	}
	settings := cloneSettings(in.Settings)
	rules, err := checkSettings(settings)
	if err != nil {
		return nil, err
	}
	if err := checkKinds(settings, rules, in.Host); err != nil {
		return nil, err
	}
	seats := make([]core.EntityID, 0, len(settings.Seats))
	for _, seat := range settings.Seats {
		seats = append(seats, core.EntityID(seat.Member))
	}
	data := SittingData{Settings: settings, Seats: seats}
	if len(seats) > 0 { // a table with no guard has no button until the first player sits
		data.Button = seats[0]
	}
	return &NewSittingOutput{Data: data}, nil
}

// checkSettings refuses settings the table cannot be played from, and hands back
// the rules it built to judge them.
func checkSettings(s Settings) (handplay.Rules, error) {
	if s.Game.hasPieces() {
		if err := factsOf(s.Game).Rules.check(); err != nil {
			return handplay.Rules{}, fmt.Errorf("%w: %s", ErrBadSettings, err.Error())
		}
	}
	if s.Sharing != "" && s.Sharing != sharingOwn {
		return handplay.Rules{}, fmt.Errorf("%w: sharing is %q, the only word is %q", ErrBadSettings, s.Sharing, sharingOwn)
	}
	rules, err := rulesOf(s)
	if err != nil {
		return handplay.Rules{}, err
	}
	if _, err := handplay.New(&handplay.NewInput{Rules: rules}); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: %s", ErrBadSettings, err.Error())
	}
	if s.Game.RollBeatSeconds < 0 {
		return handplay.Rules{}, fmt.Errorf("%w: roll beat must not be negative, got %d", ErrBadSettings, s.Game.RollBeatSeconds)
	}
	// A GAME THAT NAMES NO POT has no stake to take and needs no guard to fill a pot.
	noPot := rules.PotName() == ""
	switch {
	case noPot && s.Stake.Copper != 0:
		return handplay.Rules{}, fmt.Errorf("%w: the game names no pot, so no stake is taken: write a stake of 0, got %d", ErrBadSettings, s.Stake.Copper)
	case !noPot && s.Stake.Copper < 1:
		return handplay.Rules{}, fmt.Errorf("%w: stake must be at least 1 copper, got %d", ErrBadSettings, s.Stake.Copper)
	case !noPot && len(s.Seats) == 0:
		return handplay.Rules{}, fmt.Errorf("%w: no guard seat", ErrBadSettings)
	}
	if len(s.Seats) > maxSeats {
		return handplay.Rules{}, fmt.Errorf("%w: %d guard seats, at most %d", ErrBadSettings, len(s.Seats), maxSeats)
	}
	var seen []string
	for _, seat := range s.Seats {
		if seat.Member == "" {
			return handplay.Rules{}, fmt.Errorf("%w: a guard seat has no member", ErrBadSettings)
		}
		if slices.Contains(seen, seat.Member) {
			return handplay.Rules{}, fmt.Errorf("%w: guard %s sits twice", ErrBadSettings, seat.Member)
		}
		seen = append(seen, seat.Member)
		if seat.Purse.Copper < 0 {
			return handplay.Rules{}, fmt.Errorf("%w: guard %s has a negative purse", ErrBadSettings, seat.Member)
		}
	}
	return rules, nil
}

func cloneSettings(s Settings) Settings {
	s.Seats = slices.Clone(s.Seats)
	s.Game = cloneGame(s.Game)
	return s
}

func cloneGame(g Game) Game {
	g.Slots = slices.Clone(g.Slots)
	g.Words = maps.Clone(g.Words)
	if g.Authored != nil {
		authored := g.Authored.Clone()
		g.Authored = &authored
	}
	return g
}

// cloneData is a deep copy of a sitting that keeps nil slices and maps nil.
func cloneData(d SittingData) SittingData {
	d.Settings = cloneSettings(d.Settings)
	d.Seats = slices.Clone(d.Seats)
	d.Play = clonePlay(d.Play)
	d.Table = slices.Clone(d.Table)
	d.Purses = slices.Clone(d.Purses)
	d.SittingOut = slices.Clone(d.SittingOut)
	d.Results = cloneResults(d.Results)
	d.OldWatch = slices.Clone(d.OldWatch)
	d.OldTurns = slices.Clone(d.OldTurns)
	d.OldTurned = slices.Clone(d.OldTurned)
	d.Barred = slices.Clone(d.Barred)
	if d.WatchRolls != nil {
		rolls := make(map[string]json.RawMessage, len(d.WatchRolls))
		for member, roll := range d.WatchRolls {
			rolls[member] = slices.Clone(roll)
		}
		d.WatchRolls = rolls
	}
	if d.Cup != nil {
		cup := *d.Cup
		d.Cup = &cup
	}
	return d
}

// cheatKindTurn is the one cheat kind: turning a die under one's own cup.
const cheatKindTurn = "turn"

// defaultCheatSkill is the skill a cheat that names none is rolled with.
const defaultCheatSkill = "sleight-of-hand"

// sharingOwn is the one sharing word a table writes.
const sharingOwn = "own"

// clonePlay is a deep copy of the game in progress that keeps nil slices and
// maps nil.
func clonePlay(p handplay.Data) handplay.Data {
	if p.Game != nil {
		g := *p.Game
		g.Players = slices.Clone(g.Players)
		g.Seated = slices.Clone(g.Seated)
		g.Folded = slices.Clone(g.Folded)
		g.Shared = maps.Clone(g.Shared)
		if g.PerPlayer != nil {
			per := make(map[string]map[core.EntityID]int, len(g.PerPlayer))
			for name, m := range g.PerPlayer {
				per[name] = maps.Clone(m)
			}
			g.PerPlayer = per
		}
		g.Made = slices.Clone(g.Made)
		if g.Ask != nil {
			ask := *g.Ask
			g.Ask = &ask
		}
		g.At = slices.Clone(g.At)
		g.Over = slices.Clone(g.Over)
		p.Game = &g
	}
	if p.Board != nil {
		b := *p.Board
		b.Players = slices.Clone(b.Players)
		for i := range b.Players {
			b.Players[i].Places = slices.Clone(b.Players[i].Places)
			for j := range b.Players[i].Places {
				b.Players[i].Places[j].Pieces = slices.Clone(b.Players[i].Places[j].Pieces)
			}
		}
		p.Board = &b
	}
	if p.Clock != nil {
		c := *p.Clock
		c.Order = slices.Clone(c.Order)
		c.NextRound = slices.Clone(c.NextRound)
		p.Clock = &c
	}
	return p
}

// The things a game may name: the table's own nouns. Each is a key of [Game.Words].
const (
	wordPot    = "pot"
	wordHand   = "hand"
	wordButton = "button"
	wordTurn   = "turn"
)

// checkWords refuses, by name and with what to write, a game's words the table cannot
// carry: a thing it does not name; a form a thing does not take (the pot, the button and
// the turn take `one` only); a form that is blank or starts or ends with white space; a
// thing with no `one`; a hand with no `many` or no `a`; a `one` or `many` that begins with
// an article (the table's sentence keeps its own); and an `a` that does not begin with a
// lower-case "a " or "an ". It judges only; the forms are carried as the author wrote
// them, and none is derived from another.
func checkWords(words map[string]Forms) error {
	things := []string{wordButton, wordHand, wordPot, wordTurn}
	for _, thing := range slices.Sorted(maps.Keys(words)) {
		forms := words[thing]
		if !slices.Contains(things, thing) {
			return fmt.Errorf("the game's words name %q, and the things a game names are button, hand, pot and turn: remove it", thing)
		}
		if thing != wordHand {
			for _, form := range []struct{ key, word string }{{"many", forms.Many}, {"a", forms.A}} {
				if form.word != "" {
					return fmt.Errorf("the game's word for the %s writes `%s`, and the %s takes `one` only: remove it", thing, form.key, thing)
				}
			}
		}
		for _, form := range []struct{ key, word string }{{"one", forms.One}, {"many", forms.Many}, {"a", forms.A}} {
			if slices.ContainsFunc([]rune(form.word), func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) {
				return fmt.Errorf("the game's `%s` form for the %s, %q, holds a character that cannot be shown (a line break, a tab, a zero-width space or the like): write plain letters", form.key, thing, form.word)
			}
			if form.key == "a" {
				continue // judged after its article, below
			}
			switch {
			case form.word != "" && strings.TrimSpace(form.word) == "":
				return fmt.Errorf("the game's `%s` form for the %s is blank: write the word, or leave the form out", form.key, thing)
			case form.word != strings.TrimSpace(form.word):
				return fmt.Errorf("the game's `%s` form for the %s, %q, has white space at its start or end: write the word with none", form.key, thing, form.word)
			}
		}
		if forms.One == "" {
			return fmt.Errorf("the game's word for the %s has no `one`: write `%s: { one: <word> }`", thing, thing)
		}
		if thing == wordHand {
			var missing []string
			if forms.Many == "" {
				missing = append(missing, "`many`")
			}
			if forms.A == "" {
				missing = append(missing, "`a`")
			}
			if len(missing) > 0 {
				return fmt.Errorf("the game's word for the hand is written without %s: write `hand: { one: <word>, many: <plural>, a: <the word after \"a\", as \"a round\"> }`", strings.Join(missing, " and "))
			}
		}
		for _, form := range []struct{ key, word string }{{"one", forms.One}, {"many", forms.Many}} {
			if beginsWithArticle(form.word) {
				return fmt.Errorf("the game's word %q for the %s begins with an article, and the table's sentence keeps its own: write the bare noun in `%s`", form.word, thing, form.key)
			}
		}
		if forms.A != "" {
			rest, ok := strings.CutPrefix(forms.A, "a ")
			if !ok {
				rest, ok = strings.CutPrefix(forms.A, "an ")
			}
			switch {
			case !ok:
				return fmt.Errorf("the game's `a` form for the %s, %q, does not begin with a lower-case \"a \" or \"an \": write the word as it follows an article, as \"a round\"", thing, forms.A)
			case strings.TrimSpace(rest) == "":
				return fmt.Errorf("the game's `a` form for the %s, %q, has no word after its article: write the word as it follows an article, as \"a round\"", thing, forms.A)
			case rest != strings.TrimSpace(rest):
				return fmt.Errorf("the game's `a` form for the %s, %q, has white space after its article beyond the one space, or at its end: write the word as \"a round\"", thing, forms.A)
			case beginsWithArticle(rest):
				return fmt.Errorf("the game's `a` form for the %s, %q, has a second article after its article: write the bare noun after the one article, as \"a round\"", thing, forms.A)
			}
		}
	}

	return nil
}

// beginsWithArticle says a word's first word is "the", "a" or "an", in any case. It is a
// check only: no word is changed by it.
func beginsWithArticle(word string) bool {
	first := strings.Fields(word)
	if len(first) == 0 {
		return false
	}

	return slices.Contains([]string{"the", "a", "an"}, strings.ToLower(first[0]))
}
