// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// wieldAttackOffers asks resolution, once, to wield every compiled Attack
// offer's definition the way the strike will ([resolution.WieldAttacks],
// rpg-project#2061): a hand's and a granted attack's alike (the Martial Arts
// bonus strike, a capacity's attack). Each offer gets its wielded
// definition, or the reason its statuses refuse it ([compiledOffer.wielded],
// [compiledOffer.wieldRefused]). Session derives nothing: the die, the
// ability and what the rows are asked about are resolution's answer.
//
// An actor whose sheet did not load compiled no Attack, so nothing is asked.
//
// Errors: [ErrBadCharacter] for a sheet or game resolution refuses to wield
// over, its account carried as text.
func wieldAttackOffers(ctx context.Context, actor actorSheet, game *status.Game, offers []compiledOffer) error {
	if actor.record == nil {
		return nil
	}
	var at []int
	var definitions []combatActions.Definition
	for i := range offers {
		if offers[i].declaration.Verb == VerbAttack && offers[i].attack != nil {
			at = append(at, i)
			definitions = append(definitions, *offers[i].attack)
		}
	}
	if len(definitions) == 0 {
		return nil
	}
	out, err := resolution.WieldAttacks(ctx, &resolution.WieldAttacksInput{
		Character: actor.record, Game: game, Definitions: definitions,
	})
	if err != nil {
		return fmt.Errorf("member %q: %w: wield attacks: %v", actor.record.ID, ErrBadCharacter, err)
	}
	if len(out.Attacks) != len(definitions) {
		return fmt.Errorf("member %q: %w: wield attacks answered %d of %d", actor.record.ID, ErrInvalidWorld,
			len(out.Attacks), len(definitions))
	}
	for j, i := range at {
		answer := out.Attacks[j]
		if refused := swingRefused(answer.Refused, answer.RefusedFor); refused != nil {
			refuseSwing(&offers[i], refused)
			continue
		}
		wielded := answer.Definition
		offers[i].wielded = &wielded
		offers[i].wieldedAs = &answer
	}
	return nil
}

// refuseSwing marks an Attack offer whose statuses refuse its swing: it is
// unavailable, saying why in the refusal's own words, and pressing its
// selector answers with that refusal ([selectCompiledOffer]), never the
// unwielded strike and never stale.
func refuseSwing(offer *compiledOffer, refused error) {
	offer.wieldRefused = refused
	offer.unreadable = refused
	offer.declaration.Available = false
	offer.declaration.Why = &Shortfall{Reason: ShortfallUnavailable, Text: refused.Error()}
}
