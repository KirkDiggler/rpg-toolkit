// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// SettleInput is the input to Settle. Totals holds one total for each player
// still in; the rulebook or the pieces kit works them out, the game only ranks
// them. Totals is ignored when one player or none is left.
type SettleInput struct {
	Totals map[core.EntityID]int
}

// Share is coins owed to one player.
type Share struct {
	Player core.EntityID `json:"player"`
	Amount int           `json:"amount"`
}

// SettleOutput is the result of Settle.
type SettleOutput struct {
	Milestones []Milestone
	Winners    []core.EntityID
	Shares     []Share
	Carry      int
}

// Settle pays out the pot. One player left wins the whole pot; no player left
// carries it; otherwise the winners are the players with the best total by the
// winner rule, each paid pot / winners, and the remainder is the carry, so
// shares plus carry equal the pot. Winners come in the order players were
// given. The pot score becomes 0 and the carry score, if the definition names
// one, becomes the carry. It returns ErrNilInput; ErrWaiting while an ask is
// open; ErrBadDefinition when no pot is named, or, with two or more left, no
// winner or tie rule; ErrNotInGame for a total of a player who is not in; and
// ErrInvalidData for a player in without a total.
func (g *Game) Settle(input *SettleInput) (*SettleOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Settle", ErrNilInput)
	}
	if g.ask != nil {
		return nil, fmt.Errorf("%w: %q is open", ErrWaiting, g.ask.Key)
	}
	if g.def.Pot == "" {
		return nil, fmt.Errorf("%w: the game names no pot", ErrBadDefinition)
	}
	pot := g.shared[g.def.Pot]
	in := g.left()
	out := &SettleOutput{}

	switch len(in) {
	case 0:
		out.Carry = pot
	case 1:
		out.Winners = []core.EntityID{in[0]}
		out.Shares = []Share{{Player: in[0], Amount: pot}}
	default:
		if g.def.Winner == "" || g.def.Tie == "" {
			return nil, fmt.Errorf("%w: the game names no winner or tie rule", ErrBadDefinition)
		}
		for p := range input.Totals {
			if !g.isIn(p) {
				return nil, fmt.Errorf("%w: %s has no total to settle", ErrNotInGame, p)
			}
		}
		for _, p := range in {
			if _, ok := input.Totals[p]; !ok {
				return nil, fmt.Errorf("%w: %s has no total", ErrInvalidData, p)
			}
		}
		best := input.Totals[in[0]]
		for _, p := range in {
			t := input.Totals[p]
			if (g.def.Winner == WinLowest && t < best) || (g.def.Winner == WinHighest && t > best) {
				best = t
			}
		}
		for _, p := range in {
			if input.Totals[p] == best {
				out.Winners = append(out.Winners, p)
			}
		}
		share := pot / len(out.Winners)
		out.Carry = pot % len(out.Winners)
		for _, w := range out.Winners {
			out.Shares = append(out.Shares, Share{Player: w, Amount: share})
		}
	}

	for _, s := range out.Shares {
		out.Milestones = append(out.Milestones, Milestone{Kind: Paid, Player: s.Player, Amount: s.Amount})
	}
	out.Milestones = append(out.Milestones, Milestone{Kind: Settled, Amount: out.Carry})
	g.shared[g.def.Pot] = 0
	if g.def.Carry != "" {
		g.shared[g.def.Carry] = out.Carry
	}
	return out, nil
}
