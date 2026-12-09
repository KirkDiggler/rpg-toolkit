// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"
	"time"
)

// A GUARD'S ROLL WAITS UNDER HIS CUP like a player's (ruling 33,
// rpg-project#851). The move that passes a guard the turn lands his `turn`
// moment, rolls his dice and puts them under his cup stamped with that move's
// time. PlayOn, the nudge, carries the table on once the wait has passed: his
// `rolled` moment, his cheat (the Door's use, the skill roll, the compare
// against every seat as it stands then), the show and the keep, and then the
// next roll or the next seat. A watch another seat makes during the wait is
// therefore in the sitting PlayOn loads, and counts against that turn; it
// cannot be otherwise, because the cheat's roll and the compare run only
// inside PlayOn. With no player seated nothing waits (see [playerSeated]).

// moveNudge is the word of the move PlayOn is offered and sent as.
const moveNudge = "play_on"

// PlayOnInput is the input to PlayOn.
type PlayOnInput struct {
	Data   SittingData
	Member string
	Roller Roller

	// At is the nudge's time on the host's own clock. THE HOST MUST SET IT; a
	// value a client sent is never read. The wait is judged against it, and it
	// stamps the cup of the next guard roll.
	At time.Time

	// Teller tells each guard what a player in his seat would be told and
	// carries out his answer. Nil: no seat answers, and every guard keeps the
	// best two.
	Teller Teller

	// Checker rolls a guard's Perception and a guard's turn, the same seam a
	// player's Watch and Turn use.
	Checker Checker

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. When it is given it is judged at once
	// (a kind the game names that it does not list is ErrBadSettings) and the old
	// seams below are not read. When it is nil they are bridged into one ([HostOf]).
	Host Host

	// Door takes every coin and every use the verb pays, and says paid or
	// refused. Nil is ErrNilInput. Beyond the coin read every verb makes, the
	// nudge asks it only what a guard's cheat asks.
	Door Door
}

// PlayOnOutput is the result of PlayOn.
type PlayOnOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
	// Faults are the changes the host failed to make with an error that was no
	// refusal; the verb went on (see [Fault]).
	Faults []Fault
}

// PlayOn carries the table on after a guard's wait: the nudge any seated member
// may send. When a guard's cup is down and At is at or after the end of its
// wait (the cup's stamp plus the game's beat), his `rolled` moment is landed,
// his cheat is made and compared, he shows and keeps, and the next guard roll
// (or the next seat's go) follows, exactly as a guard's whole go played in one
// verb before. WHEN NOTHING IS DUE (no hand, no guard's cup down, or the wait
// has not passed) IT CHANGES NOTHING AND IS NOT A REFUSAL: it returns the
// sitting as it was, no step and no error, so two clients nudging the same
// moment collapse to one. It costs nothing and draws nothing then. A failing
// nudge changes nothing.
//
// It returns ErrNilInput (a nil Roller included), ErrNotSeated and ErrGuardSeat
// (a guard is not a member who nudges), and the errors a guard's go can end
// with (a roller, teller, checker or Door error, ErrBadAnswer).
func PlayOn(ctx context.Context, in *PlayOnInput) (*PlayOnOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || missingDoor(in.Host, in.Door) {
		return nil, fmt.Errorf("%w: PlayOn", ErrNilInput)
	}
	if err := needsChecker(in.Teller, !missingChecker(in.Host, in.Checker), "PlayOn"); err != nil {
		return nil, err
	}
	host, explicit := resolve(in.Host, in.Checker, in.Door, nil)
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	w.teller = in.Teller
	w.at = in.At
	if err := w.begin(ctx, host, explicit); err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	if !w.guardWaitOver(in.At) {
		return &PlayOnOutput{Data: cloneData(in.Data)}, nil
	}
	if err := w.resume(ctx); err != nil {
		return nil, err
	}
	if err := w.finish(ctx, in.Roller); err != nil {
		return nil, err
	}

	return &PlayOnOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
}

// guardWaitOver says whether a guard's cup is down and its wait has passed at
// `at`: the one reading PlayOn accepts by. The offer reads [guardWaiting] and
// [Cup.notBefore], so what is offered and what is accepted agree.
func (w *work) guardWaitOver(at time.Time) bool {
	cup, ok := guardWaiting(w.data, w.table)
	if !ok {
		return false
	}

	// A game with no beat has nothing to wait for, as a Show has not.
	beat := beatOf(w.data.Settings)

	return beat <= 0 || !at.Before(cup.notBefore(beat))
}
