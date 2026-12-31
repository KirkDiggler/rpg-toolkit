// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// EffectState is how one status's effect bears on a declared action, as
// the player sees it (rpg-project#520). A closed set mirrored from the
// rulebook's own answer rather than imported across the seam (S2).
type EffectState string

const (
	// EffectApplies means the effect's rule applies to this action.
	EffectApplies EffectState = "applies"
	// EffectDoesNotApply means the rule was asked and does not apply, for
	// the reason the row carries. The row stays visible.
	EffectDoesNotApply EffectState = "does_not_apply"
	// EffectDepends means the rule needs a fact the actor does not know yet —
	// most often which target, or who stands beside it.
	EffectDepends EffectState = "depends"
	// EffectNotBearing means the action asks nothing of the effect: what the
	// status carries that this action is not about (Rage's advantage on
	// Strength saves, on a swing), with no when weighed. It is not
	// [EffectDoesNotApply], which is a rule asked and refused.
	EffectNotBearing EffectState = "not_bearing"
)

// EffectParticipation says whether an effect joins the action as it is taken
// or is offered as a choice afterwards.
type EffectParticipation string

const (
	// ContributesNow means the effect joins the action's own calculation.
	ContributesNow EffectParticipation = "contributes_now"
	// LaterChoice means the effect is offered later — Bardic Inspiration after
	// the roll — and is never shown as already added.
	LaterChoice EffectParticipation = "later_choice"
	// ParticipationUnknown means what the effect does, and so whether it
	// joins now or later, is not known: the row is for a status that cannot
	// be read (its state is [EffectDepends]). A client shows the status and
	// claims neither that it adds now nor that it is offered later.
	ParticipationUnknown EffectParticipation = "unknown"
)

// attachEffectsInput is what [attachEffects] reads: the encounter the actor
// observes from, the actor's own already-loaded sheet, and the offers Afford
// just compiled.
type attachEffectsInput struct {
	// Encounter is the loaded world Afford compiled from.
	Encounter *encounter.Encounter
	// Member is the acting member, whose observed context the rows draw on.
	Member string
	// Actor is the sheet compileOffersFor compiled from — never a second load,
	// and never attached to a bus.
	Actor *character.Character
	// Offers are Afford's compiled offers. Their declarations gain rows in
	// place; nothing else on them is touched.
	Offers []compiledOffer
	// Game is the session's game of statuses ([Manager.statusesGame]; nil while statuses are not live), which InformAttack
	// loads the actor's held statuses from.
	Game *status.Game
}

// attachEffects writes status rows onto the declarations Afford compiled
// (rpg-project#520, session-plan P5). It runs ONLY in [Manager.Afford],
// after compileOffersFor and never on an execution caller of it, so a row
// can never refuse, alter or select a command: the rows are written after
// every gate and selector is already settled, and no verb ever compiles
// them.
//
// Session carries and projects; it decides nothing. The rows are
// [resolution.InformAttack]'s answers, drawn from the actor's own observed
// context — read at most once per call, and only when some offer has rows
// to carry — and the actor's own statuses over the game. Each compiled
// Attack, and each compiled Cast whose definition makes a spell attack, is
// asked about its own candidates in candidate order, and [attachStatusRows]
// writes the answers onto the declaration and its candidates.
//
// Every other declaration is left without rows: blockers, which compiled no
// attack, and every verb whose action makes no attack roll.
//
// Errors, each failing Afford closed: the observed context cannot be read, a
// compiled Attack carries no attack profile, InformAttack refuses, or a row
// arrives with a state or a when this seam has no word for, or with a
// candidate unanswered.
func attachEffects(in *attachEffectsInput) error {
	var observed *encounter.ObservedContextOutput
	for i := range in.Offers {
		offer := &in.Offers[i]
		attack, informs := informedAttackOf(offer)
		if !informs {
			continue
		}
		if attack == nil {
			return fmt.Errorf("effect rows: compiled attack %s carries no attack profile: %w",
				offer.attack.Ref.String(), ErrBadAttack)
		}
		var err error
		if observed == nil {
			if observed, err = in.Encounter.ObservedContext(&encounter.ViewInput{
				Member: encounter.MemberID(in.Member),
			}); err != nil {
				return fmt.Errorf("effect rows: %w", translate(err))
			}
		}

		targets := make([]string, 0, len(offer.declaration.Candidates))
		for _, candidate := range offer.declaration.Candidates {
			targets = append(targets, candidate.Member)
		}
		informed, err := resolution.InformAttack(&resolution.InformAttackInput{
			Observed: observed, Actor: in.Actor, Attack: attack, Targets: targets, Game: in.Game,
		})
		if err != nil {
			return fmt.Errorf("effect rows for %s: %w", offer.declaration.Verb, translateResolution(err))
		}
		if err := attachStatusRows(&offer.declaration, informed); err != nil {
			return fmt.Errorf("status rows for %s: %w", offer.declaration.Verb, err)
		}
	}
	return nil
}

