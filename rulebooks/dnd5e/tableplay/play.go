// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// The verb a move of an authored game is sent as: the one generic verb that
// makes any offered move that does nothing to pieces.
const movePlay = "play"

// SaveAsk is a request for one seat's saving throw: the ability it is made
// with, from the game's own ask key `save:<ability>`. There is no difficulty:
// the game holds it and judges the total.
type SaveAsk struct {
	Member  string
	Ability string
}

// PlayInput is the input to Play.
type PlayInput struct {
	Data   SittingData
	Member string
	// Move is the game's own name for the move.
	Move string

	// At is the verb's time on the host's own clock. THE HOST MUST SET IT; a
	// value a client sent is never read. Zero is legal.
	At time.Time

	// Teller tells each guard what a player in his seat would be told and
	// carries out his answer. Nil: no seat answers.
	Teller Teller

	// Checker rolls the save the move asks. Nil is ErrNilInput: a move that
	// plays here always asks.
	Checker Checker

	// Statuses is asked for the status the move's failure gives, when the game
	// names one. Nil is fine for a game that names none; for a game that does, a
	// move that gives one with no Statuses is ErrNilInput, refused before the
	// save is rolled.
	Statuses Statuses

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. When it is given it is judged at once
	// (a kind the game names that it does not list is ErrBadSettings) and the old
	// seams below are not read. When it is nil they are bridged into one ([HostOf]).
	Host Host

	// Door takes every coin the verb pays out, and is read for each guard's coin.
	// Nil is ErrNilInput.
	Door Door
}

// PlayOutput is the result of Play.
type PlayOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
	// Faults are the changes the host failed to make with an error that was no
	// refusal; the verb went on (see [Fault]).
	Faults []Fault
}

// Play makes one move of an authored game for a player: any move the game
// offers the seat now that does nothing to pieces and asks a saving throw
// (`save:<ability>`). The save is rolled through the Checker for its total, the
// total is answered to the game, and the game judges it: whatever the game does
// with an answer (it may put the seat out) it does, and the table adds nothing.
// Steps: saved (public: the seat, the move and the save's total), save_working (the
// Checker's working, told to the saver alone, when it wrote one), then what the game did
// with it, then the go passing, then a ready hand settles.
//
// It returns ErrNilInput (a nil Checker included), ErrNotSeated, ErrGuardSeat,
// ErrNoHand, ErrNotOffered unless the game offers the move to the seat now,
// ErrNotPlayable for a move that moves pieces or asks anything but a save. Every
// refusal comes before the save is rolled, and a failing verb changes nothing. A
// status the host refuses to give is no failure of the verb: the failed save
// stands, and the refusal is a record-only step.
func Play(ctx context.Context, in *PlayInput) (*PlayOutput, error) {
	if in == nil || in.Member == "" || in.Move == "" || missingChecker(in.Host, in.Checker) || missingDoor(in.Host, in.Door) {
		return nil, fmt.Errorf("%w: Play", ErrNilInput)
	}
	host, explicit := resolve(in.Host, in.Checker, in.Door, in.Statuses)
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	w.at = in.At
	w.teller = in.Teller
	if err := w.begin(ctx, host, explicit); err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	hand, err := w.hand()
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(hand.Seats, func(s handplay.SeatView) bool { return string(s.Seat) == in.Member }) {
		return nil, fmt.Errorf("%w: %s is not in this hand", ErrNotSeated, in.Member)
	}
	if err := w.mayPlay(in.Member, in.Move); err != nil {
		return nil, err
	}
	if err := w.needsEffects(in.Member, in.Move); err != nil {
		return nil, err
	}
	// EVERY CHANGE THE MOVE MAY MAKE IS ASKED "WOULD YOU?" BEFORE THE ROLL: a host
	// that would not refuses the move now, with nothing rolled to roll again.
	if err := w.wouldEffects(ctx, in.Member, in.Move); err != nil {
		return nil, err
	}
	out, err := w.playAsk(ctx, in.Member, in.Move)
	if err != nil {
		return nil, err
	}
	if out {
		if err := w.doEffects(ctx, in.Member, in.Move); err != nil {
			return nil, err
		}
	}
	if err := w.finish(ctx, nil); err != nil {
		return nil, err
	}

	return &PlayOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
}

// movePlayable is playableMove for the work's table.
func (w *work) movePlayable(move string) (game.Move, error) {
	return playableMove(w.data.Settings, move)
}

