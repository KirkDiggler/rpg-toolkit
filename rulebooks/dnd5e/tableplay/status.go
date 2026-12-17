// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// effectsOn are the requests the game's effects make when this move's ask fails,
// for the member: the kind and the body as the game wrote them (the table reads
// no part of a body), with the run's other members and the reason in words.
func (w *work) effectsOn(member, move string) ([]*Request, error) {
	rules := w.table.Rules()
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
		if err := w.makeChange(ctx, member, move, r); err != nil {
			return err
		}
	}

	return nil
}

// carryEndings makes the changes the game's steps_ended effects asked when a verb
// ended a hand's steps, one for each seat in, in the order the game handed them
// back. They are not asked "would you?" first: which ending applies is not known
// until the last roll. A change the host refuses or faults on is told as a
// failed roll's is, as a record-only step, and neither stops the others nor undoes
// the hand.
func (w *work) carryEndings(ctx context.Context) error {
	for _, asked := range w.table.TakeEndings() {
		member := string(asked.Player)
		r, err := w.req(asked.Request.Kind, member, nil)
		if err != nil {
			return err
		}
		r.Body = slices.Clone(asked.Request.Body)
		r.Why = fmt.Sprintf("the steps ended at %q", w.data.Settings.Game.ID)
		if err := w.makeChange(ctx, member, "", r); err != nil {
			return err
		}
	}

	return nil
}

// refuseEndings fails, by name, a verb that finds the table holding an ending the
// verb does not carry out: an award, a fine or a call-off ends no steps by play, so
// an ending there means the game changed, and it must surface rather than vanish.
func (w *work) refuseEndings(verb string) error {
	if held := w.table.TakeEndings(); len(held) > 0 {
		return fmt.Errorf("tableplay: %s ended the hand's steps and left %d ending(s) of the game's steps_ended effects, which that verb does not carry out", verb, len(held))
	}

	return nil
}

// makeChange asks the host to make one change and records what came of it: a
// refusal or a fault as a record-only [StepStatusRefused], a change that applied
// nothing as a [StepNothingApplied].
func (w *work) makeChange(ctx context.Context, member, move string, r *Request) error {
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
	case done.NothingApplied:
		// MADE, AND NOTHING APPLIED: no refusal, no fault, a fixed sentence.
		return w.stepFor(Step{
			Kind: StepNothingApplied, Seat: member, Move: move, RecordOnly: true,
			Detail: []string{fmt.Sprintf("the host made %q (%s) and applied nothing", r.Kind, r.Body)},
		}, sight{})
	default:
		reason = done.Refused // the host's own sentence, kept as it wrote it
	}
	if reason == "" {
		return nil
	}

	return w.stepFor(Step{
		Kind: StepStatusRefused, Seat: member, Move: move, RecordOnly: true,
		Detail: []string{reason},
	}, sight{})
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
