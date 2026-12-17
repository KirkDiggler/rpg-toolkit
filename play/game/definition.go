// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// StepWord is one of the seven words a game's steps are written in (R20).
type StepWord string

// The closed list of step words (R20).
const (
	// StepSetup waits on the caller to carry out its Do keys, once each time the
	// step is entered.
	StepSetup StepWord = "setup"
	// StepOpen waits on every player still in paying the same cost into a shared
	// score.
	StepOpen StepWord = "open"
	// StepTurns gives each player a go that lasts until its Done tests hold.
	StepTurns StepWord = "turns"
	// StepRound gives every player still in one go.
	StepRound StepWord = "round"
	// StepRepeat runs its Steps again until its Until tests hold.
	StepRepeat StepWord = "repeat"
	// StepSettle waits on each player's total, ranks by the winner rule and
	// splits a shared score.
	StepSettle StepWord = "settle"
	// StepGroup combines the answers of every player still in, by a named
	// method, into one result read against a shared score. It waits on no one: it
	// resolves the moment the game enters it.
	StepGroup StepWord = "group"
)

// StepWords returns the closed list of step words, in the order the design
// names them. The caller may keep the slice.
func StepWords() []StepWord {
	return []StepWord{StepSetup, StepOpen, StepTurns, StepRound, StepRepeat, StepSettle, StepGroup}
}

// GroupMethod is one of the closed list of ways a group step combines answers.
type GroupMethod string

// The closed list of group methods.
const (
	// GroupBest keeps the highest answer. The player who holds it won the roll; a
	// tie goes to the higher edge, then to the earlier answer.
	GroupBest GroupMethod = "best"
	// GroupTotal adds the answers together. Nobody wins.
	GroupTotal GroupMethod = "total"
)

// GroupMethods returns the closed list of group methods, for the site check's
// messages. The caller may keep the slice.
func GroupMethods() []GroupMethod { return []GroupMethod{GroupBest, GroupTotal} }

// TestKind is one of the closed list of tests a step or a move reads (R20).
// There are no expressions: a test reads one count or one score.
type TestKind string

// The closed list of test kinds (R20).
const (
	// TestHolds holds when the named count is exactly N.
	TestHolds TestKind = "holds"
	// TestEmpty holds when the named count is 0.
	TestEmpty TestKind = "empty"
	// TestNotEmpty holds when the named count is above 0.
	TestNotEmpty TestKind = "not-empty"
	// TestPlayersLeft holds when exactly N players are still in.
	TestPlayersLeft TestKind = "players-left"
	// TestReaches holds when the named score is N or more; a per-player score
	// is read for the player the test is asked about.
	TestReaches TestKind = "reaches"
	// TestBelow holds when the named score is less than N; a per-player score is
	// read for the player the test is asked about. It is the mirror of reaches.
	TestBelow TestKind = "below"
)

// TestKinds returns the closed list of test kinds, for the site check's
// messages. The caller may keep the slice.
func TestKinds() []TestKind {
	return []TestKind{TestHolds, TestEmpty, TestNotEmpty, TestPlayersLeft, TestReaches, TestBelow}
}

// Test is one test. Count names a count the caller hands in (for holds, empty
// and not-empty) or a score (for reaches); N is the number it is read against.
type Test struct {
	Kind  TestKind `json:"kind"`
	Count string   `json:"count,omitempty"`
	N     int      `json:"n,omitempty"`
}

// Raise names a shared score a repeat raises, and by how much: a fixed amount,
// no arithmetic beyond it.
type Raise struct {
	Score  string `json:"score"`
	Amount int    `json:"amount"`
}

// Step is one step of a game, written in a step word. Which fields a word
// may carry is checked by Check:
//
//	setup   Do      piece verbs the caller carries out, by opaque key
//	open    Cost    what every player pays, an opaque key the caller prices
//	        Into    the shared score a payment lands in
//	turns   Moves   the moves offered while the step runs
//	        Done    when a player's go is over
//	        Until   when the whole step ends early (optional)
//	round   Moves   the moves offered while the step runs
//	        Until   when the whole step ends early (optional)
//	repeat  Steps   the steps run again and again
//	        Until   when the repeat ends, read each time its last step ends
//	        Raise   shared scores raised by a fixed amount each time the
//	                steps begin again (not the first time)
//	settle  From    the shared score split among the winners; what does not
//	                divide stays in it
//	group   Of      the per-player score whose answers the group combines
//	        Method  how they combine: best or total
//	        Beats   the shared score the result is read against
//	        Into    the shared score raised by 1 when the result is Beats or more
type Step struct {
	Word   StepWord    `json:"word"`
	Moves  []string    `json:"moves,omitempty"`
	Done   []Test      `json:"done,omitempty"`
	Until  []Test      `json:"until,omitempty"`
	Steps  []Step      `json:"steps,omitempty"`
	Cost   string      `json:"cost,omitempty"`
	Into   string      `json:"into,omitempty"`
	Do     []string    `json:"do,omitempty"`
	From   string      `json:"from,omitempty"`
	Raise  []Raise     `json:"raise,omitempty"`
	Of     string      `json:"of,omitempty"`
	Method GroupMethod `json:"method,omitempty"`
	Beats  string      `json:"beats,omitempty"`
}

// Request is what the game asks of its host: a Kind word and a Body the game
// never reads. The host that listens for the kind knows what the body says; to
// the game it is bytes it holds and hands back exactly as written. A Body, when
// there is one, is a JSON object; an omitted body and the JSON null both mean there
// is none.
type Request struct {
	Kind string          `json:"kind"`
	Body json.RawMessage `json:"body,omitempty"`
}

func (r Request) clone() Request {
	if absent(r.Body) {
		r.Body = nil
		return r
	}
	r.Body = slices.Clone(r.Body)
	return r
}

