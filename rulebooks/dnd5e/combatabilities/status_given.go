// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combatabilities

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"

// The rulebook statuses (status.Rulebook) these abilities' uses give, beside
// the conditions their Activate publishes.
const (
	dodgingStatus     = "dodging"
	disengagingStatus = "disengaging"
	helpedStatus      = "helped"
	hiddenStatus      = "hidden"
)

var (
	_ actions.GivesStatus = (*Dodge)(nil)
	_ actions.GivesStatus = (*Disengage)(nil)
	_ actions.GivesStatus = (*Help)(nil)
	_ actions.GivesStatus = (*Hide)(nil)
)

// StatusGiven is the status the Dodge action gives its user: dodging,
// beside the dodging condition [Dodge.Activate] publishes.
func (d *Dodge) StatusGiven() actions.EffectProfile {
	return selfStatus(dodgingStatus)
}

// StatusGiven is the status the Disengage action gives its user:
// disengaging, beside the disengaging condition [Disengage.Activate]
// publishes.
func (d *Disengage) StatusGiven() actions.EffectProfile {
	return selfStatus(disengagingStatus)
}

// StatusGiven is the status the Help action gives the ally helped: helped,
// beside the helped condition [Help.Activate] publishes. The helper is its
// giver, filled by whoever gives it.
func (h *Help) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectOther, Status: &actions.StatusGiving{ID: helpedStatus}}
}

// StatusGiven is the status the Hide action gives its user when the Stealth
// check succeeds: hidden, beside the hidden condition [Hide.Activate]
// publishes then. A failed check gives nothing.
func (h *Hide) StatusGiven() actions.EffectProfile {
	return selfStatus(hiddenStatus)
}

// selfStatus is the rulebook status id given to the ability's user.
func selfStatus(id string) actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: id}}
}
