// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"slices"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// compile-time proof the striker seam also answers the composition's cornered
// Dodge: the same actor, bound to the same scope, as for a run.
var _ encounter.Dodger = strikerSeam{}

// Dodge is the sheet half of a cornered compelled walker's Dodge
// (rpg-project#1949, call 21b): a turned creature with nowhere farther to go
// spends its action and holds the rulebook's dodging status. The composition
// has already decided (the walker is cornered, its compulsion answers dodge,
// the facts [sheetSeam.readFacts] just gave it say an action is left) and it
// tells the stayed beat that says `dodged` itself, so this records NOTHING.
//
// TWO SHEETS, TWO DOORS, one status:
//
//   - A MONSTER pays [monster.CostOfDodge] at resolution's action door
//     ([resolution.NewAction]), described as the rulebook's Dodge: its ref,
//     name and words, the price the monster package states, and the status
//     the rulebook's Dodge gives ([combatabilities.Dodge.StatusGiven]). The
//     action door, not the driven activation, because resolution has no
//     driven Dodge arm (its driven arms are Disengage and Dash) — a finding,
//     recorded in the run record. The status is given where the output lands,
//     as a monster's described ability's is ([strikerSeam.Activate]).
//   - A CHARACTER pays her action through resolution's player arm of the
//     rulebook's Dodge ([resolution.NewActivation]), which charges it from her
//     own sheet and gives dodging, as her own Dodge would.
//
// Landed on the LIVE encounter, mid-verb, with no Record: nothing is adopted
// or committed here, and the verb's own commit persists the sheet.
//
// Errors are malfunctions and abort the caller's verb: [ErrNoMember] for
// somebody the encounter does not hold, and whatever resolution refuses,
// translated as an activation's refusals are.
func (s strikerSeam) Dodge(ctx context.Context, enc *encounter.Encounter, member encounter.MemberID) error {
	roster, err := enc.Members()
	if err != nil {
		return fmt.Errorf("dodge: %w", translate(err))
	}
	if !slices.ContainsFunc(roster, func(m encounter.Member) bool { return m.ID == member }) {
		return fmt.Errorf("dodge: member %q: %w", member, ErrNoMember)
	}
	cast, err := s.m.castFor(ctx, s.scope, roster, nil)
	if err != nil {
		return fmt.Errorf("dodge: %w", err)
	}

	ask := resolutionAsk{Live: enc, Participants: cast}
	// What gave the dodging it owes, recorded on it: the Dodge itself.
	dueFrom := status.OriginOfRef(refs.CombatAbilities.Dodge())
	if sheet, found := npcSheet(s.scope.data, string(member)); found {
		price, err := monster.CostOfDodge(&monster.CostOfDodgeInput{Sheet: sheet})
		if err != nil {
			return fmt.Errorf("dodge: member %q: %w", member, err)
		}
		dodge := combatabilities.NewDodge(string(member))
		effect := dodge.StatusGiven()
		definition := combatActions.Definition{
			Ref:         *dodge.Ref(),
			Name:        dodge.Name(),
			Description: dodge.Description(),
			Cost:        combatActions.CloneSpendProfile(price.Cost),
			Effect:      &effect,
		}
		game, err := s.scope.game()
		if err != nil {
			return fmt.Errorf("dodge: %w", err)
		}
		application, err := s.scope.givingApplicationID(game, effect.Status.ID, member, string(member))
		if err != nil {
			return fmt.Errorf("dodge: %w", err)
		}
		ask.Machine, err = s.m.newAction(s.scope, &resolution.ActionInput{
			AttackerID:          string(member),
			Definition:          definition,
			Roller:              &diceSeam{roller: s.m.dice},
			StatusApplicationID: application,
		})
		if err != nil {
			return fmt.Errorf("dodge: %w", translateResolution(err))
		}
		ask.Cost = &resolution.Cost{PayerID: string(member), Profile: price.Cost}
	} else {
		ask.Machine, err = s.m.newActivation(s.scope, &resolution.ActivationInput{
			MemberID:      string(member),
			Ability:       refs.CombatAbilities.Dodge(),
			Roller:        &diceSeam{roller: s.m.dice},
			ApplicationID: activationApplicationID(s.scope.session, refs.CombatAbilities.Dodge().ID, member),
		})
		if err != nil {
			return fmt.Errorf("dodge: %w", translateResolution(err))
		}
	}

	// THE VERB'S OWN ENCOUNTER, lent, mid-verb (rpg-project#753, T12).
	out, err := s.m.resolve(ctx, s.scope, ask)
	if err != nil {
		return fmt.Errorf("dodge: %w", translateResolution(err))
	}
	activated, ok := out.Outcome.(resolution.ActivationOutcome)
	if !ok {
		return fmt.Errorf("dodge: %w: activation produced %T", ErrInvalidWorld, out.Outcome)
	}

	// No Record: the stayed beat the composition appends after this returns
	// says the walker dodged, and a second telling would say it twice.
	if _, err := s.m.land(ctx, s.scope, out, &landing{
		Live: enc, DueFrom: dueFrom, Ended: removalsOf(activated.Effects),
	}); err != nil {
		return fmt.Errorf("dodge: %w", err)
	}
	return nil
}
