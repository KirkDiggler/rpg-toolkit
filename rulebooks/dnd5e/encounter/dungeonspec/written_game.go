// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"maps"
	"slices"
)

// A WRITTEN GAME (rpg-project#1680, ruling 39): the keys an author writes a
// game in, whole. Each struct below is one shape of the author's page, its YAML
// keys the page's and its JSON keys the same, so what compiles is what was
// written and a host reads the author's own words back.
//
// TESTS ARE KEYS, never phrases parsed apart: `{ place: kept, holds: 5 }`, not
// `kept holds 5`. A move's `does:` holds ONE piece verb. A closed list (a step
// word, a test shape, a verb, a pick word, a winner or tie word, a receiver
// word, a request kind) is a field per word, so a word outside it is an
// unknown key and is refused by name with the words that may be written.
//
// CARRIED, NOT PLAYED. This package imports no rulebook and no play package:
// these structs are its own mirror of the keys, and the deep check of what a
// game's rules mean runs where the game is built (the session).

// PieceSpec is one kind of piece a game plays with: the faces it can show.
type PieceSpec struct {
	Kind  string     `yaml:"kind" json:"kind"`
	Faces []FaceSpec `yaml:"faces" json:"faces"`
}

// FaceSpec is one face of a piece: the number written on it, and what it is
// worth. A value of zero is a value, so it is never left out.
type FaceSpec struct {
	Face  int `yaml:"face" json:"face"`
	Value int `yaml:"value" json:"value"`
}

// GamePlaceSpec is one place pieces lie: who sees them, how an unseen pile is
// shown, and the words that name its slots, one for each piece it holds.
type GamePlaceSpec struct {
	SeenBy string   `yaml:"seenBy" json:"seenBy"`
	Show   string   `yaml:"show,omitempty" json:"show,omitempty"`
	Slots  []string `yaml:"slots,omitempty" json:"slots,omitempty"`
}

// GameStartSpec is what each player starts with: how many pieces of a kind, in
// which place.
type GameStartSpec struct {
	Pieces int    `yaml:"pieces" json:"pieces"`
	Of     string `yaml:"of" json:"of"`
	In     string `yaml:"in" json:"in"`
}

// ScoreSpec is one named count of a game in progress. Shared is one count for
// the table, PerPlayer one for each player, neither a count the table keeps
// each hand; PerHand starts it again each hand, at Start.
type ScoreSpec struct {
	Shared    bool `yaml:"shared,omitempty" json:"shared,omitempty"`
	PerPlayer bool `yaml:"perPlayer,omitempty" json:"perPlayer,omitempty"`
	PerHand   bool `yaml:"perHand,omitempty" json:"perHand,omitempty"`
	Start     int  `yaml:"start,omitempty" json:"start,omitempty"`
}

// TestSpec is one test, a keyed map in one of five shapes: a place's count
// (`place` with `holds` or `empty`), the players left (`playersLeft`), or a
// score (`score` with `reaches` or with `below`). A pointer is a key written; `empty: false`
// is a test, and a count of zero is a number.
type TestSpec struct {
	Place       string `yaml:"place,omitempty" json:"place,omitempty"`
	Holds       *int   `yaml:"holds,omitempty" json:"holds,omitempty"`
	Empty       *bool  `yaml:"empty,omitempty" json:"empty,omitempty"`
	PlayersLeft *int   `yaml:"playersLeft,omitempty" json:"playersLeft,omitempty"`
	Score       string `yaml:"score,omitempty" json:"score,omitempty"`
	Reaches     *int   `yaml:"reaches,omitempty" json:"reaches,omitempty"`
	Below       *int   `yaml:"below,omitempty" json:"below,omitempty"`
}

// StepSpec is one step of a game: exactly one of its words.
type StepSpec struct {
	Open   *OpenSpec   `yaml:"open,omitempty" json:"open,omitempty"`
	Turns  *TurnsSpec  `yaml:"turns,omitempty" json:"turns,omitempty"`
	Round  *RoundSpec  `yaml:"round,omitempty" json:"round,omitempty"`
	Repeat *RepeatSpec `yaml:"repeat,omitempty" json:"repeat,omitempty"`
	Settle *SettleSpec `yaml:"settle,omitempty" json:"settle,omitempty"`
	Group  *GroupSpec  `yaml:"group,omitempty" json:"group,omitempty"`
}

