// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ReasonClosed is the reason a place's status ends with when the host
// closes the place ([ClosePlace]): a row or a state of the site closed it
// (close_place). It is the rulebook's [status.ReasonClosed], worded there
// like every reason. It says nothing the status's own words said: the
// courier cannot know whether the row was a dousing, so a status that ends
// on doused is not told doused by it.
const ReasonClosed = status.ReasonClosed

// PlaceClosure is why the host closes a place: one of a closed set, each
// told with its own honest reason. A place is closed only for one of them.
type PlaceClosure string

const (
	// PlaceClosedByRow is a row or a state of the site closing the place
	// (close_place), told with [ReasonClosed].
	PlaceClosedByRow PlaceClosure = "closed_by_row"
	// PlaceCountRanOut is the place's own count running out (the
	// encounter lapsing a place's `until: { rounds }`), told with
	// [status.ReasonExpired], as any status whose count ran out is.
	PlaceCountRanOut PlaceClosure = "count_ran_out"
)

// reason is the reason a closure is told with, and whether the closure is
// one of the set.
func (p PlaceClosure) reason() (generic.Value, bool) {
	switch p {
	case PlaceClosedByRow:
		return ReasonClosed, true
	case PlaceCountRanOut:
		return status.ReasonExpired, true
	}
	return "", false
}

// ClosePlaceInput is one status a place holds, ended because the host
// closes the place.
type ClosePlaceInput struct {
	// Interaction is the call the place is closed in: World, Participants,
	// Places (which must stand the place) and Game. Its Machine is left
	// nil: closing a place is its own machine. Required.
	Interaction *Input

	// Address is the status ended: Holder the place's id, Status its bare
	// id, Link its link ("" for one held under none). Only a place is a
	// holder here: a member's status ends by its own endings, never by
	// the host's word.
	Address status.Address

	// Why is why the place closes: [PlaceClosedByRow] or
	// [PlaceCountRanOut]. Required: a closing that names neither is
	// refused, so a place is never told closed for a reason it did not
	// close for.
	Why PlaceClosure
}

// ClosePlaceOutput is what closing a place did.
type ClosePlaceOutput struct {
	// Closed is whether the place held the status and it ended. False is
	// a place already closed (or never opened): nothing is ended, nothing
	// told, and that is not an error, as a row that closes a closed place
	// does nothing.
	Closed bool

	// Resolved is the call: the place handed back on DirtyPlaces, what
	// ended on Ended and PlacesEnded (told with the reason of
	// [ClosePlaceInput.Why]), and whatever its ending did.
	Resolved *Output
}

// ClosePlaceOutcome is a closed place's outcome: whether the status was
// held and ended.
type ClosePlaceOutcome struct {
	// Closed is [ClosePlaceOutput.Closed].
	Closed bool
}

func (ClosePlaceOutcome) isOutcome() {}

// ClosePlace ends the status a place holds at in.Address, with the reason
// in.Why is told with ([ReasonClosed] for a row's closing,
// [status.ReasonExpired] for the place's count running out), through the
// courier's one ending ([courier.leave]): it is
// recorded and told on [Output.Ended] and [Output.PlacesEnded], what it does
// as it ends is carried, and its link is told ([status.LinkEnded]) at
// every holder holding something under it. What the place gave its
// occupants ends as their own words say: an author's floor's once-a-round
// marker is held until its turn ends or its round lapses, and hurts only as
// it is taken, so a creature closed upon takes nothing more.
//
// Refusals, before anything is ended: [ErrNilInput] for a missing input or
// interaction; [ErrBadAction] for a machine already supplied, an address
// naming no holder or no status, a Why that is not one of the closures
// (empty included), or a call with no game; and
// [ErrBadParticipant] for a holder that is not a place the call stands,
// naming it (a member's status is never closed by the host).
func ClosePlace(ctx context.Context, in *ClosePlaceInput) (*ClosePlaceOutput, error) {
	switch {
	case in == nil:
		return nil, ErrNilInput
	case in.Interaction == nil:
		return nil, fmt.Errorf("%w: a place is closed inside an interaction", ErrNilInput)
	case in.Interaction.Machine != nil:
		return nil, fmt.Errorf("%w: closing a place is its own machine", ErrBadAction)
	case strings.TrimSpace(in.Address.Holder) == "" || strings.TrimSpace(in.Address.Status) == "":
		return nil, fmt.Errorf("%w: closing a place names the place and its status", ErrBadAction)
	}
	why, ok := in.Why.reason()
	if !ok {
		return nil, fmt.Errorf("%w: closing place %q names why it closes (%q or %q), not %q",
			ErrBadAction, in.Address.Holder, PlaceClosedByRow, PlaceCountRanOut, in.Why)
	}
	interaction := *in.Interaction
	interaction.Machine = &closePlaceMachine{at: in.Address, why: why}
	out, err := Resolve(ctx, &interaction)
	if err != nil {
		return nil, err
	}
	outcome, ok := out.Outcome.(ClosePlaceOutcome)
	if !ok {
		return nil, fmt.Errorf("%w: closing place %q produced %T", ErrBadStep, in.Address.Holder, out.Outcome)
	}
	return &ClosePlaceOutput{Closed: outcome.Closed, Resolved: out}, nil
}

// closePlaceMachine ends one status a place holds.
type closePlaceMachine struct {
	at  status.Address
	why generic.Value
}

// Start refuses a holder that is not a place, then yields the ending.
func (m *closePlaceMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	c := cast.courier
	if c == nil {
		return nil, fmt.Errorf("%w: closing place %q needs the statuses path (a game)", ErrBadAction, m.at.Holder)
	}
	if !c.isPlace(m.at.Holder) {
		return nil, fmt.Errorf("%w: %q is not a place this call stands: only a place's status is closed",
			ErrBadParticipant, m.at.Holder)
	}
	return Gather{name: "close place " + m.at.Holder, run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		match := func(st status.Status) bool { return st.Name == m.at.Status && st.Link == m.at.Link }
		held := false
		for _, st := range c.heldBy(m.at.Holder) {
			held = held || match(st)
		}
		if !held {
			return Done{Outcome: ClosePlaceOutcome{}}, nil
		}
		if err := c.leave(ctx, m.at.Holder, match, m.why); err != nil {
			return nil, err
		}
		return Done{Outcome: ClosePlaceOutcome{Closed: true}}, nil
	}}, nil
}
