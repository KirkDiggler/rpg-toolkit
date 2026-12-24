// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combatabilities

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// GivingAbility is a combat ability whose use gives a rulebook status. Its
// use is [GivingAbility.ActivateGiving]: the price and any check as
// Activate, and, as a value, the status giving this use landed (nil when it
// landed none, such as a failed Hide). Nothing is published for the status:
// the giving is returned, and whoever holds statuses gives it. Activate is
// ActivateGiving with the giving dropped.
type GivingAbility interface {
	CombatAbility
	ActivateGiving(ctx context.Context, owner core.Entity, input CombatAbilityInput) (*actions.EffectProfile, error)
}

// The rulebook statuses (status.Rulebook) these abilities' uses give.
const (
	dodgingStatus     = "dodging"
	disengagingStatus = "disengaging"
	helpedStatus      = "helped"
	hiddenStatus      = "hidden"
)

var (
	_ GivingAbility       = (*Dodge)(nil)
	_ GivingAbility       = (*Disengage)(nil)
	_ GivingAbility       = (*Help)(nil)
	_ GivingAbility       = (*Hide)(nil)
	_ actions.GivesStatus = (*Dodge)(nil)
	_ actions.GivesStatus = (*Disengage)(nil)
	_ actions.GivesStatus = (*Help)(nil)
	_ actions.GivesStatus = (*Hide)(nil)
)

// StatusGiven is the status the Dodge action gives its user: dodging.
func (d *Dodge) StatusGiven() actions.EffectProfile {
	return selfStatus(dodgingStatus)
}

// StatusGiven is the status the Disengage action gives its user:
// disengaging.
func (d *Disengage) StatusGiven() actions.EffectProfile {
	return selfStatus(disengagingStatus)
}

// StatusGiven is the status the Help action gives the ally helped: helped.
// The helper is its giver, filled by whoever gives it.
func (h *Help) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectOther, Status: &actions.StatusGiving{ID: helpedStatus}}
}

// StatusGiven is the status the Hide action gives its user when the Stealth
// check succeeds: hidden. A failed check gives nothing.
func (h *Hide) StatusGiven() actions.EffectProfile {
	return selfStatus(hiddenStatus)
}

// selfStatus is the rulebook status id given to the ability's user.
func selfStatus(id string) actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: id}}
}

// given is the ability's giving as the value a landed use returns.
func given(g actions.GivesStatus) *actions.EffectProfile {
	profile := g.StatusGiven()
	return &profile
}
