// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// statusReceivers validates the two input forms and sends a one-element list
// through the same machine path as Member, without changing the caller's input.
func statusReceivers(in *GiveStatusInput) (*GiveStatusInput, error) {
	if len(in.Members) == 0 {
		if strings.TrimSpace(in.Member) == "" {
			return nil, fmt.Errorf("%w: a status is given to nobody", ErrBadAction)
		}
		return in, nil
	}
	if in.Member != "" {
		return nil, fmt.Errorf("%w: give a status to Member or Members, not both", ErrBadAction)
	}
	seen := make(map[string]bool, len(in.Members))
	for _, member := range in.Members {
		if strings.TrimSpace(member) == "" {
			return nil, fmt.Errorf("%w: a status is given to an empty receiver", ErrBadAction)
		}
		if seen[member] {
			return nil, fmt.Errorf("%w: duplicate receiver %q", ErrBadAction, member)
		}
		seen[member] = true
	}
	copyIn := *in
	copyIn.Members = slices.Clone(in.Members)
	if len(copyIn.Members) == 1 {
		copyIn.Member = copyIn.Members[0]
	}
	return &copyIn, nil
}

func admitStatusReceiver(cast *Participants, member string) error {
	if _, ok := cast.Character(member); ok {
		return nil
	}
	if _, ok := cast.Monster(member); ok {
		return nil
	}
	return fmt.Errorf("%w: %q is not in the run", ErrBadParticipant, member)
}

// startGroup settles all receivers before it offers a single delivery step.
// A group may enter fresh or repeat, but it cannot change a live membership.
func (m *giveStatusMachine) startGroup(cast *Participants) (Step, error) {
	if m.in.HoldsNothing {
		return nil, m.groupNeedsKeeper()
	}
	origin, bound, err := m.bindGroup(cast)
	if err != nil {
		return nil, err
	}
	var held, fresh []string
	for _, member := range m.in.Members {
		if holdsApplicationRole(cast, member, m.in.ApplicationID, conditions.LinkedRecipient) {
			held = append(held, member)
		} else {
			fresh = append(fresh, member)
		}
	}
	if len(held) != 0 && len(fresh) != 0 {
		return nil, fmt.Errorf("%w: giving %q is held by %q, not held by %q", ErrBadAction, m.in.ApplicationID, held, fresh)
	}
	repeat := len(held) != 0
	if repeat && m.in.Again != status.AgainStartsOver {
		out := GiveStatusOutcome{Receivers: make([]GiveStatusReceiverOutcome, 0, len(held))}
		for _, member := range held {
			out.Receivers = append(out.Receivers, GiveStatusReceiverOutcome{Member: member, AlreadyHeld: true})
		}
		return Done{Outcome: out}, nil
	}
	for _, member := range m.in.Members {
		if err := m.refuseUnhealable(cast, member); err != nil {
			return nil, err
		}
	}
	name := bound.Spec.Name
	if repeat {
		return Gather{name: "give status " + name + " again", run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			return m.finishGroup(ctx, bus, name, true, nil)
		}}, nil
	}
	if cast.applications == nil {
		return nil, fmt.Errorf("%w: giving a status requires an interaction binding", ErrBadStep)
	}
	return m.deliverApplication(cast, origin, bound, func(ctx context.Context, bus events.EventBus, effects []ImposedEffect) (Step, error) {
		return m.finishGroup(ctx, bus, name, false, effects)
	})
}

func (m *giveStatusMachine) groupNeedsKeeper() error {
	return fmt.Errorf("%w: several receivers require a status kept by its giver", ErrBadAction)
}

// bindGroup uses the definition binder for each member's concrete benefit,
// then combines those benefits under the one keeper and application identity.
func (m *giveStatusMachine) bindGroup(cast *Participants) (dndevents.ConditionOrigin, *conditions.BindDefinitionOutput, error) {
	var origin dndevents.ConditionOrigin
	var group *conditions.BindDefinitionOutput
	for _, member := range m.in.Members {
		if err := admitStatusReceiver(cast, member); err != nil {
			return origin, nil, err
		}
		from, one, err := m.bind(cast, member)
		if err != nil {
			return origin, nil, err
		}
		// Members are distinct: a receiver-kept definition cannot put every
		// coordinator on the giver, even if the giver is one of the receivers.
		if one.CoordinatorID != m.in.SourceID {
			return origin, nil, m.groupNeedsKeeper()
		}
		if group == nil {
			origin, group = from, one
		} else {
			group.Spec.Recipients = append(group.Spec.Recipients, one.Spec.Recipients...)
		}
	}
	return origin, group, nil
}

// finishGroup runs acts only after every fresh benefit is on its sheet, so a
// heal can use the new maximum, and keeps each member's answer separate.
func (m *giveStatusMachine) finishGroup(ctx context.Context, bus events.EventBus, name string, repeat bool, effects []ImposedEffect) (Step, error) {
	out := GiveStatusOutcome{Effects: effects, Receivers: make([]GiveStatusReceiverOutcome, 0, len(m.in.Members))}
	for _, member := range m.in.Members {
		done, err := m.runWhenGiven(ctx, bus, name, member)
		if err != nil {
			return nil, err
		}
		out.Receivers = append(out.Receivers, GiveStatusReceiverOutcome{
			Member: member, AlreadyHeld: repeat, StartedOver: repeat, WhenGiven: done,
		})
	}
	return Done{Outcome: out}, nil
}
