// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"slices"
	"strings"

	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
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

// statusRestarted ends the old bindings to remake the same giving, not to
// break the keeper's concentration. Only the benefits not remade are told as ended.
const statusRestarted = "restarted"

// withoutRestartBreak leaves ordinary recasts and damage breaks intact, but
// remaking this giving is not a loss of concentration or its runtime areas.
func (out GiveStatusOutcome) withoutRestartBreak(facts []dndevents.ConcentrationEndedEvent) []dndevents.ConcentrationEndedEvent {
	if out.restartedBy == "" {
		return facts
	}
	return slices.DeleteFunc(facts, func(fact dndevents.ConcentrationEndedEvent) bool {
		return fact.MaintainerID == out.restartedBy && fact.Reason == statusRestarted
	})
}
