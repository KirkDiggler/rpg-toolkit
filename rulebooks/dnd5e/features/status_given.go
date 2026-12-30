// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// GivingFeature is a feature whose use gives a rulebook status. Its use is
// [GivingFeature.ActivateGiving]: the price and any choice as Activate, and,
// as a value, the status giving this use landed (nil when it landed none,
// such as Step of the Wind's Dash). Nothing is published for the status: the
// giving is returned, and whoever holds statuses gives it. Activate is
// ActivateGiving with the giving dropped.
type GivingFeature interface {
	Feature
	ActivateGiving(ctx context.Context, owner core.Entity, input FeatureInput) (*actions.EffectProfile, error)
}

// The rulebook statuses (status.Rulebook) these features' uses give, and
// inspired's hole for its die.
const (
	recklessAttackStatus = "reckless_attack"
	disengagingStatus    = "disengaging"
	dodgingStatus        = "dodging"
	inspiredStatus       = "inspired"
	inspiredDie          = "die"
)

var (
	_ GivingFeature       = (*RecklessAttack)(nil)
	_ GivingFeature       = (*StepOfTheWind)(nil)
	_ GivingFeature       = (*PatientDefense)(nil)
	_ GivingFeature       = (*BardicInspiration)(nil)
	_ actions.GivesStatus = (*RecklessAttack)(nil)
	_ actions.GivesStatus = (*StepOfTheWind)(nil)
	_ actions.GivesStatus = (*PatientDefense)(nil)
	_ actions.GivesStatus = (*BardicInspiration)(nil)
)

// StatusGiven is the status Reckless Attack gives its user: reckless_attack.
func (r *RecklessAttack) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: recklessAttackStatus}}
}

// StatusGiven is the status Step of the Wind's Disengage gives its user:
// disengaging. Its Dash gives none.
func (s *StepOfTheWind) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: disengagingStatus}}
}

// StatusGiven is the status Patient Defense's Dodge gives its user: dodging.
func (p *PatientDefense) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: dodgingStatus}}
}

// StatusGiven is the status Bardic Inspiration gives the creature inspired,
// never the bard: inspired with its die. The bard is its giver, filled by
// whoever gives it.
func (b *BardicInspiration) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectOther, Status: &actions.StatusGiving{
		ID: inspiredStatus, With: map[string]any{inspiredDie: BardicInspirationDie},
	}}
}

// given is the feature's giving as the value a landed use returns.
func given(g actions.GivesStatus) *actions.EffectProfile {
	profile := g.StatusGiven()
	return &profile
}
