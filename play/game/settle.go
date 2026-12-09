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
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Winners   []core.EntityID
	Shares    []Share
	Carry     int
	Next      Wait
}

// Settle splits the settle step's From score. One player left wins all of it;
// otherwise (nobody left is a hand over at once, never a settle); the winners are the players with the best
// total by the winner rule, each paid pot / winners, and the remainder stays in
// From as the carry, so shares plus carry equal the pot and the next hand's
// stakes join it. Winners come in the order players were given. It returns
// ErrNilInput; ErrNotNow unless the game waits on the settle (wrapping
// ErrWaiting while an ask is open); ErrNotInGame for a total of a player who is
// not in; and ErrInvalidData for a player in without a total.
func (g *Game) Settle(input *SettleInput) (*SettleOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Settle", ErrNilInput)
	}
	if err := g.mustWaitOn("Settle", WaitSettle); err != nil {
		return nil, err
	}
	before := g.left()
	from := g.step().From
	pot := g.shared[from]
	in := g.left()
	out := &SettleOutput{}

	switch len(in) {
	case 0:
		return nil, fmt.Errorf("%w: nobody is in the game, which the runner never leaves at a settle", ErrInvalidData)
	case 1:
		out.Winners = []core.EntityID{in[0]}
		out.Shares = []Share{{Player: in[0], Amount: pot}}
	default:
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
	g.shared[from] = out.Carry
	g.leave(nil, &out.Milestones)
	g.progress(nil, &out.Milestones)
	out.Requested = g.requested(before, out.Milestones)
	out.Next = g.wait()
	return out, nil
}
