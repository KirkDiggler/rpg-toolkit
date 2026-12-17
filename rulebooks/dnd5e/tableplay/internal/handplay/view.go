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
// host only and shows every cup. What one viewer may see is ViewFor.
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
		s, err := t.seat(p, over, v.Ready)
		if err != nil {
			return nil, err
		}
		v.Seats = append(v.Seats, *s)
	}
	return v, nil
}

func (t *Table) seat(p core.EntityID, over []core.EntityID, ready bool) (*SeatView, error) {
	if t.board == nil { // no pieces: a seat is whether its go is over
		done, err := t.done(p, over)
		if err != nil {
			return nil, err
		}
		return &SeatView{Seat: p, Done: done}, nil
	}
	kept, err := t.faces(p, t.rules.Kept)
	if err != nil {
		return nil, err
	}
	s := &SeatView{Seat: p, Kept: kept}
	shown := t.shownPlaces()
	if ready { // the dice game cleared the faces showing when the hand becomes ready
		shown = nil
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
	switch kind := waitOf(t.game).Kind; {
	case turnsRunning(kind):
		// the game's list is of goes over only while goes are played: while the
		// stakes are paid it lists who has paid.
		return slices.Contains(over, p), nil
	case kind != game.WaitSettle:
		return false, nil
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
		case game.TestBelow:
			score, err := t.game.Score(&game.ScoreInput{Name: test.Count, Player: p})
			if err != nil {
				return false, leave("Hand", err)
			}
			ok = score < test.N
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}

// ViewForInput is the input to ViewFor. A viewer need not be seated.
type ViewForInput struct {
	Viewer core.EntityID
}

// HandSight is the open hand as one viewer may see it.
type HandSight struct {
	Pot    int
	Active core.EntityID
	Ready  bool
	Seats  []SeatSight
}

// SeatSight is one seat as one viewer may see it. Kept and Rolled hold faces
// (counting from 1) only of places the viewer may see; Hidden counts the pieces
// of Kept and Rolled places the viewer may not, so a hidden die is a count and
// never a face. Total is zero when the kept dice are not the viewer's to see.
type SeatSight struct {
	Seat   core.EntityID
	Kept   []int
	Rolled []int
	Hidden int
	Done   bool
	Total  int
}

// ViewFor returns the open hand as the viewer may see it, built over the
// pieces' own view: a seat sees its own cup's faces and only a count of another
// seat's, and a place everyone may see is shown to all. Hand is the whole truth
// for the host. It returns ErrNilInput, ErrNotNow unless a hand is open, and
// the pieces' refusal of a zero viewer.
func (t *Table) ViewFor(in *ViewForInput) (*HandSight, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: ViewFor", ErrNilInput)
	}
	if err := t.needHand("ViewFor"); err != nil {
		return nil, err
	}
	host, err := t.Hand()
	if err != nil {
		return nil, err
	}
	if t.board == nil { // no pieces: nothing is hidden, and nothing is shown
		if in.Viewer == "" {
			return nil, fmt.Errorf("ViewFor: %w: zero viewer", pieces.ErrBadPlayer)
		}
		out := &HandSight{Pot: host.Pot, Active: host.Active, Ready: host.Ready}
		for _, hs := range host.Seats {
			out.Seats = append(out.Seats, SeatSight{Seat: hs.Seat, Done: hs.Done})
		}
		return out, nil
	}
	seen, err := t.board.ViewFor(&pieces.ViewForInput{Viewer: in.Viewer})
	if err != nil {
		return nil, fmt.Errorf("ViewFor: %w", err)
	}
	places := map[core.EntityID]map[string]pieces.PlaceView{}
	for _, pv := range seen.Players {
		m := map[string]pieces.PlaceView{}
		for _, pl := range pv.Places {
			m[pl.Place] = pl
		}
		places[pv.Player] = m
	}
	out := &HandSight{Pot: host.Pot, Active: host.Active, Ready: host.Ready}
	for _, hs := range host.Seats {
		sight := SeatSight{Seat: hs.Seat, Done: hs.Done}
		mine := places[hs.Seat]
		kept := mine[t.rules.Kept]
		if kept.Pieces != nil || kept.Count == 0 {
			sight.Kept = faceList(kept.Pieces)
			sight.Total = hs.Total
		} else {
			sight.Hidden += kept.Count
		}
		if !host.Ready {
			for _, place := range t.shownPlaces() {
				pl := mine[place]
				if pl.Pieces != nil || pl.Count == 0 {
					sight.Rolled = append(sight.Rolled, faceList(pl.Pieces)...)
				} else {
					sight.Hidden += pl.Count
				}
			}
		}
		out.Seats = append(out.Seats, sight)
	}
	return out, nil
}

// shownPlaces are the places a roll or a reveal puts pieces in, other than Kept.
func (t *Table) shownPlaces() []string {
	var shown []string
	for _, v := range t.rules.Verbs {
		if (v.Verb == VerbRoll || v.Verb == VerbReveal) && !slices.Contains(shown, v.To) && v.To != t.rules.Kept {
			shown = append(shown, v.To)
		}
	}
	return shown
}

func faceList(held []pieces.Piece) []int {
	var out []int
	for _, pc := range held {
		out = append(out, pc.Face+1)
	}
	return out
}
