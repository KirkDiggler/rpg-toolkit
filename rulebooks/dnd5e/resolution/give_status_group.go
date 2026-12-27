// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"slices"
	"strings"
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

// admitGivingReceiver admits who as a receiver of a giving of the status id:
// a member in the run ([admitStatusReceiver]), or a place the call holds
// for ([Input.Places]) given a place's status ([status.Game.ForPlaces]),
// as an author's place is opened: the status lands on the place through
// the courier, its origin the giving's ([GiveStatusInput.From]).
//
// Errors: [ErrBadParticipant] for a receiver neither in the run nor a
// place; [ErrBadAction] for a status that is not a place's given to a
// place, or one the game cannot read.
func admitGivingReceiver(cast *Participants, who, id string) error {
	c := cast.courier
	if c == nil || !c.isPlace(who) {
		return admitStatusReceiver(cast, who)
	}
	forPlaces, err := c.game.ForPlaces(id)
	if err != nil {
		return fmt.Errorf("%w: status %q given to place %q: %w", ErrBadAction, id, who, err)
	}
	if !forPlaces {
		return fmt.Errorf("%w: status %q is not a place's, and place %q holds only a place's status", ErrBadAction, id, who)
	}
	return nil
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