// OpenSpec is what every player pays to open a hand, and the score it lands in.
type OpenSpec struct {
	Cost string `yaml:"cost" json:"cost"`
	Into string `yaml:"into" json:"into"`
}

// TurnsSpec gives each player a go: the moves on offer, when a go is done, and
// when the whole step ends early.
type TurnsSpec struct {
	Moves    []string   `yaml:"moves" json:"moves"`
	DoneWhen []TestSpec `yaml:"doneWhen,omitempty" json:"doneWhen,omitempty"`
	EndsWhen []TestSpec `yaml:"endsWhen,omitempty" json:"endsWhen,omitempty"`
}

// RoundSpec gives every player still in one go of the moves on offer.
type RoundSpec struct {
	Moves []string `yaml:"moves" json:"moves"`
}

// RepeatSpec runs its steps again until its tests hold, raising scores by a
// fixed amount each time they begin again.
type RepeatSpec struct {
	Until []TestSpec     `yaml:"until" json:"until"`
	Raise map[string]int `yaml:"raise,omitempty" json:"raise,omitempty"`
	Steps []StepSpec     `yaml:"steps" json:"steps"`
}

// SettleSpec pays out the shared score it names.
type SettleSpec struct {
	From string `yaml:"from" json:"from"`
}

// GroupSpec combines what the players still in answered for a per-player score
// into one result: Method says how (`best` or `total`), the result is read
// against the shared score Beats, and the shared score Into is raised by one
// when it is met.
type GroupSpec struct {
	Of     string `yaml:"of" json:"of"`
	Method string `yaml:"method" json:"method"`
	Beats  string `yaml:"beats" json:"beats"`
	Into   string `yaml:"into" json:"into"`
}

// MoveSpec is one move a player may make.
type MoveSpec struct {
	OnYourTurn  bool           `yaml:"onYourTurn,omitempty" json:"onYourTurn,omitempty"`
	OncePerHand bool           `yaml:"oncePerHand,omitempty" json:"oncePerHand,omitempty"`
	When        []TestSpec     `yaml:"when,omitempty" json:"when,omitempty"`
	Does        *DoesSpec      `yaml:"does,omitempty" json:"does,omitempty"`
	Asks        *AsksSpec      `yaml:"asks,omitempty" json:"asks,omitempty"`
	Sets        string         `yaml:"sets,omitempty" json:"sets,omitempty"`
	Pays        map[string]int `yaml:"pays,omitempty" json:"pays,omitempty"`
	OutBelow    string         `yaml:"outBelow,omitempty" json:"outBelow,omitempty"`
}

// DoesSpec is what a move does to the pieces: ONE verb (roll, reveal, move or
// turn), whose value is the place it takes from, and the keys that go with it.
// Which keys go with which verb is judged where the game is judged.
type DoesSpec struct {
	Roll    string `yaml:"roll,omitempty" json:"roll,omitempty"`
	Reveal  string `yaml:"reveal,omitempty" json:"reveal,omitempty"`
	Move    string `yaml:"move,omitempty" json:"move,omitempty"`
	Turn    string `yaml:"turn,omitempty" json:"turn,omitempty"`
	Into    string `yaml:"into,omitempty" json:"into,omitempty"`
	Rest    string `yaml:"rest,omitempty" json:"rest,omitempty"`
	AtLeast *int   `yaml:"atLeast,omitempty" json:"atLeast,omitempty"`
	Pick    string `yaml:"pick,omitempty" json:"pick,omitempty"`
	To      []int  `yaml:"to,omitempty" json:"to,omitempty"`
}

// AsksSpec is what a move asks of the rulebook: the kind of request is the key
// (a skill, or a save), and its value the word the rulebook reads.
type AsksSpec struct {
	Skill string `yaml:"skill,omitempty" json:"skill,omitempty"`
	Save  string `yaml:"save,omitempty" json:"save,omitempty"`
}

