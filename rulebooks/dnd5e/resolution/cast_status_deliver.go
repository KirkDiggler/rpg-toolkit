// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// cast_status_deliver.go is what a cast on the statuses path delivers
// beside its statuses (courier plan R9, round 2): damage on a save, a heal,
// stabilizing and a move. Each reuses the one piece that already does it:
// the damage is rolled as the legacy contest rolls it ([rollContestDamage])
// and taken by the statuses path's target step ([courier.takeBlow]), so the
// target is asked damaged and hears dropped_to_zero and hurt and no damage
// chain is published; the heal is the cast's [preparedHealing], read back
// from the sheet's own report; stabilizing is [preparedStabilization]; the
// move is described, never walked, and its reaction is charged through the
// sheet's economy first when it pays one ([payForMove]'s rule).

// statusPrepare is the preflight a target owes before the door charges:
// a heal's recipient must be healable (its exclusions answer noEffect), a
// stabilize's must be a living character at 0 hit points.
//
// Errors: [ErrBadAction] for a recipient the heal or the stabilizing
// refuses.
func (m *castMachine) statusPrepare(cast *Participants, targetID string) (string, error) {
	noEffect := ""
	if m.profile.Healing != nil {
		var err error
		if noEffect, err = m.statusHealing(targetID).prepare(cast); err != nil {
			return "", err
		}
	}
	if m.profile.Stabilize {
		if err := m.statusStabilization(targetID).prepare(cast); err != nil {
			return "", err
		}
	}
	return noEffect, nil
}

// statusCause is the cast as the cause of what it deals: a spell, by its
// ref, raised by the caster.
func (m *castMachine) statusCause() dnd5eEvents.SaveCause {
	spell := m.spell
	return dnd5eEvents.SaveCause{Trigger: dnd5eEvents.SaveTriggerSpell, EffectRef: &spell, InstigatorID: m.casterID}
}

// statusPools is the damage the cast deals targetID: DamageIfInjured
// instead of Damage when the target is missing any hit points and the
// spell declares it, read once, before the save.
//
// Errors: a target with no sheet ([ErrNoSaver]).
func (m *castMachine) statusPools(targetID string) ([]damage.Damage, error) {
	if len(m.profile.DamageIfInjured) == 0 {
		return m.profile.Damage, nil
	}
	injured, err := saverIsInjured(m.cast, targetID)
	if err != nil {
		return nil, err
	}
	if injured {
		return m.profile.DamageIfInjured, nil
	}
	return m.profile.Damage, nil
}

// statusDamage rolls pools and has targetID take them through the courier,
// halved when a made save met a Half gate, and answers what landed and the
// target's hurt, left for the cast to hear ([castMachine.statusSaved]), or
// nil when it took nothing. Its dropped_to_zero can pause: the blow is
// then pending ([blowPaused]), and described is what its line will say.
//
// Errors: the roll's; the target step's, [blowPaused] included.
func (m *castMachine) statusDamage(ctx context.Context, targetID string, pools []damage.Damage, halved bool) (ImposedEffect, *courierEvent, string, error) {
	cause := m.statusCause()
	rolled, err := rollContestDamage(ctx, pools, m.roller, cause, m.spellName)
	if err != nil {
		return ImposedEffect{}, nil, "", err
	}
	described := describeDamage(pools)
	in := m.statusTargetStep(targetID, rolled)
	if halved {
		described += " (halved)"
		in.Halving = &damageHalving{Cause: cause, SourceName: m.spellName}
	}
	received, err := m.cast.courier.takeBlow(ctx, &in)
	if err != nil {
		return ImposedEffect{}, nil, described, err
	}
	return m.statusImposed(targetID, described, received), received.Hurt, described, nil
}

// statusTargetStep is the target step the cast's blow of components is
// taken through on targetID: its dropped_to_zero can pause, and its hurt
// is left to the cast.
func (m *castMachine) statusTargetStep(targetID string, components []dnd5eEvents.DamageComponent) targetStepInput {
	return targetStepInput{
		Dealt: dnd5eEvents.NewDamageChainEvent(dnd5eEvents.DamageChainInput{
			AttackerID: m.casterID, TargetID: targetID, Components: components,
			Frame: contestDamageFrame(m.cast, m.casterID, targetID),
		}),
		Cast: m.cast, Cause: m.statusCause(), Courier: m.cast.courier, LeaveHurt: true, DroppedPauses: true,
	}
}

