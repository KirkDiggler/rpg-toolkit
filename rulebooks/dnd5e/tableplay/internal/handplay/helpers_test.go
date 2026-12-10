// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

const (
	alice core.EntityID = "alice"
	bram  core.EntityID = "bram"
	cora  core.EntityID = "cora"
)

var t0 = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

// ladysFavor is Lady's Favor on the leaves: five d6, a cup shown after three
// seconds, the lowest total wins, a tie splits and the odd coin is carried.
func ladysFavor() handplay.Rules {
	faces := []pieces.Face{
		{Name: "1", Value: 1}, {Name: "2", Value: 2}, {Name: "3", Value: 0},
		{Name: "4", Value: 4}, {Name: "5", Value: 5}, {Name: "6", Value: 6},
	}
	return handplay.Rules{
		Pieces: pieces.Rules{
			Sources: []pieces.Source{{ID: "d6", Kind: pieces.KindDie, Faces: faces}},
			Places: []pieces.Place{
				{ID: "unrolled", Seen: pieces.SeenEveryone, CountOnly: true},
				{ID: "cup", Seen: pieces.SeenOwner, ShownAfterSeconds: 3},
				{ID: "showing", Seen: pieces.SeenEveryone},
				{ID: "kept", Seen: pieces.SeenEveryone},
			},
			Start: []pieces.Holding{{Source: "d6", Count: 5, Place: "unrolled"}},
		},
		Play: game.Definition{
			ID:   "ladys-favor",
			Name: "Lady's Favor",
			Steps: []game.Step{
				{Word: game.StepOpen, Cost: "stake", Into: "pot"},
				{
					Word:  game.StepTurns,
					Moves: []string{"roll", "show", "keep", "watch", "palm"},
					Done:  []game.Test{{Kind: game.TestHolds, Count: "kept", N: 5}},
					Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
				},
				{Word: game.StepSettle, From: "pot"},
			},
			Moves: []game.Move{
				{Name: "roll", OnTurn: true, When: []game.Test{
					{Kind: game.TestEmpty, Count: "cup"},
					{Kind: game.TestEmpty, Count: "showing"},
					{Kind: game.TestNotEmpty, Count: "unrolled"},
				}},
				{Name: "show", OnTurn: true, When: []game.Test{{Kind: game.TestNotEmpty, Count: "cup"}}},
				{Name: "keep", OnTurn: true, When: []game.Test{{Kind: game.TestNotEmpty, Count: "showing"}}},
				{Name: "watch", OncePerHand: true, Ask: &game.Request{Kind: "perception"}, Sets: "watch"},
				{Name: "palm", Uses: "palm-uses", Ask: &game.Request{Kind: "sleight-of-hand"}, When: []game.Test{{Kind: game.TestNotEmpty, Count: "cup"}}},
			},
			Scores: []game.Score{
				{Name: "pot"},
				{Name: "watch", PerPlayer: true, PerHand: true},
				{Name: "palm-uses", PerPlayer: true, PerHand: true, Start: 3},
			},
			Winner: game.WinLowest,
			Tie:    game.TieSplit,
		},
		Verbs: []handplay.MoveVerbs{
			{Move: "roll", Verb: handplay.VerbRoll, From: []string{"unrolled"}, To: "cup"},
			{Move: "show", Verb: handplay.VerbReveal, From: []string{"cup"}, To: "showing"},
			{Move: "keep", Verb: handplay.VerbMove, From: []string{"showing"}, To: "kept", Rest: "unrolled", AtLeast: 1},
			{Move: "palm", Verb: handplay.VerbTurn, From: []string{"cup"}, Pick: handplay.PickAny, Faces: []int{6, 5, 4, 2, 1, 3}},
		},
		Kept: "kept",
	}
}

// newTable is a table playing Lady's Favor, nothing dealt.
func newTable(t *testing.T) *handplay.Table {
	t.Helper()
	tb, err := handplay.New(&handplay.NewInput{Rules: ladysFavor()})
	require.NoError(t, err)
	return tb
}

// opened deals the players in the order given and has each pay the stake, so
// the hand is open and the first seat is to act. It returns every event.
func opened(t *testing.T, tb *handplay.Table, stake int, players ...core.EntityID) []handplay.Event {
	t.Helper()
	d, err := tb.Deal(&handplay.DealInput{Players: players})
	require.NoError(t, err)
	events := d.Events
	for _, p := range players {
		out, err := tb.Paid(&handplay.PaidInput{Player: p, Amount: stake})
		require.NoError(t, err)
		events = append(events, out.Events...)
	}
	return events
}

// sitting plays a table a seat at a time, with the time moving on by itself.
type sitting struct {
	t   *testing.T
	tb  *handplay.Table
	now time.Time
}

func sit(t *testing.T, tb *handplay.Table) *sitting {
	return &sitting{t: t, tb: tb, now: t0}
}

// roll rolls the seat's unrolled dice with the faces (1 to 6) and shows them
// once the cup's three seconds are up; it returns the roll's events.
func (s *sitting) roll(p core.EntityID, faces ...int) []handplay.Event {
	s.t.Helper()
	out, err := s.tb.Move(&handplay.MoveInput{Player: p, Move: "roll", Faces: faces, At: s.now})
	require.NoError(s.t, err)
	s.now = s.now.Add(3 * time.Second)
	shown, err := s.tb.Move(&handplay.MoveInput{Player: p, Move: "show", At: s.now})
	require.NoError(s.t, err)
	return append(out.Events, shown.Events...)
}

// down rolls the seat's unrolled dice and leaves them in the cup.
func (s *sitting) down(p core.EntityID, faces ...int) {
	s.t.Helper()
	_, err := s.tb.Move(&handplay.MoveInput{Player: p, Move: "roll", Faces: faces, At: s.now})
	require.NoError(s.t, err)
}

// keep keeps the picked dice of the faces showing.
func (s *sitting) keep(p core.EntityID, picks ...int) []handplay.Event {
	s.t.Helper()
	out, err := s.tb.Move(&handplay.MoveInput{Player: p, Move: "keep", Picks: picks, At: s.now})
	require.NoError(s.t, err)
	return out.Events
}

func (s *sitting) fold(p core.EntityID) []handplay.Event {
	s.t.Helper()
	out, err := s.tb.Fold(&handplay.FoldInput{Player: p})
	require.NoError(s.t, err)
	return out.Events
}

// settle settles the ready hand.
func (s *sitting) settle() *handplay.SettleOutput {
	s.t.Helper()
	out, err := s.tb.Settle(&handplay.SettleInput{})
	require.NoError(s.t, err)
	return out
}

// all keeps the five dice of one roll, every one of them.
func (s *sitting) all(p core.EntityID, faces ...int) []handplay.Event {
	s.t.Helper()
	events := s.roll(p, faces...)
	return append(events, s.keep(p, 0, 1, 2, 3, 4)...)
}

func wait(t *testing.T, tb *handplay.Table) game.Wait {
	t.Helper()
	w, err := tb.Next()
	require.NoError(t, err)
	return w
}

func kinds(events []handplay.Event) []handplay.EventKind {
	var out []handplay.EventKind
	for _, e := range events {
		out = append(out, e.Kind)
	}
	return out
}
