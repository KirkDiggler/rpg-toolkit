// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// PiecesInput names one player's place.
type PiecesInput struct {
	Player core.EntityID
	Place  string
}

// Pieces returns the whole truth of a place: every piece and its face, whatever
// the place's Seen rule. It is for the host, never for a viewer.
func (b *Board) Pieces(in *PiecesInput) ([]Piece, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	ps, err := b.player(in.Player)
	if err != nil {
		return nil, err
	}
	pl, err := b.place(ps, in.Place)
	if err != nil {
		return nil, err
	}
	return append([]Piece{}, pl.pieces...), nil
}

// ViewForInput names who is looking. A viewer need not be a player.
type ViewForInput struct{ Viewer core.EntityID }

// View is what one viewer is allowed to see of the whole board.
type View struct{ Players []PlayerView }

// PlayerView is one player's places, as a viewer sees them.
type PlayerView struct {
	Player core.EntityID
	Places []PlaceView
}

// PlaceView is a place as a viewer sees it: always the count, and the pieces
// only when the place's Seen rule shows them to this viewer.
type PlaceView struct {
	Place  string
	Count  int
	Pieces []Piece // nil when the viewer may not see them
}

// ViewFor returns the board as the viewer may see it. Pieces is nil unless
// the place is SeenEveryone, or SeenOwner and the viewer is its owner, and
// is always nil for a CountOnly place.
func (b *Board) ViewFor(in *ViewForInput) (View, error) {
	if in == nil {
		return View{}, ErrNilInput
	}
	if in.Viewer == "" {
		return View{}, fmt.Errorf("%w: zero viewer", ErrBadPlayer)
	}
	var v View
	for _, id := range b.order {
		pv := PlayerView{Player: id}
		for _, rp := range b.rules.Places {
			held := b.players[id].places[rp.ID].pieces
			plv := PlaceView{Place: rp.ID, Count: len(held)}
			shown := rp.Seen == SeenEveryone || (rp.Seen == SeenOwner && in.Viewer == id)
			if shown && !rp.CountOnly {
				plv.Pieces = append([]Piece{}, held...)
			}
			pv.Places = append(pv.Places, plv)
		}
		v.Players = append(v.Players, pv)
	}
	return v, nil
}

// SumInput names one player's place.
type SumInput struct {
	Player core.EntityID
	Place  string
}

// Sum adds the stated Value of each piece's face. A piece with no face is
// refused: there is no default value.
func (b *Board) Sum(in *SumInput) (int, error) {
	if in == nil {
		return 0, ErrNilInput
	}
	ps, err := b.player(in.Player)
	if err != nil {
		return 0, err
	}
	pl, err := b.place(ps, in.Place)
	if err != nil {
		return 0, err
	}
	total := 0
	for i, p := range pl.pieces {
		if !b.faceInRange(p.Source, p.Face) {
			return 0, fmt.Errorf("%w: piece %d of %q has no face", ErrBadFace, i, in.Place)
		}
		total += b.sources[p.Source].Faces[p.Face].Value
	}
	return total, nil
}
