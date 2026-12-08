// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces

import (
	"fmt"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// RollInput moves every piece in the From places to To, in order, and gives
// piece i the face Faces[i]. At stamps To as filled.
type RollInput struct {
	Player core.EntityID
	From   []string
	To     string
	Faces  []int
	At     time.Time
}

// RollOutput is what a roll caused.
type RollOutput struct{ Milestones []Milestone }

// Roll takes every face from the caller (R7) and is atomic (R5).
func (b *Board) Roll(in *RollInput) (*RollOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	cur, err := b.player(in.Player)
	if err != nil {
		return nil, err
	}
	ps := cur.clone()
	to, err := b.place(ps, in.To)
	if err != nil {
		return nil, err
	}
	var moving []Piece
	for _, id := range in.From {
		from, err := b.place(ps, id)
		if err != nil {
			return nil, err
		}
		moving = append(moving, from.pieces...)
		from.pieces = nil
	}
	if len(in.Faces) != len(moving) {
		return nil, fmt.Errorf("%w: %d faces for %d pieces", ErrBadFaces, len(in.Faces), len(moving))
	}
	for i := range moving {
		if !b.faceInRange(moving[i].Source, in.Faces[i]) {
			return nil, fmt.Errorf("%w: face %d of piece %d (source %q)", ErrBadFace, in.Faces[i], i, moving[i].Source)
		}
		moving[i].Face = in.Faces[i]
	}
	to.pieces = append(to.pieces, moving...)
	to.filled, to.filledAt = true, in.At
	b.players[in.Player] = ps
	return &RollOutput{Milestones: []Milestone{{Kind: Rolled, Player: in.Player, Place: in.To, Faces: append([]int(nil), in.Faces...)}}}, nil
}

// RevealInput moves every piece in From to To, no sooner than From's
// ShownAfterSeconds after a roll filled it.
type RevealInput struct {
	Player   core.EntityID
	From, To string
	At       time.Time
}

// RevealOutput is what a reveal caused.
type RevealOutput struct{ Milestones []Milestone }

// Reveal reads no clock: At is handed in (R6).
func (b *Board) Reveal(in *RevealInput) (*RevealOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	cur, err := b.player(in.Player)
	if err != nil {
		return nil, err
	}
	ps := cur.clone()
	from, err := b.place(ps, in.From)
	if err != nil {
		return nil, err
	}
	to, err := b.place(ps, in.To)
	if err != nil {
		return nil, err
	}
	if from.filled {
		ready := from.filledAt.Add(time.Duration(b.places[in.From].ShownAfterSeconds) * time.Second)
		if in.At.Before(ready) {
			return nil, fmt.Errorf("%w: %q is shown at %s", ErrTooSoon, in.From, ready.Format(time.RFC3339))
		}
	}
	moving := from.pieces
	from.pieces = nil
	to.pieces = append(to.pieces, moving...)
	b.players[in.Player] = ps
	return &RevealOutput{Milestones: []Milestone{{Kind: Revealed, Player: in.Player, Place: in.To}}}, nil
}

// MoveInput sends the picked pieces of From to To in pick order, and the
// unpicked to Rest when it is set.
type MoveInput struct {
	Player   core.EntityID
	From, To string
	Picks    []int
	Rest     string
}

// MoveOutput is what a move caused.
type MoveOutput struct{ Milestones []Milestone }

// Move is atomic (R5).
func (b *Board) Move(in *MoveInput) (*MoveOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	cur, err := b.player(in.Player)
	if err != nil {
		return nil, err
	}
	ps := cur.clone()
	from, err := b.place(ps, in.From)
	if err != nil {
		return nil, err
	}
	to, err := b.place(ps, in.To)
	if err != nil {
		return nil, err
	}
	var rest *placeState
	if in.Rest != "" {
		if rest, err = b.place(ps, in.Rest); err != nil {
			return nil, err
		}
	}
	picked := make([]bool, len(from.pieces))
	var moving []Piece
	for _, i := range in.Picks {
		if i < 0 || i >= len(from.pieces) || picked[i] {
			return nil, fmt.Errorf("%w: %d of %d pieces in %q", ErrBadPick, i, len(from.pieces), in.From)
		}
		picked[i] = true
		moving = append(moving, from.pieces[i])
	}
	var left []Piece
	for i, p := range from.pieces {
		if !picked[i] {
			left = append(left, p)
		}
	}
	from.pieces = left
	to.pieces = append(to.pieces, moving...)
	if rest != nil {
		rest.pieces = append(rest.pieces, from.pieces...)
		from.pieces = nil
	}
	b.players[in.Player] = ps
	return &MoveOutput{Milestones: []Milestone{{Kind: Moved, Player: in.Player, Place: in.To}}}, nil
}

// TurnInput changes the face of the piece at Index in Place to Face.
type TurnInput struct {
	Player core.EntityID
	Place  string
	Index  int
	Face   int
}

// TurnOutput is what a turn caused and the face the piece had.
type TurnOutput struct {
	Milestones []Milestone
	From       int
}

// Turn changes one face and reports the old one; whether that was allowed or
// noticed is not this module's.
func (b *Board) Turn(in *TurnInput) (*TurnOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	cur, err := b.player(in.Player)
	if err != nil {
		return nil, err
	}
	pl, err := b.place(cur, in.Place)
	if err != nil {
		return nil, err
	}
	if in.Index < 0 || in.Index >= len(pl.pieces) {
		return nil, fmt.Errorf("%w: %d of %d pieces in %q", ErrBadPick, in.Index, len(pl.pieces), in.Place)
	}
	piece := &pl.pieces[in.Index]
	if !b.faceInRange(piece.Source, in.Face) {
		return nil, fmt.Errorf("%w: face %d (source %q)", ErrBadFace, in.Face, piece.Source)
	}
	old := piece.Face
	piece.Face = in.Face
	return &TurnOutput{
		From:       old,
		Milestones: []Milestone{{Kind: Turned, Player: in.Player, Place: in.Place, Faces: []int{old, in.Face}}},
	}, nil
}
