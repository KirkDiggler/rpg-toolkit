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

// actingMachine is a machine run for the one member who acts in it: a
// cast, an effect, a gift (and so a thing's activation and a reaction's
// effect), an activation, a strike (an opportunity attack's attacker is the
// one who reacts) and a sequence. Who acts is who pays
// ([Input.validatePayer]). Every other machine is not priced at this door
// yet, and each says what lifts it:
//   - a boundary, a save, a contest, a giving, an obeying and a place
//     closing are run for no one who acts; a price for one would first need
//     an actor to name;
//   - a resumed machine is paid from its pause's own price ([Pause.Cost]);
//   - a movement step and standing up are one actor() away: no caller
//     prices them here today (a reaction during a move is charged as it is
//     taken), and a forced move's mover did not choose it;
//   - a commanded creature (a Beast Master's companion, the ally of a
//     Commander's Strike) acts for a payer who is not the actor, and
//     Commander's Strike has two payers: a [Cost] names one PayerID, the
//     older limit this check keeps until a cost can name who commands.
type actingMachine interface {
	// actor is what is done, as a reader is told it, and the member who
	// does it.
	actor() (what, who string)
}

// validatePayer is the one check of who pays (rpg-project#2039): a
// payment's payer is the one who acts in its machine ([actingMachine]).
// Another's sheet paying would leave the actor's untouched while the actor
// acts. A machine that names no one who acts is not priced at this door
// yet ([actingMachine] names what lifts each); until then a payment would
// be charged to whoever a caller named, for nothing they did. A nil cost
// names no payer and is held, or not, by the machine's own price rule
// ([Input.validateDescribedPrice], [Input.validateOnlyItsPrice]). A
// malformed cost is left to the checks after this one, which refuse it in
// its own words ([Cost.validate]). The payer refusals are [ErrBadAction]
// and come before anything loads or is paid.
//
// A resumed machine is paid at its resume from the pause's own price
// ([Pause.Cost]), by the one the pause asked, never through [Input.Cost].
func (in *Input) validatePayer() error {
	if in.Cost == nil {
		return nil
	}
	if in.Cost.validate() != nil {
		return nil // a malformed cost is refused in its own words, by the checks after this one
	}
	m, ok := in.Machine.(actingMachine)
	if !ok {
		return fmt.Errorf("%w: this interaction names no one who acts and is not priced at this door yet: %q was named to pay",
			ErrBadAction, in.Cost.PayerID)
	}
	what, who := m.actor()
	if in.Cost.PayerID != who {
		return fmt.Errorf("%w: %s is paid by the one who acts: %q acts, %q was named to pay",
			ErrBadAction, what, who, in.Cost.PayerID)
	}
	return nil
}
