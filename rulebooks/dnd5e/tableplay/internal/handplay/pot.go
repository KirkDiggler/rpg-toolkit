// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// AddToPotInput is the input to AddToPot.
type AddToPotInput struct {
	Amount int
}

// AddToPot puts coins the caller gives (a fine) into the open hand's pot,
// through the game's own score. The table never learns where they came from.
// It returns ErrNilInput, ErrNotNow unless a hand is open, and ErrBadAmount
// unless Amount is at least 1; a refusal changes nothing.
func (t *Table) AddToPot(in *AddToPotInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: AddToPot", ErrNilInput)
	}
	if err := t.needHand("AddToPot"); err != nil {
		return nil, err
	}
	if in.Amount < 1 {
		return nil, fmt.Errorf("%w: %d is below 1", ErrBadAmount, in.Amount)
	}
	return t.run("AddToPot", false, func(events *[]Event) error {
		added, err := t.game.Add(&game.AddInput{Score: t.pot, Amount: in.Amount})
		if err != nil {
			return leave("AddToPot", err)
		}
		t.collect(added.Requested)
		*events = append(*events, Event{Kind: PotAdded, Amount: in.Amount})
		return nil
	})
}

// TakeFromPotInput is the input to TakeFromPot.
type TakeFromPotInput struct {
	Amount int
}

// TakeFromPot takes coins out of the open hand's pot (an award) and reports
// them; the caller moves them wherever they go. The pot may be emptied. It
// returns ErrNilInput, ErrNotNow unless a hand is open, and ErrBadAmount when
// Amount is below 1 or more than the pot holds, naming both; a refusal changes
// nothing.
func (t *Table) TakeFromPot(in *TakeFromPotInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: TakeFromPot", ErrNilInput)
	}
	if err := t.needHand("TakeFromPot"); err != nil {
		return nil, err
	}
	return t.run("TakeFromPot", false, func(events *[]Event) error {
		held, err := t.potNow()
		if err != nil {
			return err
		}
		if in.Amount < 1 || in.Amount > held {
			return fmt.Errorf("%w: %d from a pot of %d", ErrBadAmount, in.Amount, held)
		}
		added, err := t.game.Add(&game.AddInput{Score: t.pot, Amount: -in.Amount})
		if err != nil {
			return leave("TakeFromPot", err)
		}
		t.collect(added.Requested)
		*events = append(*events, Event{Kind: PotTaken, Amount: in.Amount})
		return nil
	})
}

// CallOffInput is the input to CallOff. Stake is the caller's word for what each
// seat paid in: the game keeps a pot, not each payment, so the caller passes the
// table's one stake. A wrong stake cannot create or lose coins, because the
// returns plus the carry always equal the pot and neither is ever negative, but
// it moves coins between the refunds and the carry.
type CallOffInput struct {
	Stake int
}

// Payout is coins owed to one seat.
type Payout struct {
	Seat   core.EntityID
	Amount int
}

// CallOffOutput is the result of CallOff.
type CallOffOutput struct {
	Events  []Event
	Returns []Payout // one per seat dealt in, a folded seat included, in play order
	Carry   int      // what the shares left behind, now in the pot for the next hand
	Next    game.Wait
	// Requested is what the game's effects asked for when the hand ended.
	Requested []game.Requested
}

// CallOff closes the open hand with no winner. Every seat dealt in, a folded
// seat included, is returned an equal share of the pot, capped at the stake:
// min(Stake, pot / seats dealt in), rounded down. Whatever the shares leave stays
// in the pot as the carry, so Returns plus Carry equal the pot. The game's
// steps end, and the board and the clock go. While the stakes are still due only
// the seats that have paid are returned one, and the rest of the pot is the carry. It returns ErrNilInput, ErrNotNow
// unless a hand is open, and ErrBadAmount unless Stake is at least 1 (a game that
// names no pot has none: its Stake must be 0, and no coin is returned); a refusal
// changes nothing.
func (t *Table) CallOff(in *CallOffInput) (*CallOffOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: CallOff", ErrNilInput)
	}
	if err := t.needHand("CallOff"); err != nil {
		return nil, err
	}
	var out *CallOffOutput
	ran, err := t.run("CallOff", false, func(events *[]Event) error {
		// a game with no pot has no stake to return: its stake is 0, and no coin moves
		if in.Stake < 0 || (in.Stake == 0 && t.pot != "") {
			return fmt.Errorf("%w: stake %d is below 1", ErrBadAmount, in.Stake)
		}
		held, err := t.potNow()
		if err != nil {
			return err
		}
		gd := t.game.ToData()
		dealt := gd.Players
		if waitOf(t.game).Kind == game.WaitPay {
			// the stakes are still due: only a seat that has paid is returned one.
			dealt = nil
			for _, p := range gd.Players {
				if slices.Contains(gd.Over, p) {
					dealt = append(dealt, p)
				}
			}
		}
		share := 0
		if len(dealt) > 0 {
			share = min(in.Stake, held/len(dealt))
		}
		res := &CallOffOutput{}
		for _, p := range dealt {
			if t.pot == "" {
				break
			}
			res.Returns = append(res.Returns, Payout{Seat: p, Amount: share})
		}
		returned := share * len(dealt)
		res.Carry = held - returned
		ended, err := t.game.EndHand(&game.EndHandInput{})
		if err != nil {
			return leave("CallOff", err)
		}
		t.collect(ended.Requested)
		if returned > 0 {
			added, err := t.game.Add(&game.AddInput{Score: t.pot, Amount: -returned})
			if err != nil {
				return leave("CallOff", err)
			}
			t.collect(added.Requested)
		}
		*events = append(*events, Event{Kind: HandCalledOff, Amount: returned})
		t.endHand()
		res.Events = *events
		res.Next = waitOf(t.game)
		out = res
		return nil
	})
	if err != nil {
		return nil, err
	}
	out.Requested = ran.Requested
	return out, nil
}

