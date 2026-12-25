// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// CastRecipientEligibility is every participant eligible to receive the
// cast: no recipient is refused by what it holds any more (the old
// condition block, Sanctuary's, is a Stop on Given that the courier
// hears, and no sheet holds a condition).
//
// Deprecated: it answers true for every participant; drop the filter. It
// goes once session stops calling it.
//
// Errors: [ErrNilInput] for a nil profile; [ErrBadParticipant] for a
// participant that is neither a character nor a monster.
func CastRecipientEligibility(profile *combatActions.CastProfile, participants []Participant) (map[string]bool, error) {
	if profile == nil {
		return nil, ErrNilInput
	}
	out := make(map[string]bool, len(participants))
	for _, participant := range participants {
		if participant.Character == nil && participant.Monster == nil {
			return nil, ErrBadParticipant
		}
		out[participant.ID()] = true
	}
	return out, nil
}
