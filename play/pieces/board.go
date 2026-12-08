// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces

import (
	"fmt"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// NoFace is the face of a piece that has not been rolled or set.
const NoFace = -1

// Piece is one piece: the source it came from and which of that source's faces it shows.
type Piece struct {
	Source string
	Face   int // index into the source's Faces, or NoFace
}

type placeState struct {
	pieces   []Piece
	filled   bool
	filledAt time.Time
}

type playerState struct {
	places map[string]*placeState
}

func (p *playerState) clone() *playerState {
	out := &playerState{places: make(map[string]*placeState, len(p.places))}
	for id, pl := range p.places {
		c := *pl
		c.pieces = append([]Piece(nil), pl.pieces...)
		out.places[id] = &c
	}
	return out
}

// Board is the pieces of every player in every place. Not safe for concurrent use (R10).
type Board struct {
	rules   Rules
	order   []core.EntityID
	players map[core.EntityID]*playerState
	sources map[string]Source
	places  map[string]Place
}

// NewInput is the rules and the players of a new board.
type NewInput struct {
	Rules   Rules
	Players []core.EntityID
}

func newBoard(rules Rules) *Board {
	b := &Board{
		rules:   rules.clone(),
		players: map[core.EntityID]*playerState{},
		sources: map[string]Source{},
		places:  map[string]Place{},
	}
	for _, s := range b.rules.Sources {
		b.sources[s.ID] = s
	}
	for _, p := range b.rules.Places {
		b.places[p.ID] = p
	}
	return b
}

func (b *Board) emptyPlayer() *playerState {
	ps := &playerState{places: make(map[string]*placeState, len(b.rules.Places))}
	for _, pl := range b.rules.Places {
		ps.places[pl.ID] = &placeState{}
	}
	return ps
}

// New returns a board where every player holds the rules' Start, faceless.
func New(in *NewInput) (*Board, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if err := in.Rules.validate(); err != nil {
		return nil, err
	}
	if len(in.Players) == 0 {
		return nil, fmt.Errorf("%w: no players", ErrBadPlayer)
	}
	b := newBoard(in.Rules)
	for _, id := range in.Players {
		if id == "" {
			return nil, fmt.Errorf("%w: zero player", ErrBadPlayer)
		}
		if _, dup := b.players[id]; dup {
			return nil, fmt.Errorf("%w: %q is repeated", ErrBadPlayer, id)
		}
		ps := b.emptyPlayer()
		for _, h := range b.rules.Start {
			for i := 0; i < h.Count; i++ {
				pl := ps.places[h.Place]
				pl.pieces = append(pl.pieces, Piece{Source: h.Source, Face: NoFace})
			}
		}
		b.players[id] = ps
		b.order = append(b.order, id)
	}
	return b, nil
}

func (b *Board) player(id core.EntityID) (*playerState, error) {
	ps, ok := b.players[id]
	if !ok {
		return nil, fmt.Errorf("%w: %q is not on the board", ErrBadPlayer, id)
	}
	return ps, nil
}

func (b *Board) place(ps *playerState, id string) (*placeState, error) {
	pl, ok := ps.places[id]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrBadPlace, id)
	}
	return pl, nil
}

// faceInRange reports whether face indexes a face of the piece's source.
func (b *Board) faceInRange(source string, face int) bool {
	return face >= 0 && face < len(b.sources[source].Faces)
}
