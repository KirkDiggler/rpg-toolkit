// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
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

// ErrCannotReact is a payment refused because a status the payer holds
// answers Can for "react" with a Cannot: turned, anything that takes
// reactions away and leaves actions. Like [ErrCannotAct] it always comes
// wrapped with [ErrCannotPay].
var ErrCannotReact = errors.New("resolution: the actor cannot react")

// cannotAct refuses the statuses path's payment of a price that acts when
// the payer holds a status that says it cannot act, naming every such
// status. A price acts when it spends an action, bonus action or reaction,
// or a swing banked by one (attack, off-hand, martial arts, flurry);
// movement has its own question ([ErrCannotMove]), a death save is what a
// creature that cannot act still makes, and an object interaction is not
// an action. On the legacy path, with no courier, or for a price that does
// not act, it asks nothing.
//
// A price that spends a reaction asks reacting too ([cannotReact]): the
// one place every reaction's price is asked, so an opportunity attack,
// Shield, Warding Flare or Protection is not offered to a holder that
// cannot react ([courier.canPay] passes the offer over), and no door
// takes a reaction from one.
//
// Errors: [ErrCannotPay] with [ErrCannotAct] or [ErrCannotReact]; the
// question's.
func cannotAct(cast *Participants, cost *Cost) error {
	if cost == nil || !acts(cost.Profile) || cast == nil || cast.courier == nil {
		return nil
	}
	by, err := cannotBy(cast, cost.PayerID, status.CanAct)
	if err != nil {
		return err
	}
	if len(by) > 0 {
		return fmt.Errorf("%w: %w: %q holds %s", ErrCannotPay, ErrCannotAct, cost.PayerID, strings.Join(by, ", "))
	}
	if cost.Profile.Slots[coreCombat.ActionReaction] <= 0 {
		return nil
	}
	return cannotReact(cast, cost.PayerID)
}

// cannotReact refuses a reaction to member when a status it holds answers
// Can for "react" with a Cannot, naming every such status. Acting is asked
// by [cannotAct] first, so only what takes reacting alone is named here.
// With no courier it asks nothing.
//
// Errors: [ErrCannotPay] with [ErrCannotReact]; the question's.
func cannotReact(cast *Participants, member string) error {
	if cast == nil || cast.courier == nil {
		return nil
	}
	by, err := cannotBy(cast, member, status.CanReact)
	if err != nil {
		return err
	}
	if len(by) > 0 {
		return fmt.Errorf("%w: %w: %q holds %s", ErrCannotPay, ErrCannotReact, member, strings.Join(by, ", "))
	}
	return nil
}

// cannotBy is every status member holds that answers Can for what with a
// Cannot naming what, each once, in the order said.
func cannotBy(cast *Participants, member string, what generic.Value) ([]string, error) {
	said, err := cast.courier.ask(courierEvent{Holder: member, Event: generic.Event{
		Subject: status.Can, Facts: generic.Facts{status.FacetWhat: what},
	}})
	if err != nil {
		return nil, err
	}
	var by []string
	for _, s := range said {
		if c, ok := s.Do.(status.Cannot); ok && slices.Contains(c.What, what) && !slices.Contains(by, s.Status) {
			by = append(by, s.Status)
		}
	}
	return by, nil
}

// slotReader is a sheet's reaction slot read, all [reactionLeft] asks of it.
type slotReader interface{ CanReact() bool }

// reactionLeft is whether target may take a reaction now: a reaction slot
// left on its sheet (the sheet's CanReact, which folds in what takes
// acting away) and no status that takes reacting away ([cannotReact]).
// The sheet's slot read does not yet ask reacting (rulebook follow-up), so
// a door that reads the slot reads it here.
//
// Errors: the question's.
func reactionLeft(cast *Participants, id string, target slotReader) (bool, error) {
	if !target.CanReact() {
		return false, nil
	}
	if err := cannotReact(cast, id); errors.Is(err, ErrCannotReact) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, nil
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
