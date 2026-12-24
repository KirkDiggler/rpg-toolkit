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

// checkActs reads every act a held status's step asked for in one
// resolution call ([resolution.Output.Acts], [resolution.CheckOutput.Acts]),
// before anything of the call is written, and returns the offers taken, in
// order, for [recordTakes]. Each kind is landed, known to be landed by
// another route, or refused; none is dropped:
//
//   - A TAKEN OFFER ([resolution.TakenOffer]) is returned, to be told as the
//     reactor's own beat by [recordTakes] where the verb's landing places it.
//   - A MOVE ([resolution.StatusAct.Move]) is refused: no verb carries out
//     a move a status directs ([ErrUnlandedAct]).
//   - WHAT A STATUS DOES WHEN GIVEN (fade out, words, fade in, rounds,
//     relocate, a heal) is landed by another route only for the giving the
//     verb names (carried), which carries them out itself after its record
//     ([carryOutTogether]): [Manager.Activate], a thing's status's acts over
//     [resolution.ActivationOutcome.WhenGiven]; a line's or a state's
//     giving on statuses, its receivers' acts over
//     [resolution.GiveStatusReceiverOutcome.WhenGiven]. A heal is applied
//     to the sheet by the rules themselves and travels on those same lists.
//     Any other giving's acts (a cast's, whose outcome carries none; a
//     status giving another; an activation that does not carry them out)
//     are refused ([ErrUnlandedAct]).
//
// Errors: [ErrUnlandedAct].
func checkActs(carried whenGivenCarried, acts []resolution.StatusAct) ([]resolution.TakenOffer, error) {
	var takes []resolution.TakenOffer
	for _, act := range acts {
		switch {
		case act.Taken != nil:
			takes = append(takes, *act.Taken)
		case act.Move != nil:
			return nil, fmt.Errorf("%w: %s's %s moves them (%s from %q), and no verb carries out a move a status directs",
				ErrUnlandedAct, act.Holder, act.Status, act.Move.Policy, act.Move.AnchorID)
		case carried.carries(act.Holder, act.Status):
			// Landed by the verb that gave it: see the doc above.
		default:
			return nil, fmt.Errorf("%w: %s's %s did %q when given, by a giving whose verb does not carry it out",
				ErrUnlandedAct, act.Holder, act.Status, act.Done.Kind)
		}
	}
	return takes, nil
}

// recordTakes is THE ONE PLACE A TAKEN OFFER IS TOLD: each take, in order,
// as the reactor's own activated beat, the way the legacy path told a
// reaction's activation: the reactor, and the offering status by its ref and
// title, to the activation's audience. Session compiles nothing: who took
// it and what is told are the rules'. Where in the story it lands is the
// caller's: after the beat it answers, before what it caused
// ([placeTakes]).
//
// Errors: the encounter's refusal of a beat.
func recordTakes(enc *encounter.Encounter, takes []resolution.TakenOffer) error {
	for _, taken := range takes {
		if _, err := enc.RecordActivation(&encounter.RecordActivationInput{
			Actor:   encounter.MemberID(taken.By),
			Ability: encounter.ActivationIdentity{Ref: taken.Ref, Name: taken.Name},
		}); err != nil {
			return fmt.Errorf("%s's %s taken: %w", taken.By, taken.Name, translate(err))
		}
	}
	return nil
}

// placeTakes splits a landing's takes by where each is told: before the
// verb's own record (first), or after it (after). A take whose save the
// landing tells after the record ([resolution.SaveToTell.Source]) answered
// a beat the record tells: Wrath of the Storm answers the hit, so it reads
// after the hit and before its save. Every other take caused what the
// record tells (Warding Flare, the swing it hindered) and precedes it.
//
// The record is one call, so a take that answers its first beat and caused
// its next (a Flare against a spell attack: the cast, then the roll) is told
// before the whole record: the encounter's cast record carries no take.
func placeTakes(takes []resolution.TakenOffer, saved []resolution.SaveToTell) (first, after []resolution.TakenOffer) {
	for _, taken := range takes {
		if slices.ContainsFunc(saved, func(save resolution.SaveToTell) bool { return save.Source.Ref == taken.Ref }) {
			after = append(after, taken)
			continue
		}
		first = append(first, taken)
	}
	return first, after
}

// holdTakes keeps a check's takes on the verb's scope until the verb
// tells them ([writeScope.tellHeldTakes]) ahead of the beat the check
// lands, or its commit does.
func (s *writeScope) holdTakes(takes []resolution.TakenOffer) {
	s.heldTakes = append(s.heldTakes, takes...)
}

// tellHeldTakes tells every take [writeScope.holdTakes] kept, once, into
// the verb's encounter ([recordTakes]).
//
// Errors: [recordTakes]'s.
func (s *writeScope) tellHeldTakes() error {
	if len(s.heldTakes) == 0 || s.enc == nil {
		return nil
	}
	takes := s.heldTakes
	s.heldTakes = nil
	return recordTakes(s.enc, takes)
}
