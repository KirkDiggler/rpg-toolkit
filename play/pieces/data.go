// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces

import (
	"fmt"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// BoardData is the dynamic state of a Board: plain, JSON-serializable, no
// behavior. Rules are configuration and are never saved (R8).
type BoardData struct {
	Players []PlayerData
}

// PlayerData is one player's places, in the rules' order.
type PlayerData struct {
	Player core.EntityID
	Places []PlaceData
}

// PlaceData is one place's pieces and when a roll last filled it.
type PlaceData struct {
	Place    string
	Pieces   []Piece
	Filled   bool
	FilledAt time.Time
}

// ToData returns a copy of the board's state.
func (b *Board) ToData() BoardData {
	var d BoardData
	for _, id := range b.order {
		pd := PlayerData{Player: id}
		for _, rp := range b.rules.Places {
			pl := b.players[id].places[rp.ID]
			pd.Places = append(pd.Places, PlaceData{
				Place:    rp.ID,
				Pieces:   append([]Piece(nil), pl.pieces...),
				Filled:   pl.filled,
				FilledAt: pl.filledAt,
			})
		}
		d.Players = append(d.Players, pd)
	}
	return d
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidData, fmt.Sprintf(format, args...))
}

// LoadBoard rebuilds a board from data and the re-supplied rules. It refuses
// state no verb can produce (R9): an unknown or missing place, a piece of an
// unknown source or with a face out of range, a stamp without a fill, a
// repeated player, or pieces that do not add up to what each player started with.
func LoadBoard(data BoardData, rules Rules) (*Board, error) {
	if err := rules.validate(); err != nil {
		return nil, err
	}
	if len(data.Players) == 0 {
		return nil, invalid("no players")
	}
	b := newBoard(rules)
	want := map[string]int{}
	for _, h := range b.rules.Start {
		want[h.Source] += h.Count
	}
	for _, pd := range data.Players {
		if pd.Player == "" {
			return nil, invalid("zero player")
		}
		if _, dup := b.players[pd.Player]; dup {
			return nil, invalid("player %q is repeated", pd.Player)
		}
		if len(pd.Places) != len(b.rules.Places) {
			return nil, invalid("player %q has %d places, rules have %d", pd.Player, len(pd.Places), len(b.rules.Places))
		}
		ps := b.emptyPlayer()
		seen := map[string]bool{}
		got := map[string]int{}
		for _, pl := range pd.Places {
			st, ok := ps.places[pl.Place]
			if !ok || seen[pl.Place] {
				return nil, invalid("player %q place %q is unknown or repeated", pd.Player, pl.Place)
			}
			seen[pl.Place] = true
			if pl.Filled && pl.FilledAt.IsZero() {
				return nil, invalid("player %q place %q is marked filled with a zero fill time", pd.Player, pl.Place)
			}
			if !pl.Filled && !pl.FilledAt.IsZero() {
				return nil, invalid("player %q place %q has a fill time but was never filled", pd.Player, pl.Place)
			}
			for _, p := range pl.Pieces {
				if _, ok := b.sources[p.Source]; !ok {
					return nil, invalid("player %q place %q has a piece of unknown source %q", pd.Player, pl.Place, p.Source)
				}
				if p.Face != NoFace && !b.faceInRange(p.Source, p.Face) {
					return nil, invalid("player %q place %q has a piece with face %d out of range", pd.Player, pl.Place, p.Face)
				}
				got[p.Source]++
			}
			st.pieces = append([]Piece(nil), pl.Pieces...)
			st.filled, st.filledAt = pl.Filled, pl.FilledAt
		}
		for src, n := range want {
			if got[src] != n {
				return nil, invalid("player %q holds %d pieces of %q, started with %d", pd.Player, got[src], src, n)
			}
		}
		for src := range got {
			if _, ok := want[src]; !ok {
				return nil, invalid("player %q holds pieces of %q, which they never started with", pd.Player, src)
			}
		}
		b.players[pd.Player] = ps
		b.order = append(b.order, pd.Player)
	}
	return b, nil
}
