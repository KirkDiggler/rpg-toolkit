// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// NextHandInput is the input to NextHand. Players are the next hand's players.
type NextHandInput struct {
	Players []core.EntityID
}

// NextHandOutput is the result of NextHand.
type NextHandOutput struct {
	Milestones []Milestone
	Next       Wait
}

// NextHand starts the next hand (R28). It sets the hand's players, clears the
// folds, the once-per-hand marks and any finished go, resets every PerHand
// score to its Start for every player, and keeps every other score: a shared
// one as it is (the pot's remainder), a per-player one for a player who stays,
// started at Start for a new player and dropped for one who is not in the hand.
// It emits HandEnded then HandStarted, and enters the first step. It returns
// ErrNilInput; ErrNotNow unless the hand is over; and ErrBadPlayer for players
// that are empty, zero or repeated, as New refuses them.
func (g *Game) NextHand(input *NextHandInput) (*NextHandOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: NextHand", ErrNilInput)
	}
	if err := g.mustWaitOn("NextHand", WaitHand); err != nil {
		return nil, err
	}
	if err := vetPlayers(input.Players); err != nil {
		return nil, err
	}
	ended := g.hand
	g.hand++
	ms := []Milestone{{Kind: HandEnded, Amount: ended}, {Kind: HandStarted, Amount: g.hand}}
	old := g.per
	g.players = slices.Clone(input.Players)
	g.folded, g.made, g.over = nil, nil, nil
	g.per = map[string]map[core.EntityID]int{}
	for _, s := range g.def.Scores {
		if !s.PerPlayer {
			if s.PerHand {
				g.shared[s.Name] = s.Start
			}
			continue
		}
		g.per[s.Name] = map[core.EntityID]int{}
		for _, p := range g.players {
			v, kept := old[s.Name][p]
			if s.PerHand || !kept {
				v = s.Start
			}
			g.per[s.Name][p] = v
		}
	}
	g.at = []int{0}
	g.enter(&ms)
	g.progress(nil, &ms)
	return &NextHandOutput{Milestones: ms, Next: g.wait()}, nil
}

// EndHandInput is the input to EndHand.
type EndHandInput struct{}

// EndHandOutput is the result of EndHand.
type EndHandOutput struct {
	Milestones []Milestone
	Next       Wait
}

// EndHand ends the hand at once, without a settle (a table's call-off): the
// steps in progress end, innermost first, and an open ask is dropped. Scores
// stay, for the caller to undo with Add. It returns ErrNilInput and ErrNotNow
// when the hand is already over. A repeat never starts a hand.
func (g *Game) EndHand(input *EndHandInput) (*EndHandOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: EndHand", ErrNilInput)
	}
	if len(g.at) == 0 {
		return nil, fmt.Errorf("%w: EndHand needs a hand in progress, and the hand is over", ErrNotNow)
	}
	var ms []Milestone
	for n := len(g.at); n > 0; n-- {
		ms = append(ms, Milestone{Kind: StepEnded, At: slices.Clone(g.at[:n]), Word: g.stepAt(g.at[:n]).Word})
	}
	g.at, g.over, g.ask = nil, nil, nil
	g.reporting, g.reportMove = "", ""
	return &EndHandOutput{Milestones: ms, Next: g.wait()}, nil
}
