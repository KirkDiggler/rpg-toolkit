// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
)

// The rulebook statuses (status.Rulebook) these features' uses give, beside
// the conditions their Activate publishes, and inspired's hole for its die.
const (
	recklessAttackStatus = "reckless_attack"
	disengagingStatus    = "disengaging"
	inspiredStatus       = "inspired"
	inspiredDie          = "die"
)

var (
	_ actions.GivesStatus = (*RecklessAttack)(nil)
	_ actions.GivesStatus = (*StepOfTheWind)(nil)
	_ actions.GivesStatus = (*BardicInspiration)(nil)
)

// StatusGiven is the status Reckless Attack gives its user: reckless_attack,
// beside the reckless attack condition [RecklessAttack.Activate] publishes.
func (r *RecklessAttack) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: recklessAttackStatus}}
}

// StatusGiven is the status Step of the Wind's Disengage gives its user:
// disengaging, beside the disengaging condition [StepOfTheWind.Activate]
// publishes. Its Dash gives none.
func (s *StepOfTheWind) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: disengagingStatus}}
}

// StatusGiven is the status Bardic Inspiration gives the creature inspired,
// never the bard: inspired with its die, beside the inspired condition
// [BardicInspiration.Activate] publishes. The bard is its giver, filled by
// whoever gives it.
func (b *BardicInspiration) StatusGiven() actions.EffectProfile {
	return actions.EffectProfile{To: actions.EffectOther, Status: &actions.StatusGiving{
		ID: inspiredStatus, With: map[string]any{inspiredDie: conditions.InspiredDie},
	}}
}
