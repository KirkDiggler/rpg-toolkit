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
// description its machine was built from: another slot, no pool or more of
// one, capacity spent or banked otherwise, or a cost whose profile is nil
// where the price charges something. The rulebook says what differs
// ([combat.SpendProfile.Differs]); this door only asks. A malformed payment
// is refused first, in the cost's own words ([Cost.validate]). Refusals are
// [ErrBadAction] and come before anything loads or is paid.
//
// A nil [Input.Cost] is not held: it is this door's free action ("only a
// caller that compiled a price passes one"), and the door charges nothing.
// A gift refuses it for its own reason ([Input.validateOnlyItsPrice]).
// Every session door that runs a described machine sends the description's
// cost; a host that sends none charges nothing, which is the documented
// contract of [Input.Cost] and is not changed here.
func (in *Input) validateDescribedPrice() error {
	priced, ok := in.Machine.(describedPriced)
	if !ok || in.Cost == nil {
		return nil
	}
	ref, price, held := priced.describedPrice()
	if !held {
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
