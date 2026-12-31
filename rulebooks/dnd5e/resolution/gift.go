// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// giftMachine runs an ability that is only its price: a description with no
// profile whose cost gives a turn slot or banks capacity (OnlyItsPrice on the
// description). Action Surge gives a slot; Step of the Wind's Dash banks
// movement.
//
// # It lands nothing
//
// The charge and the gift both happen at the door, in one [combat.Pay], before
// this machine's step runs; the price is the whole of the ability. The step
// therefore changes no sheet and publishes nothing. It reports what the price
// gave, in the shape an activation that banks something already reports
// ([EffectCapacityGranted], [ActivationOutcome.GrantedCapacity]), so a session
// projects it with no new code.
//
// # Its payment is not optional
//
// A call that sent no payment, or another one, would report a gift nobody was
// given. [Input.Validate] refuses those before anything loads: see
// [Input.validateOnlyItsPrice].
type giftMachine struct {
	ref     string
	actorID string
	// price is the description's own cost, cloned: what it charges and
	// what it gives. The payment must be exactly it.
	price *combat.SpendProfile
	words string
}

// newGift builds the machine for a description that is only its price. The
// actor is [ActionInput.AttackerID]. An empty actor is refused, and so is any
// named target other than the actor: the gift lands on nobody. The actor named
// as the one target is accepted. Refusals are [ErrBadAction]. It needs no
// roller.
func newGift(in *ActionInput, normalizedTargetIDs []string) (Machine, error) {
	definition := in.Definition.Clone()
	ref := definition.Ref.String()
	if in.AttackerID == "" {
		return nil, fmt.Errorf("%w: %s was used by nobody", ErrBadAction, ref)
	}
	if len(normalizedTargetIDs) > 1 || (len(normalizedTargetIDs) == 1 && normalizedTargetIDs[0] != in.AttackerID) {
		return nil, fmt.Errorf("%w: %s gives to its user and names nobody else; got targets %v",
			ErrBadAction, ref, normalizedTargetIDs)
	}

	return &giftMachine{
		ref:     ref,
		actorID: in.AttackerID,
		price:   definition.Cost,
		words:   combat.GrantedWords(definition.Cost),
	}, nil
}

// Start is pure preflight: the actor must be in the run. It yields the one
// step, which lands nothing and reports the gift. A gift measured in its
// payer's speed (a Dash) reports the feet the door banked: the character's
// speed now, the read the door filled the price from ([measuredAtSpeed]).
func (m *giftMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	_, isCharacter := cast.Character(m.actorID)
	_, isMonster := cast.Monster(m.actorID)
	if !isCharacter && !isMonster {
		return nil, fmt.Errorf("%w: %s was used by %q, who is not in the run", ErrBadAction, m.ref, m.actorID)
	}
	words := m.words
	if isCharacter && m.price != nil && len(m.price.GrantsInSpeeds) > 0 {
		speed, err := cast.speed(m.actorID)
		if err != nil {
			return nil, err
		}
		measured, err := m.price.AtSpeed(speed.Feet)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrBadAction, m.ref, err)
		}
		words = combat.GrantedWords(measured)
	}

	return Gather{
		name: fmt.Sprintf("give %s for %s", m.ref, m.actorID),
		run: func(context.Context, events.EventBus) (Step, error) {
			return Done{Outcome: ActivationOutcome{
				Ability:         m.ref,
				GrantedCapacity: words,
				Effects: []ActivationEffect{{
					Kind: EffectCapacityGranted, TargetID: m.actorID, Description: words,
				}},
			}}, nil
		},
	}, nil
}

// validateOnlyItsPrice refuses what a gift alone requires of its payment.
// The gift IS the cost, so a call that carried no cost, a malformed one, a
// cost that charges nothing, or another payer's would report a gift that was
// never given. Whether the payment is the description's price is asked after
// it, for every described machine alike ([Input.validateDescribedPrice]). It
// runs in Validate, before the world is loaded and before anything is
// charged, because Start never sees the cost.
func (in *Input) validateOnlyItsPrice() error {
	m, ok := in.Machine.(*giftMachine)
	if !ok {
		return nil
	}
	if in.Cost == nil || in.Cost.Profile == nil {
		return fmt.Errorf("%w: %s is only its price and carries none", ErrBadAction, m.ref)
	}
	if err := in.Cost.validate(); err != nil {
		return fmt.Errorf("%w: %s's payment: %w", ErrBadAction, m.ref, err)
	}
	if !chargesSomething(in.Cost.Profile) {
		return fmt.Errorf("%w: %s is only its price and its price charges nothing", ErrBadAction, m.ref)
	}
	return nil
}

// actor is the gift's ref and its user, who pays for it
// ([Input.validatePayer]).
func (m *giftMachine) actor() (string, string) { return m.ref, m.actorID }

// describedPrice is the price a gift is held to: its description's cost.
func (m *giftMachine) describedPrice() (string, *combat.SpendProfile, bool) {
	return m.ref, m.price, true
}