// AddToScoreInput is the input to AddToScore.
type AddToScoreInput struct {
	Player core.EntityID
	Score  string
	Amount int
}

// AddToScore changes a per-player score of the game in progress by Amount,
// which may be negative, through the game's own Add: how a caller records a
// number the game cannot be told by an answer (a roll made again). It returns
// ErrNilInput, ErrNotNow unless a hand is open, and ErrBadScore, naming the
// reason, for a score the game does not define, a shared score, or a player not
// in the hand; a refusal changes nothing.
func (t *Table) AddToScore(in *AddToScoreInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: AddToScore", ErrNilInput)
	}
	if err := t.needHand("AddToScore"); err != nil {
		return nil, err
	}
	var def *game.Score
	for i := range t.rules.Play.Scores {
		if t.rules.Play.Scores[i].Name == in.Score {
			def = &t.rules.Play.Scores[i]
		}
	}
	switch {
	case def == nil:
		return nil, fmt.Errorf("%w: the game has no score %q", ErrBadScore, in.Score)
	case !def.PerPlayer:
		return nil, fmt.Errorf("%w: %q is a shared score, and this changes a player's", ErrBadScore, in.Score)
	case !slices.Contains(t.game.ToData().Players, in.Player):
		return nil, fmt.Errorf("%w: %q is not in this hand", ErrBadScore, in.Player)
	}
	return t.run("AddToScore", false, func(*[]Event) error {
		added, err := t.game.Add(&game.AddInput{Score: in.Score, Player: in.Player, Amount: in.Amount})
		if err != nil {
			return leave("AddToScore", err)
		}
		t.collect(added.Requested)
		return nil
	})
}

// AddToSeatScore changes a per-player score of the game by Amount for a player
// who has sat at it, at any time, with or without a hand open, through the game's
// own Add: how a seat's mark for the next hand is raised, spent and dropped (it is
// not a hand's score, and a seat sitting out of the open hand holds one). It
// returns ErrNilInput, ErrNotNow when nothing is dealt yet, and ErrBadScore, naming
// the reason, for a score the game does not define, a shared score, or a player who
// has not sat at the game; a refusal changes nothing.
func (t *Table) AddToSeatScore(in *AddToScoreInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: AddToSeatScore", ErrNilInput)
	}
	if t.game == nil {
		return nil, notNow("AddToSeatScore needs a game dealt")
	}
	var def *game.Score
	for i := range t.rules.Play.Scores {
		if t.rules.Play.Scores[i].Name == in.Score {
			def = &t.rules.Play.Scores[i]
		}
	}
	switch {
	case def == nil:
		return nil, fmt.Errorf("%w: the game has no score %q", ErrBadScore, in.Score)
	case !def.PerPlayer:
		return nil, fmt.Errorf("%w: %q is a shared score, and this changes a player's", ErrBadScore, in.Score)
	case !slices.Contains(t.game.ToData().Seated, in.Player):
		return nil, fmt.Errorf("%w: %q has not sat at this game", ErrBadScore, in.Player)
	}
	return t.run("AddToSeatScore", false, func(*[]Event) error {
		added, err := t.game.Add(&game.AddInput{Score: in.Score, Player: in.Player, Amount: in.Amount})
		if err != nil {
			return leave("AddToSeatScore", err)
		}
		t.collect(added.Requested)
		return nil
	})
}
