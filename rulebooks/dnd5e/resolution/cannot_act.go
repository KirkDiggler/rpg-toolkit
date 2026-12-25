// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ErrCannotAct is a payment refused because a status the payer holds
// answers Can for "act" with a Cannot: asleep, stunned, anything that
// takes actions, bonus actions and reactions away. It always comes
// wrapped with [ErrCannotPay], which is what the legacy path answered for
// the same creature (its condition emptied the economy), so a caller that
// words a payment refusal still matches; one that wants the reason
// matches this.
var ErrCannotAct = errors.New("resolution: the actor cannot act")

// cannotAct refuses the statuses path's payment of a price that acts when
// the payer holds a status that says it cannot act, naming every such
// status. A price acts when it spends an action, bonus action or reaction,
// or a swing banked by one (attack, off-hand, martial arts, flurry);
// movement has its own question ([ErrCannotMove]), a death save is what a
// creature that cannot act still makes, and an object interaction is not
// an action. On the legacy path, with no courier, or for a price that does
// not act, it asks nothing.
//
// Errors: [ErrCannotPay] with [ErrCannotAct]; the question's.
func cannotAct(cast *Participants, cost *Cost) error {
	if cost == nil || !acts(cost.Profile) || cast == nil || callShape(cast) != shapeStatuses {
		return nil
	}
	said, err := cast.courier.ask(courierEvent{Holder: cost.PayerID, Event: generic.Event{
		Subject: status.Can, Facts: generic.Facts{status.FacetWhat: status.CanAct},
	}})
	if err != nil {
		return err
	}
	var by []string
	for _, s := range said {
		if c, ok := s.Do.(status.Cannot); ok && slices.Contains(c.What, status.CanAct) && !slices.Contains(by, s.Status) {
			by = append(by, s.Status)
		}
	}
	if len(by) > 0 {
		return fmt.Errorf("%w: %w: %q holds %s", ErrCannotPay, ErrCannotAct, cost.PayerID, strings.Join(by, ", "))
	}
	return nil
}

// acts says whether p spends what acting spends: a slot, or a swing.
func acts(p *combat.SpendProfile) bool {
	if p == nil {
		return false
	}
	for _, n := range p.Slots {
		if n > 0 {
			return true
		}
	}
	for k, n := range p.Capacity {
		switch k {
		case combat.CapacityMovement, combat.CapacityDeathSave, combat.CapacityObjectInteraction:
		default:
			if n > 0 {
				return true
			}
		}
	}
	return false
}
