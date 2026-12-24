// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// status_stand.go is a creature standing up, on the statuses path (courier
// plan R12): the member hears [status.StoodUp], and prone ends with its
// reason, stood_up ([Output.Ended]). The rulebook prices nothing for it
// (prone's godoc: standing up for half the movement is not built), so the
// door charges nothing and only raises the event.

// StandUpInput is a member standing up.
type StandUpInput struct {
	// Member is who stands. Required, and a participant.
	Member encounter.MemberID
}

// StandUpOutcome is what standing up produced: who stood. What it ended is
// on [Output.Ended].
type StandUpOutcome struct {
	Member string
}

func (StandUpOutcome) isOutcome() {}

// NewStandUp returns the machine that stands a member up: it raises
// StoodUp at what the member holds. On the legacy path nothing hears it.
//
// Errors: a nil input ([ErrNilInput]); no member ([ErrBadMovement]).
func NewStandUp(in *StandUpInput) (Machine, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Member == "" {
		return nil, fmt.Errorf("%w: no member is standing up", ErrBadMovement)
	}
	return &standUpMachine{member: string(in.Member)}, nil
}

// standUpMachine stands one member up.
type standUpMachine struct{ member string }

// doorShapeFor is standing up's shape in a call over cast: the statuses
// path when anyone in cast holds a status, the legacy path otherwise, where
// nothing hears it and standing up does nothing.
func (m *standUpMachine) doorShapeFor(cast *Participants) doorShape {
	if castHoldsStatuses(cast) {
		return shapeStatuses
	}
	return shapeLegacy
}

// Start raises StoodUp at the member.
//
// Errors: a member who is not a participant ([ErrBadParticipant]); the
// hearing's.
func (m *standUpMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	if !slices.Contains(cast.order, m.member) {
		return nil, fmt.Errorf("%w: %q stands up and is not a participant", ErrBadParticipant, m.member)
	}
	return Gather{
		name: fmt.Sprintf("%s stands up", m.member),
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			e, err := statusStoodUpEvent(cast, m.member)
			if err != nil {
				return nil, err
			}
			if m.doorShapeFor(cast) == shapeLegacy {
				return Done{Outcome: StandUpOutcome{Member: m.member}}, nil
			}
			if _, err := cast.courier.sealedHear(ctx, courierEvent{Holder: m.member, Event: e}); err != nil {
				return nil, err
			}
			return Done{Outcome: StandUpOutcome{Member: m.member}}, nil
		},
	}, nil
}