// absent reports whether a body says nothing: omitted, or the JSON null.
func absent(body json.RawMessage) bool {
	b := bytes.TrimSpace(body)
	return len(b) == 0 || string(b) == "null"
}

// Move is a move a player may be offered. When lists the tests that must hold,
// Uses names the score that counts its uses down (no Uses is no limit),
// OnTurn limits it to the player whose go it is, OncePerHand limits it to one
// make per player, Ask is the request the move waits on the rulebook to answer (R24), and
// Sets names the score the ask's answer is stored in. OutBelow names a shared
// score: an answer below it puts the asking player out (AskFailed, then the
// fold). A move with OutBelow must have an Ask.
type Move struct {
	Name        string   `json:"name"`
	OnTurn      bool     `json:"on_turn,omitempty"`
	When        []Test   `json:"when,omitempty"`
	Uses        string   `json:"uses,omitempty"`
	OncePerHand bool     `json:"once_per_hand,omitempty"`
	Ask         *Request `json:"ask,omitempty"`
	Sets        string   `json:"sets,omitempty"`
	OutBelow    string   `json:"out_below,omitempty"`
}

// Receiver says who an effect's request is for.
type Receiver string

// The closed list of receivers.
const (
	// ThePlayer is the player the moment names (a milestone's Player).
	ThePlayer Receiver = "the_player"
	// EveryoneIn is each player in at the moment, in hand order.
	EveryoneIn Receiver = "everyone_in"
)

// Receivers returns the closed list of receivers. The caller may keep the slice.
func Receivers() []Receiver { return []Receiver{ThePlayer, EveryoneIn} }

// Effect says: when the game emits Moment (and, if Move is set, for that move's
// ask), hand back Request for To. The game does not read the request; it hands
// it back in the output of the verb that caused the moment.
//
// When lists score tests (reaches and below only) that must all hold for the
// request to be handed back. A per-player score is read for the player the
// request would go to, so with EveryoneIn each player is judged on their own
// score; a shared score is one reading. The scores are read as they stand when
// the verb that caused the moment returns, not as they stood when the moment
// happened inside it. Two cases read differently from the moment: an effect on
// HandEnded reads a per-hand score NextHand has already reset, and an effect on
// Paid or Settled reads the score Settle has already written the carry into.
// An effect with no When is always handed back.
type Effect struct {
	Moment  MilestoneKind `json:"moment"`
	Move    string        `json:"move,omitempty"`
	When    []Test        `json:"when,omitempty"`
	To      Receiver      `json:"to"`
	Request Request       `json:"request"`
}

// Requested is a request handed back for a player.
type Requested struct {
	Player  core.EntityID
	Request Request
}

// Score is a named count of a game in progress. PerPlayer scores are kept for
// each player, others are shared. PerHand is carried for the composition and
// read by nothing here. Start is the count a game begins with.
type Score struct {
	Name      string `json:"name"`
	PerPlayer bool   `json:"per_player,omitempty"`
	PerHand   bool   `json:"per_hand,omitempty"`
	Start     int    `json:"start,omitempty"`
}

// WinnerRule says which total wins.
type WinnerRule string

// The closed list of winner rules.
const (
	// WinLowest makes the lowest total win.
	WinLowest WinnerRule = "lowest"
	// WinHighest makes the highest total win.
	WinHighest WinnerRule = "highest"
)

// TieRule says what a tie does.
type TieRule string

// The closed list of tie rules.
const (
	// TieSplit splits the pot evenly among the winners; what does not divide
	// is carried.
	TieSplit TieRule = "split"
)

// Definition is a game as its author wrote it. It is data: play never changes
// it, and what a game in progress counts belongs to the Game (R6, R12). The
// pot is the shared score a settle step splits; its carry is what the split
// leaves in it. On lists the effects: requests handed back on the game's moments.
type Definition struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Steps  []Step     `json:"steps,omitempty"`
	Moves  []Move     `json:"moves,omitempty"`
	Scores []Score    `json:"scores,omitempty"`
	Winner WinnerRule `json:"winner,omitempty"`
	Tie    TieRule    `json:"tie,omitempty"`
	On     []Effect   `json:"on,omitempty"`
}

func (d Definition) clone() Definition {
	d.Steps = cloneSteps(d.Steps)
	d.Moves = slices.Clone(d.Moves)
	for i := range d.Moves {
		d.Moves[i].When = slices.Clone(d.Moves[i].When)
		if a := d.Moves[i].Ask; a != nil {
			c := a.clone()
			d.Moves[i].Ask = &c
		}
	}
	d.Scores = slices.Clone(d.Scores)
	d.On = slices.Clone(d.On)
	for i := range d.On {
		d.On[i].When = slices.Clone(d.On[i].When)
		d.On[i].Request = d.On[i].Request.clone()
	}
	return d
}

func cloneSteps(in []Step) []Step {
	if in == nil {
		return nil
	}
	out := slices.Clone(in)
	for i := range out {
		out[i].Moves = slices.Clone(out[i].Moves)
		out[i].Do = slices.Clone(out[i].Do)
		out[i].Done = slices.Clone(out[i].Done)
		out[i].Until = slices.Clone(out[i].Until)
		out[i].Raise = slices.Clone(out[i].Raise)
		out[i].Steps = cloneSteps(out[i].Steps)
	}
	return out
}

func (d Definition) score(name string) (Score, bool) {
	for _, s := range d.Scores {
		if s.Name == name {
			return s, true
		}
	}
	return Score{}, false
}

func (d Definition) move(name string) (Move, bool) {
	for _, m := range d.Moves {
		if m.Name == name {
			return m, true
		}
	}
	return Move{}, false
}