// attachStatusRows writes the preview onto a declaration (session-plan P5):
// the actor's own rows with no target, and per candidate the actor's rows
// against it, the rows of what the actor saw it holding, and the rows of
// what the actor saw anyone else holding (a protector's). A candidate's own
// list keeps only the actor's rows that read differently against it
// ([changedRows]): a row that reads as the declaration's is not repeated.
// Resolution answers every target asked, so a candidate missing from the
// per-target answer fails the read ([ErrBadAttack]).
func attachStatusRows(declaration *Declaration, informed *resolution.InformAttackOutput) error {
	rows, err := statusPreviewRowsOf(informed.StatusRows)
	if err != nil {
		return err
	}
	// A fresh candidate slice: the compiled variants of one verb may have
	// been projected from shared preflight, and each declaration's answers
	// are its own.
	candidates := make([]TargetCandidate, len(declaration.Candidates))
	copy(candidates, declaration.Candidates)
	for j := range candidates {
		member := candidates[j].Member
		mine, answered := informed.StatusRowsByTarget[member]
		if !answered {
			return fmt.Errorf("resolution gave no status answer for %q: %w", member, ErrBadAttack)
		}
		against, err := statusPreviewRowsOf(mine)
		if err != nil {
			return fmt.Errorf("status rows for %q: %w", member, err)
		}
		candidates[j].StatusRows = changedRows(rows, against)
		if candidates[j].HeldStatusRows, err = statusPreviewRowsOf(informed.StatusRowsHeldByTarget[member]); err != nil {
			return fmt.Errorf("held status rows for %q: %w", member, err)
		}
		if candidates[j].OthersStatusRows, err = statusPreviewRowsOf(informed.StatusRowsOthersByTarget[member]); err != nil {
			return fmt.Errorf("others' status rows for %q: %w", member, err)
		}
	}
	declaration.StatusRows = rows
	declaration.Candidates = candidates
	return nil
}

// changedRows is each row of against that is not, field for field, a row
// of declared: what reads differently with this target in mind. Nil when
// every row reads as declared. A comparison of the rulebook's own rows,
// with no rule in it.
func changedRows(declared, against []StatusPreviewRow) []StatusPreviewRow {
	var out []StatusPreviewRow
	for _, row := range against {
		if !slices.Contains(declared, row) {
			out = append(out, row)
		}
	}
	return out
}

// statusPreviewRowsOf projects the rulebook's status rows onto the wire, field
// for field: the row's id, the holder, the status's ref ([status.RefOf]), its
// title and description, its state, what it does and to what, whether it
// takes effect now or as a later choice, why, and what it came from (its
// kind and id). Nil for no rows.
//
// Errors: a state or a when this seam has no word for ([ErrInvalidWorld]).
func statusPreviewRowsOf(rows []status.Row) ([]StatusPreviewRow, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	out := make([]StatusPreviewRow, 0, len(rows))
	for _, row := range rows {
		state, err := statusStateOf(row.State)
		if err != nil {
			return nil, fmt.Errorf("status row %q of %q: %w", row.Status, row.Who, err)
		}
		participation, err := takesOf(row.Takes)
		if err != nil {
			return nil, fmt.Errorf("status row %q of %q: %w", row.Status, row.Who, err)
		}
		out = append(out, StatusPreviewRow{
			ID: row.ID, Holder: row.Who, Ref: status.RefOf(row.Status).String(), Title: row.Title, Detail: row.Detail,
			State: state, Does: row.Does, To: row.To, Participation: participation, Why: row.Why,
			FromKind: string(row.From.Kind), FromID: row.From.ID, Giver: row.Giver,
		})
	}
	return out, nil
}

// statusStateOf maps a status's answer onto this seam's closed set: "does not
// apply" is [EffectDoesNotApply], "not bearing" ([status.NotBearing]) is
// [EffectNotBearing].
func statusStateOf(state generic.State) (EffectState, error) {
	switch state {
	case generic.Applies:
		return EffectApplies, nil
	case generic.DoesNotApply:
		return EffectDoesNotApply, nil
	case generic.Depends:
		return EffectDepends, nil
	case status.NotBearing:
		return EffectNotBearing, nil
	default:
		return "", fmt.Errorf("%w: status state %q", ErrInvalidWorld, state)
	}
}

// takesOf maps when a row's effect takes effect onto this seam's
// closed set: now is [ContributesNow], a choice the player makes is
// [LaterChoice], and a status that cannot be read is
// [ParticipationUnknown]. Anything else fails closed (ErrInvalidWorld).
func takesOf(takes status.Takes) (EffectParticipation, error) {
	switch takes {
	case status.TakesNow:
		return ContributesNow, nil
	case status.TakesChoice:
		return LaterChoice, nil
	case status.TakesUnknown:
		return ParticipationUnknown, nil
	default:
		return "", fmt.Errorf("%w: status row takes %q", ErrInvalidWorld, takes)
	}
}

// informedAttackOf is the attack profile an offer's rows are asked about, and
// whether the offer carries rows at all: every compiled Attack does, with its
// assembled weapon attack, as does a compiled Cast whose definition makes a
// spell attack. Every other offer — blockers included — carries none.
//
// An Attack the actor's statuses wield ([wieldAttackOffers]) is asked about
// as wielded, the profile the strike will roll; one they refuse carries no
// rows, since the strike it describes cannot be made.
func informedAttackOf(offer *compiledOffer) (*combatActions.AttackProfile, bool) {
	switch {
	case offer.wieldRefused != nil:
		return nil, false
	case offer.wielded != nil:
		return offer.wielded.Attack, true
	case offer.attack != nil:
		return offer.attack.Attack, true
	case offer.spell != nil && offer.spell.Cast != nil && offer.spell.Cast.Attack != nil:
		return offer.spell.Cast.Attack, true
	default:
		return nil, false
	}
}