// statusImposed is the cast's damage line on targetID, described, from
// what it received.
func (m *castMachine) statusImposed(targetID, described string, received receivedDamage) ImposedEffect {
	return ImposedEffect{
		Kind: ImposedDamage, Ref: cloneCoreRef(m.statusCause().EffectRef), Description: described, RecipientID: targetID,
		Amount: received.Applied.TotalDamage, Requested: received.Requested,
		Before: received.Applied.PreviousHP, After: received.Applied.CurrentHP,
		Components: received.Trace, Calculation: received.Calculation,
	}
}

// statusHealing is the cast's heal of targetID.
func (m *castMachine) statusHealing(targetID string) *preparedHealing {
	ref := m.spell
	return &preparedHealing{declaration: m.profile.Healing.Clone(), targetID: targetID,
		source:   dnd5eEvents.RollSource{Ref: &ref, Name: m.spellName, SourceID: m.casterID},
		excludes: slices.Clone(m.profile.HealingExcludes), roller: m.roller}
}

// statusStabilization is the cast's stabilizing of targetID.
func (m *castMachine) statusStabilization(targetID string) *preparedStabilization {
	return &preparedStabilization{targetID: targetID, source: m.spell, name: m.spellName}
}

// statusHeal heals targetID on the call's bus, the one heal every door
// publishes, and answers what the sheet applied (noEffect, an exclusion,
// heals nothing and says why).
//
// Errors: the bus's; the roll's; no sheet applying the heal ([ErrBadStep]).
func (m *castMachine) statusHeal(ctx context.Context, targetID, noEffect string) (ImposedEffect, error) {
	bus := m.cast.courier.bus
	var applied *dnd5eEvents.HealingAppliedEvent
	id, err := dnd5eEvents.HealingAppliedTopic.On(bus).Subscribe(ctx, func(_ context.Context, event dnd5eEvents.HealingAppliedEvent) error {
		if event.TargetID == targetID {
			applied = &event
		}
		return nil
	})
	if err != nil {
		return ImposedEffect{}, fmt.Errorf("watch healing applied: %w", err)
	}
	deliverErr := m.statusHealing(targetID).deliver(ctx, bus, m.cast, noEffect)
	if err := errors.Join(deliverErr, bus.Unsubscribe(ctx, id)); err != nil {
		return ImposedEffect{}, err
	}
	if applied == nil {
		return ImposedEffect{}, fmt.Errorf("%w: no sheet applied %s's heal to %q", ErrBadStep, m.spell.String(), targetID)
	}
	ref := m.spell
	return ImposedEffect{Kind: ImposedHealing, Ref: &ref, Description: m.spellName, RecipientID: targetID,
		Amount: applied.Applied, Requested: applied.Requested, Before: applied.HPBefore, After: applied.HPAfter,
		Calculation: dnd5eEvents.CloneRollCalculation(applied.Calculation)}, nil
}

// statusStabilize stabilizes targetID through its sheet.
//
// Errors: the sheet's refusal.
func (m *castMachine) statusStabilize(targetID string) (ImposedEffect, error) {
	fact, err := m.statusStabilization(targetID).deliver(m.cast)
	if err != nil {
		return ImposedEffect{}, err
	}
	ref := m.spell
	return ImposedEffect{Kind: ImposedStabilized, Ref: &ref, Description: fact.Name,
		RecipientID: targetID, Stabilization: fact.Stabilization}, nil
}

// statusMove is the cast's move of targetID, described for whoever owns
// the board: none (false) for a target that is down (the dropped are not
// pushed);
// a move the target cannot pay its reaction for, described and not taken;
// otherwise the reaction charged through the sheet's economy when the move
// pays one, then the move.
//
// Errors: a target with no sheet; the charge's.
func (m *castMachine) statusMove(ctx context.Context, targetID string) (ImposedEffect, bool, error) {
	target, err := combatantFor(m.cast, targetID)
	if err != nil {
		return ImposedEffect{}, false, err
	}
	if combat.IsDown(target) {
		return ImposedEffect{}, false, nil
	}
	move := directiveFor(m.profile.Move, m.casterID)
	ref := m.spell
	effect := ImposedEffect{Kind: ImposedMove, Ref: &ref, Description: describeMove(*move), RecipientID: targetID, Move: move}
	if move.Pays != combatActions.PaysNothing {
		left, err := reactionLeft(m.cast, targetID, target)
		if err != nil {
			return ImposedEffect{}, false, err
		}
		if !left {
			effect.NotTaken = noReactionToSpend
			return effect, true, nil
		}
		if err := payAtTheDoor(ctx, reactionCost(targetID), m.cast); err != nil {
			return ImposedEffect{}, false, fmt.Errorf("charge %q for a move: %w", targetID, err)
		}
	}
	return effect, true, nil
}
