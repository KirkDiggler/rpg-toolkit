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
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
}

// NextHand starts the next hand (R28). It sets the hand's players, clears the
// folds, the once-per-hand marks, the answers' edges and order and any finished go, resets every PerHand
// score to its Start for everyone who has sat at the game, and keeps every other
// score (R28): a shared one as it is (the pot's remainder), and a per-player one
// for everyone, including a player sitting this hand out, who finds it when
// dealt back in. A player new to the game starts at Start.
// It emits HandEnded (not for a table's first hand) then HandStarted, and enters the first step. It returns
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
	before := g.left()
	ended := g.hand
	g.hand++
	ms := []Milestone{{Kind: HandStarted, Amount: g.hand}}
	if ended > 0 { // a table's first hand follows no hand
		ms = slices.Insert(ms, 0, Milestone{Kind: HandEnded, Amount: ended})
	}
	g.players = slices.Clone(input.Players)
	for _, p := range g.players {
		if !slices.Contains(g.seated, p) {
			g.seated = append(g.seated, p)
		}
	}
	g.folded, g.made, g.over, g.answered = nil, nil, nil, nil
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
	return &NextHandOutput{Milestones: ms, Requested: g.requested(before, ms), Next: g.wait()}, nil
}

// EndHandInput is the input to EndHand.
type EndHandInput struct{}

// EndHandOutput is the result of EndHand.
type EndHandOutput struct {
	Milestones []Milestone
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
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
	before := g.left()
	var ms []Milestone
	if g.ask != nil {
		ms = append(ms, Milestone{Kind: AskCancelled, Player: g.ask.Player, Move: g.ask.Move, Key: g.ask.Key})
	}
	g.endSteps(&ms)
	return &EndHandOutput{Milestones: ms, Requested: g.requested(before, ms), Next: g.wait()}, nil
}

// SeatInput is the input to Seat.
type SeatInput struct {
	Player core.EntityID
}

// SeatOutput is the result of Seat.
type SeatOutput struct {
	Milestones []Milestone
	Next       Wait
}

// Seat sits a player at the game with no hand open: they join the seated, with
// every per-player score at its Start, and keep what is done to those scores
// until a hand deals them in. Seating is not dealing in: Players does not
// change, and NextHand still names who plays. It returns ErrNilInput;
// ErrNotNow unless the hand is over (or none has begun), naming both waits;
// and ErrBadPlayer for the zero ID and for a player already seated, who keeps
// their scores.
func (g *Game) Seat(input *SeatInput) (*SeatOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Seat", ErrNilInput)
	}
	if err := g.mustWaitOn("Seat", WaitHand); err != nil {
		return nil, err
	}
	switch p := input.Player; {
	case p == "":
		return nil, fmt.Errorf("%w: the zero ID cannot be seated", ErrBadPlayer)
	case slices.Contains(g.seated, p):
		return nil, fmt.Errorf("%w: %s is already seated", ErrBadPlayer, p)
	}
	g.seatNew(input.Player)
	return &SeatOutput{Milestones: []Milestone{{Kind: PlayerSeated, Player: input.Player}}, Next: g.wait()}, nil
}

// seatNew seats a player who has not sat, every per-player score at its Start.
func (g *Game) seatNew(p core.EntityID) {
	g.seated = append(g.seated, p)
	for _, s := range g.def.Scores {
		if s.PerPlayer {
			g.per[s.Name][p] = s.Start
		}
	}
}

// scoresHold reports whether every score test holds as the scores stand now; a
// per-player score is read for p.
func (g *Game) scoresHold(tests []Test, p core.EntityID) bool {
	for _, t := range tests {
		if ok, _ := g.holds(t, p, nil); !ok {
			return false
		}
	}
	return true
}

// requested hands back the requests the definition's effects make for the
// milestones a verb caused, in causal order, then the order the effects are
// written. before is who was in when the verb began. EveryoneIn is read at each
// moment: a player put out is in for the milestones before their PlayerFolded and
// out from it, and a hand's lineup is the one that hand has (HandEnded is read
// before NextHand's players and HandStarted after). A request is a copy.
func (g *Game) requested(before []core.EntityID, ms []Milestone) []Requested {
	var out []Requested
	in := slices.Clone(before)
	for _, m := range ms {
		switch m.Kind {
		case HandStarted:
			in = g.left()
		case PlayerFolded:
			in = slices.DeleteFunc(in, func(p core.EntityID) bool { return p == m.Player })
		}
		for _, e := range g.def.On {
			if e.Moment != m.Kind || (e.Move != "" && e.Move != m.Move) {
				continue
			}
			players := []core.EntityID{m.Player}
			if e.To == EveryoneIn {
				players = in
			}
			for _, p := range players {
				if p == "" {
					continue // a moment with no player asks nothing of the_player
				}
				if !g.scoresHold(e.When, p) {
					continue
				}
				out = append(out, Requested{Player: p, Request: e.Request.clone()})
			}
		}
	}
	return out
}
