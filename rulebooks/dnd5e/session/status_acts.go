// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// whenGivenCarried names the one giving whose when-given acts the verb
// itself carries out after its record ([carryOutTogether]): its receivers
// and the status's id. The zero value names none.
type whenGivenCarried struct {
	Holders []string
	Status  string
}

// carries says whether c names the giving of status to holder.
func (c whenGivenCarried) carries(holder, status string) bool {
	return c.Status != "" && c.Status == status && slices.Contains(c.Holders, holder)
}

// landActs lands every act a held status's step asked for in one
// resolution call ([resolution.Output.Acts]), in order, into enc, the
// verb's encounter, before the verb records what the call settled. Each
// kind is landed, known to be landed by another route, or refused; none is
// dropped:
//
//   - A TAKEN OFFER ([resolution.TakenOffer]) is the reactor's own beat,
//     told here as the legacy path told a reaction's activation: one
//     activated beat naming the reactor and the offering status (its ref
//     and title), to the activation's audience. It is recorded once, where
//     resolution heard the answer (the immediate take or the resume), and
//     ahead of the beats the choice caused, which the verb records after
//     this. Session compiles nothing: who took it and what is told are the
//     rules'.
//   - A MOVE ([resolution.StatusAct.Move]) is refused: no verb carries out
//     a move a status directs ([ErrUnlandedAct]).
//   - WHAT A STATUS DOES WHEN GIVEN (fade out, words, fade in, rounds,
//     relocate, a heal) is landed by another route only for the giving the
//     verb names (carried), which carries them out itself after its record
//     ([carryOutTogether]): [Manager.Activate], a thing's status's acts over
//     [resolution.ActivationOutcome.WhenGiven]; a line's or a state's
//     giving ([Manager.askGivingOnStatuses]), its receivers' acts over
//     [resolution.GiveStatusReceiverOutcome.WhenGiven]. A heal is applied
//     to the sheet by the rules themselves and travels on those same lists.
//     Any other giving's acts (a cast's, a status giving another, an
//     activation that does not carry them out) are refused
//     ([ErrUnlandedAct]).
//
// Errors: [ErrUnlandedAct]; the encounter's refusal of the beat.
func landActs(enc *encounter.Encounter, carried whenGivenCarried, acts []resolution.StatusAct) error {
	for _, act := range acts {
		switch {
		case act.Taken != nil:
			if _, err := enc.RecordActivation(&encounter.RecordActivationInput{
				Actor:   encounter.MemberID(act.Taken.By),
				Ability: encounter.ActivationIdentity{Ref: act.Taken.Ref, Name: act.Taken.Name},
			}); err != nil {
				return fmt.Errorf("%s's %s taken: %w", act.Taken.By, act.Taken.Name, translate(err))
			}
		case act.Move != nil:
			return fmt.Errorf("%w: %s's %s moves them (%s from %q), and no verb carries out a move a status directs",
				ErrUnlandedAct, act.Holder, act.Status, act.Move.Policy, act.Move.AnchorID)
		case carried.carries(act.Holder, act.Status):
			// Landed by the verb that gave it: see the doc above.
		default:
			return fmt.Errorf("%w: %s's %s did %q when given, by a giving whose verb does not carry it out",
				ErrUnlandedAct, act.Holder, act.Status, act.Done.Kind)
		}
	}
	return nil
}
