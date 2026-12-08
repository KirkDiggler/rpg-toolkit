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
// score to its Start for everyone who has sat at the game, and keeps every other
// score (R28): a shared one as it is (the pot's remainder), and a per-player one
// for everyone, including a player sitting this hand out, who finds it when
// dealt back in. A player new to the game starts at Start.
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
	g.players = slices.Clone(input.Players)
	for _, p := range g.players {
		if !slices.Contains(g.seated, p) {
			g.seated = append(g.seated, p)
		}
	}
	g.folded, g.made, g.over = nil, nil, nil
	for _, s := range g.def.Scores {
		if !s.PerPlayer {
			if s.PerHand {
				g.shared[s.Name] = s.Start
			}
			continue
		}
		for _, p := range g.seated {
			if _, kept := g.per[s.Name][p]; s.PerHand || !kept {
				g.per[s.Name][p] = s.Start
			}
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
// steps in progress end, innermost first, and an open ask is dropped
// (AskCancelled, so the caller knows the roll is moot). Scores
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
	if g.ask != nil {
		ms = append(ms, Milestone{Kind: AskCancelled, Player: g.ask.Player, Move: g.ask.Move, Key: g.ask.Key})
	}
	g.endSteps(&ms)
	return &EndHandOutput{Milestones: ms, Next: g.wait()}, nil
}
