// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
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

	// Cheats names the game's cheats this table allows. A table that lists none
	// allows none. An unknown name is ErrBadSettings.
	Cheats []string `json:"cheats,omitempty"`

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

// Game is the dice game a table plays: its rules and the names of its slots.
type Game struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Rules tablegame.Rules `json:"rules"`
	Slots []string        `json:"slots,omitempty"`

	// RollBeatSeconds is how long a roll stays under the cup before it may be
	// shown, in seconds. Zero means the game has no beat: a Show is accepted at once and is never slow. The keep's value
	// of 3 is the lead's placeholder (rpg-project#1523), not a ruling.
	RollBeatSeconds int `json:"roll_beat_seconds,omitempty"`

	// Cheats are the cheats the game defines. A table lists which it allows.
	Cheats []Cheat `json:"cheats,omitempty"`

	// Authored is a game the author wrote, played in place of the dice game
	// Rules, Slots and Cheats describe. Nil plays the dice game. The table reads
	// it as it reads any game: it names no part of it. An authored game defines no
	// cheat (a cheat turns a die), and a table that allows one is ErrBadSettings.
	Authored *GameRules `json:"authored,omitempty"`

	// Cup says the authored game keeps pieces and the table plays them by its
	// own cup rules: the dice, the watch, the beat on a show and the guards. Only
	// [WrittenGame] sets it, from a written game of pieces; Rules, Slots and
	// Cheats then hold what those rules read off the written game (the dice, the
	// slots and the face-turning moves), and are never a second game. Unset, an
	// authored game is played by its own steps alone, and one that keeps pieces
	// is refused.
	Cup bool `json:"cup,omitempty"`
}

// pieceless says the table plays the authored game by its own steps alone, with
// no cup: an authored game that is not a written game of pieces.
func (g Game) pieceless() bool { return g.Authored != nil && !g.Cup }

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
// repeated member, a negative purse, or more than eight guard seats.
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
	return &NewSittingOutput{Data: SittingData{
		Settings: settings,
		Seats:    seats,
		Button:   seats[0],
	}}, nil
}

// checkSettings refuses settings the table cannot be played from, and hands back
// the rules it built to judge them.
func checkSettings(s Settings) (handplay.Rules, error) {
	if !s.Game.pieceless() {
		if _, err := tablegame.New(&tablegame.NewInput{Rules: factsOf(s.Game).Rules}); err != nil {
			return handplay.Rules{}, fmt.Errorf("%w: %s", ErrBadSettings, err.Error())
		}
	}
	if err := checkCheats(s); err != nil {
		return handplay.Rules{}, err
	}
	rules, err := rulesOf(s)
	if err != nil {
		return handplay.Rules{}, err
	}
	if _, err := handplay.New(&handplay.NewInput{Rules: rules}); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: %s", ErrBadSettings, err.Error())
	}
	if err := checkEffects(rules); err != nil {
		return handplay.Rules{}, err
	}
	if s.Game.RollBeatSeconds < 0 {
		return handplay.Rules{}, fmt.Errorf("%w: roll beat must not be negative, got %d", ErrBadSettings, s.Game.RollBeatSeconds)
	}
	if s.Stake.Copper < 1 {
		return handplay.Rules{}, fmt.Errorf("%w: stake must be at least 1 copper, got %d", ErrBadSettings, s.Stake.Copper)
	}
	if len(s.Seats) == 0 {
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
	s.Cheats = slices.Clone(s.Cheats)
	s.Game = cloneGame(s.Game)
	return s
}

func cloneGame(g Game) Game {
	g.Rules.FaceScores = slices.Clone(g.Rules.FaceScores)
	g.Slots = slices.Clone(g.Slots)
	g.Cheats = slices.Clone(g.Cheats)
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

// checkCheats refuses a cheat the game cannot define, a table cheat the game
// does not have, and a sharing word that is not written.
func checkCheats(s Settings) error {
	if s.Game.pieceless() && (len(s.Game.Cheats) > 0 || len(s.Cheats) > 0) {
		return fmt.Errorf("%w: game %q is authored, and defines no cheat: a cheat turns a die", ErrBadSettings, s.Game.ID)
	}
	if s.Game.Cup && len(s.Cheats) > 0 {
		return fmt.Errorf("%w: game %q is written, and a table plays its game as written: it lists no cheat", ErrBadSettings, s.Game.ID)
	}
	var names []string
	for _, c := range s.Game.Cheats {
		if c.Name == "" {
			return fmt.Errorf("%w: a cheat has no name", ErrBadSettings)
		}
		if c.UsesPerHand < 0 {
			return fmt.Errorf("%w: cheat %q has uses per hand %d, the most it may be used is 0 (no limit) or more", ErrBadSettings, c.Name, c.UsesPerHand)
		}
		if c.Kind != cheatKindTurn {
			return fmt.Errorf("%w: cheat %q has kind %q, the only kind is %q", ErrBadSettings, c.Name, c.Kind, cheatKindTurn)
		}
		if slices.Contains(names, c.Name) {
			return fmt.Errorf("%w: cheat %q is defined twice", ErrBadSettings, c.Name)
		}
		names = append(names, c.Name)
	}
	for _, name := range s.Cheats {
		if !slices.Contains(names, name) {
			return fmt.Errorf("%w: the table allows cheat %q, which the game does not define", ErrBadSettings, name)
		}
	}
	if s.Sharing != "" && s.Sharing != sharingOwn {
		return fmt.Errorf("%w: sharing is %q, the only word is %q", ErrBadSettings, s.Sharing, sharingOwn)
	}

	return nil
}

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
