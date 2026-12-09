// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// GiveStatus is one status the table asks its host to give: to whom, which
// (the name the game writes, as the site declares it) and why.
type GiveStatus struct {
	// Member is the seat that gets the status.
	Member string
	// Status is the status's name, as the game writes it. The table never builds
	// or holds the status, and reads no part of its name.
	Status string
	// Why is the reason, in words: the game and the move that put the seat out.
	Why string
}

// Statuses is the host's side of a status a game gives: the table asks, and the
// host gives it through the one machinery it already gives every status with. It
// is handed in like the Door and speaks tableplay's own types. A status outlasts
// the game, and is never a copy the game holds. It is the old seam, bridged into
// the one [Host] by [HostOf]: a give_status change is a Give.
//
// A GIVE IS PROVISIONAL UNTIL THE VERB RETURNS, as a Door's Pay is: the table
// cannot take a Give back, and a verb can fail after it (a guard's go, a later
// ask). The host applies what its Statuses took only when the verb returns
// without error, and drops it when the verb returns an error. An error from Give
// is the host's refusal, and does NOT end the verb: the failed save stands (the
// seat is out), and the refusal is written as a record-only [StepStatusRefused]
// with its reason. An error that is no refusal (the host's store failing) is
// treated the same, for failing the verb would let the seat roll again.
type Statuses interface {
	Give(ctx context.Context, in *GiveStatus) error
}

// effectsOn are the requests the game's effects make when this move's ask fails,
// for the member: the kind and the body as the game wrote them (the table reads
// no part of a body), with the run's other members and the reason in words.
func (w *work) effectsOn(member, move string) ([]*Request, error) {
	rules, err := rulesOf(w.data.Settings)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	var out []*Request
	for _, e := range rules.Play.On {
		if e.Moment != game.AskFailed || e.Move != move || e.To != game.ThePlayer {
			continue
		}
		r, err := w.req(e.Request.Kind, member, nil)
		if err != nil {
			return nil, err
		}
		r.Body = e.Request.Body // the body of rules read afresh (a copy of the game), never the sitting's own
		r.Why = fmt.Sprintf("failed %q at %q", move, w.data.Settings.Game.ID)
		out = append(out, r)
	}

	return out, nil
}

// needsEffects refuses a move whose failing asks a kind the host does not answer,
// before anything is rolled. A host handed in as a Host never gets here (every
// kind the game names was judged at once); a caller of the old seams that left
// Statuses nil does.
func (w *work) needsEffects(member, move string) error {
	asked, err := w.effectsOn(member, move)
	if err != nil {
		return err
	}
	for _, r := range asked {
		if !lists(w.host, r.Kind) {
			return fmt.Errorf("%w: Play: %s's %q may ask %q (%s), and the host answers no such kind", ErrNilInput, member, move, r.Kind, r.Body)
		}
	}

	return nil
}

// wouldEffects asks the host whether it would make every change the move's failing
// asks, BEFORE anything is rolled: a host that would not refuses the move now,
// with ErrRefused wrapping its reason, so a refusal hands nobody a second roll.
func (w *work) wouldEffects(ctx context.Context, member, move string) error {
	asked, err := w.effectsOn(member, move)
	if err != nil {
		return err
	}
	for _, r := range asked {
		v, err := w.host.Would(ctx, r)
		if err != nil {
			return fmt.Errorf("tableplay: %s's %q may ask %q: %w", member, move, r.Kind, err)
		}
		if v == nil {
			return fmt.Errorf("tableplay: %s's %q may ask %q: the host answered nothing", member, move, r.Kind)
		}
		if v.Refused != "" {
			return fmt.Errorf("%w: %s's %q asks %q (%s): %s", ErrRefused, member, move, r.Kind, r.Body, v.Refused)
		}
	}

	return nil
}

// doEffects makes the changes the move's failing asks, for a seat the ask has put
// out. A change the host refuses after it said it would (or fails to make) does
// not undo the failure: the failed save stands, for failing the verb would let
// the seat roll again, and the refusal is written as a record-only
// [StepStatusRefused] with its reason.
func (w *work) doEffects(ctx context.Context, member, move string) error {
	asked, err := w.effectsOn(member, move)
	if err != nil {
		return err
	}
	for _, r := range asked {
		reason := ""
		done, err := w.host.Do(ctx, r)
		switch {
		case err != nil:
			// A FAULT, NOT A REFUSAL: a fixed sentence for the record, the error to the caller.
			w.faults = append(w.faults, Fault{Member: member, Move: move, Kind: r.Kind, Err: err})
			reason = fmt.Sprintf("the host could not make %q (%s): the change was not made", r.Kind, r.Body)
		case done == nil:
			w.faults = append(w.faults, Fault{Member: member, Move: move, Kind: r.Kind, Err: fmt.Errorf("the host answered nothing to %s", r.Kind)})
			reason = fmt.Sprintf("the host could not make %q (%s): the change was not made", r.Kind, r.Body)
		default:
			reason = done.Refused // the host's own sentence, kept as it wrote it
		}
		if reason == "" {
			continue
		}
		if err := w.stepFor(Step{
			Kind: StepStatusRefused, Seat: member, Move: move, RecordOnly: true,
			Detail: []string{reason},
		}, sight{}); err != nil {
			return err
		}
	}

	return nil
}

// Fault is a change the host failed to make with an error that was no refusal (a
// store down, a context cancelled). The table does not fail the verb for it: the
// failed save stands, for failing the verb would hand the seat a second roll, and
// the record carries a fixed sentence, never the error's own words. The fault
// comes back to the caller here, as data on the output, so the host can decide
// what it means.
type Fault struct {
	Member string
	Move   string
	// Kind is the kind of the change that faulted.
	Kind string
	// Err is the host's own error, for the caller and nobody else.
	Err error
}
