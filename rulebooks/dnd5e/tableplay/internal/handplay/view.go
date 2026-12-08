// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
)

// HandView is a deep copy of the open hand, the whole truth: it is for the
// layer above, never for a viewer, and shows every cup.
type HandView struct {
	Pot    int
	Active core.EntityID // zero while the stakes are paid and when the hand is ready
	Ready  bool          // the game waits on the settle
	Seats  []SeatView    // the seats still in, in play order
}

// SeatView is a deep copy of one seat in the open hand. Faces count from 1.
type SeatView struct {
	Seat   core.EntityID
	Kept   []int
	Rolled []int // the cup, then what is showing
	Done   bool  // the seat's go is over
	Total  int   // the kept faces' stated values
}

// Hand returns the open hand, or ErrNotNow between hands.
func (t *Table) Hand() (*HandView, error) {
	if err := t.needHand("Hand"); err != nil {
		return nil, err
	}
	pot, err := t.potNow()
	if err != nil {
		return nil, err
	}
	v := &HandView{Pot: pot, Active: t.active(), Ready: waitOf(t.game).Kind == game.WaitSettle}
	order, err := t.turn.Order()
	if err != nil {
		return nil, fmt.Errorf("Hand: %w", err)
	}
	over := t.game.ToData().Over
	for _, p := range order {
		s, err := t.seat(p, over)
		if err != nil {
			return nil, err
		}
		v.Seats = append(v.Seats, *s)
	}
	return v, nil
}

func (t *Table) seat(p core.EntityID, over []core.EntityID) (*SeatView, error) {
	kept, err := t.faces(p, t.rules.Kept)
	if err != nil {
		return nil, err
	}
	s := &SeatView{Seat: p, Kept: kept}
	var shown []string
	for _, v := range t.rules.Verbs {
		if (v.Verb == VerbRoll || v.Verb == VerbReveal) && !slices.Contains(shown, v.To) && v.To != t.rules.Kept {
			shown = append(shown, v.To)
		}
	}
	for _, place := range shown {
		faces, err := t.faces(p, place)
		if err != nil {
			return nil, err
		}
		s.Rolled = append(s.Rolled, faces...)
	}
	if s.Total, err = t.board.Sum(&pieces.SumInput{Player: p, Place: t.rules.Kept}); err != nil {
		return nil, fmt.Errorf("Hand: total of %s: %w", p, err)
	}
	if s.Done, err = t.done(p, over); err != nil {
		return nil, err
	}
	return s, nil
}

// faces are the faces of a place's pieces, counting from 1.
func (t *Table) faces(p core.EntityID, place string) ([]int, error) {
	held, err := t.board.Pieces(&pieces.PiecesInput{Player: p, Place: place})
	if err != nil {
		return nil, fmt.Errorf("Hand: %w", err)
	}
	var out []int
	for _, pc := range held {
		out = append(out, pc.Face+1)
	}
	return out, nil
}

// done reports a go that is over: the game says so while the go is being
// played, and the step's Done tests say so once the game has moved on to the
// settle and no longer lists who finished.
func (t *Table) done(p core.EntityID, over []core.EntityID) (bool, error) {
	if slices.Contains(over, p) {
		return true, nil
	}
	tests := doneTests(t.rules.Play.Steps)
	if len(tests) == 0 {
		return false, nil
	}
	counts, err := t.counts(p)
	if err != nil {
		return false, err
	}
	for _, test := range tests {
		n := counts[test.Count]
		var ok bool
		switch test.Kind {
		case game.TestHolds:
			ok = n == test.N
		case game.TestEmpty:
			ok = n == 0
		case game.TestNotEmpty:
			ok = n > 0
		case game.TestReaches:
			score, err := t.game.Score(&game.ScoreInput{Name: test.Count, Player: p})
			if err != nil {
				return false, leave("Hand", err)
			}
			ok = score >= test.N
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}
