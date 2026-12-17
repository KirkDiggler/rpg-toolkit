// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import (
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// SeatInput is the input to Seat.
type SeatInput struct {
	Player core.EntityID
}

// Seat sits a player at the game with no hand open, so the game holds every
// per-player score for him (at its start) before he is first dealt in. With no
// game yet it makes one, as the first Deal does. A player the game already
// holds is no error here: he keeps his scores. It returns ErrNilInput; ErrNotNow
// while a hand is open; and the game's refusal of the zero ID.
func (t *Table) Seat(in *SeatInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Seat", ErrNilInput)
	}
	if t.turn != nil {
		return nil, notNow("Seat needs the hand over, and a hand is open")
	}
	return t.run("Seat", false, func(*[]Event) error {
		if t.game == nil {
			g, err := game.NewTable(&game.NewTableInput{Definition: t.rules.playDef()})
			if err != nil {
				return leave("Seat", err)
			}
			t.game = g
		}
		if _, err := t.game.Seat(&game.SeatInput{Player: in.Player}); err != nil {
			if errors.Is(err, game.ErrBadPlayer) && in.Player != "" {
				return nil // already seated: he keeps his scores
			}
			return leave("Seat", err)
		}
		return nil
	})
}