// OnSpec is one effect: on a moment of a move, for a receiver, give, when its
// score tests (if any) all hold.
type OnSpec struct {
	Moment string        `yaml:"moment" json:"moment"`
	Move   string        `yaml:"move,omitempty" json:"move,omitempty"`
	To     string        `yaml:"to" json:"to"`
	When   []TestSpec    `yaml:"when,omitempty" json:"when,omitempty"`
	Give   *GameGiveSpec `yaml:"give,omitempty" json:"give,omitempty"`
}

// GameGiveSpec is what an effect gives: a status by its id (the world's or
// the rulebook's, which the host checks, statuses.go), and what the giving
// fills the status's holes with.
type GameGiveSpec struct {
	Status string `yaml:"status" json:"status"`
	// With is what this giving fills the status's holes with, by name
	// without the "$" ([encounter.StatusGrant.With]). Nil fills nothing.
	With map[string]any `yaml:"with,omitempty" json:"with,omitempty"`
}

// WinnerSpec says which total wins, and of which place it is read: exactly one
// of Lowest and Highest, whose value is `total`.
type WinnerSpec struct {
	Lowest  string `yaml:"lowest,omitempty" json:"lowest,omitempty"`
	Highest string `yaml:"highest,omitempty" json:"highest,omitempty"`
	Of      string `yaml:"of,omitempty" json:"of,omitempty"`
}

// WordForms are the forms of a game's name for one of the table's things, as the
// author wrote them: `one` is the word as it reads mid-line, `many` the plural
// and `a` the word that follows "a" or "an", written whole. The compiler derives
// none of them: the screen never adds an "s" or an article.
type WordForms struct {
	One  string `yaml:"one,omitempty" json:"one,omitempty"`
	Many string `yaml:"many,omitempty" json:"many,omitempty"`
	A    string `yaml:"a,omitempty" json:"a,omitempty"`
}

// CompiledWrittenGame is a game as its author wrote it, in the author's keys.
// Every key a game left out is left out of it. A status an effect gives is
// named by its id ([CompiledGive]); the status itself is the site's listed one
// ([Compiled.Statuses]).
type CompiledWrittenGame struct {
	Pieces           map[string]PieceSpec     `json:"pieces,omitempty"`
	Places           map[string]GamePlaceSpec `json:"places,omitempty"`
	EachPlayerStarts []GameStartSpec          `json:"eachPlayerStarts,omitempty"`
	Scores           map[string]ScoreSpec     `json:"scores,omitempty"`
	Steps            []StepSpec               `json:"steps,omitempty"`
	Moves            map[string]MoveSpec      `json:"moves,omitempty"`
	On               []CompiledEffect         `json:"on,omitempty"`
	Winner           *WinnerSpec              `json:"winner,omitempty"`
	Tie              string                   `json:"tie,omitempty"`
	ShowBeatSeconds  int                      `json:"showBeatSeconds,omitempty"`
	// Words are the game's names for the table's things (pot, hand, button, turn),
	// as written, left out when the game names none.
	Words map[string]WordForms `json:"words,omitempty"`
}

// CompiledEffect is one effect of a written game.
type CompiledEffect struct {
	Moment string        `json:"moment"`
	Move   string        `json:"move,omitempty"`
	To     string        `json:"to"`
	When   []TestSpec    `json:"when,omitempty"`
	Give   *CompiledGive `json:"give,omitempty"`
}

// CompiledGive is the status an effect gives, by its id, and what the
// giving fills its holes with. It carries nothing of the status: its words
// are the world's.
type CompiledGive struct {
	Status string `json:"status"`
	// With is [GameGiveSpec.With], carried unread for the host to hand the
	// rules with the id ([encounter.StatusGrant.With]). Nil fills nothing.
	With map[string]any `json:"with,omitempty"`
}

