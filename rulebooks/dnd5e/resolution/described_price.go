// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// describedPriced is a machine whose payment is held to a price it holds:
// a machine built from a description whose cost is the whole price, so the
// payment must be exactly that cost (rpg-project#2011). describedPrice
// answers the description's ref, its price, and whether this machine is
// held to it. A machine rebuilt from a pause answers false: it was paid at
// its first door, and the pause's own check holds the frozen price
// ([samePrice]).
//
// Which machines carry a reference price, and why the others do not, is the
// table in ARCHITECTURE.md ("A payment is held to its reference price").
type describedPriced interface {
	describedPrice() (ref string, price *combat.SpendProfile, ok bool)
}

// validateDescribedPrice refuses a payment that is not the price of the
// description its machine was built from: no payment where the price
// charges something, another slot, no pool or more of one, capacity spent
// or banked otherwise, or a cost whose profile is nil where the price
// charges something. The rulebook says what differs
// ([combat.SpendProfile.Differs]); this door only asks. A malformed payment
// is refused first, in the cost's own words ([Cost.validate]). Refusals are
// [ErrBadAction] and come before anything loads or is paid.
//
// A nil [Input.Cost] is this door's free action only for a description
// whose price charges nothing: such a description runs with none. For one
// whose price charges something, a nil cost would be the price unchecked
// under free's name, so it is refused (rpg-project#2035). A gift refuses a
// nil cost for its own reason ([Input.validateOnlyItsPrice]).
func (in *Input) validateDescribedPrice() error {
	priced, ok := in.Machine.(describedPriced)
	if !ok {
		return nil
	}
	ref, price, held := priced.describedPrice()
	if !held {
		return nil
	}
	if in.Cost == nil {
		if chargesSomething(price) {
			return fmt.Errorf("%w: %s has a price and was sent no payment", ErrBadAction, ref)
		}
		return nil
	}
	if err := in.Cost.validate(); err != nil {
		return fmt.Errorf("%w: %s's payment: %w", ErrBadAction, ref, err)
	}
	if differs := price.Differs(in.Cost.Profile); differs != "" {
		return fmt.Errorf("%w: %s is paid other than its price: its price %s, the other being the payment",
			ErrBadAction, ref, differs)
	}
	return nil
}

// describedUser is a machine built for one user from a description (a
// cast, a gift, an effect, and so a thing's activation and a reaction's
// effect): who uses it is who pays for it.
type describedUser interface {
	// describedUser is the description's ref and the member who uses it.
	describedUser() (ref, user string)
}

// validateDescribedPayer is the one check that a machine built for one
// user from a description ([describedUser]) is paid by that user: another's
// sheet paying would leave the user's untouched while the user acts. A nil
// cost names no payer and is held, or not, by the machine's own price rule
// ([Input.validateDescribedPrice], [Input.validateOnlyItsPrice]). The
// refusal is [ErrBadAction], naming both, and comes before anything loads
// or is paid.
func (in *Input) validateDescribedPayer() error {
	m, ok := in.Machine.(describedUser)
	if !ok || in.Cost == nil {
		return nil
	}
	ref, user := m.describedUser()
	if in.Cost.PayerID != user {
		return fmt.Errorf("%w: %s is paid by the one who uses it: %q uses it, %q was named to pay",
			ErrBadAction, ref, user, in.Cost.PayerID)
	}
	return nil
}