// playableMove is the game's move, or why Play cannot make it: it moves pieces,
// asks nothing, or is the dice table's. Play accepts a move by this and the view
// offers it by this, so what is offered is accepted.
func playableMove(settings Settings, move string) (game.Move, error) {
	rules, err := rulesOf(settings)
	if err != nil {
		return game.Move{}, fmt.Errorf("tableplay: %w", err)
	}

	return playableIn(settings, rules, move)
}

// playableIn is playableMove for rules already read. Play makes a move of an
// authored game that moves no piece and asks a request (a read: whatever roll the
// host answers). The dice table's moves have their own verbs.
func playableIn(settings Settings, rules handplay.Rules, move string) (game.Move, error) {
	at := slices.IndexFunc(rules.Play.Moves, func(m game.Move) bool { return m.Name == move })
	if at < 0 {
		return game.Move{}, fmt.Errorf("%w: the game has no move %q", ErrNotOffered, move)
	}
	def := rules.Play.Moves[at]
	if slices.ContainsFunc(rules.Verbs, func(v handplay.MoveVerbs) bool { return v.Move == move }) {
		return game.Move{}, fmt.Errorf("%w: %q moves pieces, and Play makes a move that does not", ErrNotPlayable, move)
	}
	if def.Ask == nil {
		return game.Move{}, fmt.Errorf("%w: %q asks nothing, and Play makes a move that asks", ErrNotPlayable, move)
	}
	if settings.Game.Authored == nil {
		return game.Move{}, fmt.Errorf("%w: %q asks %s %s, which the dice table's own verb answers", ErrNotPlayable, move, def.Ask.Kind, def.Ask.Body)
	}

	return def, nil
}

// mayPlay is the refusal of a move before anything is rolled or moved: the
// game must have it, Play must be able to make it, and the game must offer it to
// the member now.
func (w *work) mayPlay(member, move string) error {
	if _, err := w.movePlayable(move); err != nil {
		return err
	}
	offered, err := w.table.Offered(&handplay.OfferedInput{Player: core.EntityID(member)})
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	if !slices.Contains(offered, move) {
		return fmt.Errorf("%w: %q is not offered to %s now", ErrNotOffered, move, member)
	}

	return nil
}

// playAsk makes the move: it opens the game's ask, has the host read it (the
// request as the game wrote it, with the run's other members), tells the table
// its total, and answers the game with it. THE GAME JUDGES THE TOTAL: the table
// never compares it with anything.
//
// It reports whether the answer put the seat out.
func (w *work) playAsk(ctx context.Context, member, move string) (out bool, err error) {
	def, err := w.movePlayable(move)
	if err != nil {
		return false, err
	}
	if _, err := w.openAsk(&handplay.MoveInput{Player: core.EntityID(member), Move: move, At: engineAt(w.at)}); err != nil {
		return false, err
	}
	r, err := w.req(def.Ask.Kind, member, nil)
	if err != nil {
		return false, err
	}
	r.Body = def.Ask.Body // the body of rules read afresh (a copy of the game), never the sitting's own
	score, err := w.host.Read(ctx, r)
	if err != nil {
		return false, fmt.Errorf("tableplay: %s saves: %w", w.called(member), err)
	}
	if score == nil {
		return false, fmt.Errorf("tableplay: %s saves: the Checker answered nothing", w.called(member))
	}
	// THE TOTAL IS THE TABLE'S, THE WORKING IS A SHEET: the public step carries the
	// seat, the move and the total; the host's working is told to the roller
	// alone (as a watcher's is), and is the record's for a guard, who has no screen.
	if err := w.stepFor(Step{Kind: StepSaved, Seat: member, Move: move, Total: score.Total}, sight{}); err != nil {
		return false, err
	}
	if len(score.Roll) > 0 {
		working, who := Step{
			Kind: StepSaveWorking, Seat: member, Move: move, Total: score.Total, Roll: slices.Clone(score.Roll),
			Told: []string{member},
		}, sight{viewer: member}
		if isGuard(w.data.Settings, member) {
			working.Told, working.RecordOnly, who = nil, true, sight{}
		}
		if err := w.stepFor(working, who); err != nil {
			return false, err
		}
	}
	answered, err := w.table.Answer(&handplay.AnswerInput{Player: core.EntityID(member), Key: def.Ask.Kind, Total: score.Total})
	if err != nil {
		return false, fmt.Errorf("tableplay: %w", err)
	}
	out = slices.ContainsFunc(answered.Events, func(e handplay.Event) bool {
		return e.Kind == handplay.SeatFolded && e.Seat == core.EntityID(member)
	})

	return out, w.record(answered.Events, "")
}