// isWritten is whether the game carries any key of the written form.
func (g GameSpec) isWritten() bool {
	return len(g.Pieces) != 0 || len(g.Places) != 0 || len(g.EachPlayerStarts) != 0 ||
		len(g.Scores) != 0 || len(g.Steps) != 0 || len(g.Moves) != 0 || len(g.On) != 0 ||
		g.Winner != nil || g.Tie != "" || g.ShowBeatSeconds != 0 || len(g.Words) != 0
}

// writtenGameOf compiles a written game: a copy that shares nothing with the
// spec ([templatesOf]'s reason), nil for a game that writes none of the keys.
// Each effect's status is named by its id.
func writtenGameOf(g GameSpec) *CompiledWrittenGame {
	if !g.isWritten() {
		return nil
	}
	out := &CompiledWrittenGame{
		Pieces:           cloneMap(g.Pieces, clonePiece),
		Places:           cloneMap(g.Places, clonePlace),
		EachPlayerStarts: slices.Clone(g.EachPlayerStarts),
		Scores:           maps.Clone(g.Scores),
		Steps:            cloneSteps(g.Steps),
		Moves:            cloneMap(g.Moves, cloneMove),
		Tie:              g.Tie,
		ShowBeatSeconds:  g.ShowBeatSeconds,
		Words:            maps.Clone(g.Words),
	}
	if g.Winner != nil {
		w := *g.Winner
		out.Winner = &w
	}
	for _, e := range g.On {
		c := CompiledEffect{Moment: e.Moment, Move: e.Move, To: e.To, When: cloneTests(e.When)}
		if e.Give != nil {
			c.Give = &CompiledGive{Status: e.Give.Status, With: plainWith(e.Give.With)}
		}
		out.On = append(out.On, c)
	}

	return out
}

// cloneMap copies a map, each value by its own copy; nil for none.
func cloneMap[V any](in map[string]V, clone func(V) V) map[string]V {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]V, len(in))
	for k, v := range in {
		out[k] = clone(v)
	}

	return out
}

func clonePiece(p PieceSpec) PieceSpec {
	p.Faces = slices.Clone(p.Faces)

	return p
}

func clonePlace(p GamePlaceSpec) GamePlaceSpec {
	p.Slots = slices.Clone(p.Slots)

	return p
}

func cloneTests(in []TestSpec) []TestSpec {
	if len(in) == 0 {
		return nil
	}
	out := make([]TestSpec, len(in))
	for i, t := range in {
		out[i] = TestSpec{Place: t.Place, Score: t.Score, Holds: clonePtr(t.Holds), Empty: clonePtr(t.Empty),
			PlayersLeft: clonePtr(t.PlayersLeft), Reaches: clonePtr(t.Reaches), Below: clonePtr(t.Below)}
	}

	return out
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p

	return &v
}

func cloneSteps(in []StepSpec) []StepSpec {
	if len(in) == 0 {
		return nil
	}
	out := make([]StepSpec, len(in))
	for i, s := range in {
		out[i] = StepSpec{Open: clonePtr(s.Open), Settle: clonePtr(s.Settle), Group: clonePtr(s.Group)}
		if s.Turns != nil {
			out[i].Turns = &TurnsSpec{Moves: slices.Clone(s.Turns.Moves),
				DoneWhen: cloneTests(s.Turns.DoneWhen), EndsWhen: cloneTests(s.Turns.EndsWhen)}
		}
		if s.Round != nil {
			out[i].Round = &RoundSpec{Moves: slices.Clone(s.Round.Moves)}
		}
		if s.Repeat != nil {
			out[i].Repeat = &RepeatSpec{Until: cloneTests(s.Repeat.Until),
				Raise: maps.Clone(s.Repeat.Raise), Steps: cloneSteps(s.Repeat.Steps)}
		}
	}

	return out
}

func cloneMove(m MoveSpec) MoveSpec {
	m.When = cloneTests(m.When)
	m.Pays = maps.Clone(m.Pays)
	m.Asks = clonePtr(m.Asks)
	if m.Does != nil {
		d := *m.Does
		d.AtLeast = clonePtr(d.AtLeast)
		d.To = slices.Clone(d.To)
		m.Does = &d
	}

	return m
}
