// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// cast_status.go is the cast on the statuses path (courier plan R9): the
// spell's statuses given by the courier under the cast's one link, in this
// order —
//
//  1. cast, heard by the caster, with spell and harms (sanctuary ends on a
//     harmful cast);
//  2. cast_seen, heard by every other participant, with spell and attacker;
//  3. for each target in the order named: targeted, heard by the target
//     before anything is rolled (a Stop loses the spell against that holder:
//     sanctuary's failed save is the Warded outcome), ONLY for a target the
//     cast names ([castTargetMachine.caught]): an area's recipients are
//     caught, not targeted, and hear no targeted (call 25a); then the spell's save,
//     made through the courier, when it has one; then, on a failure or with
//     no save, each effect's status given in the order written (sanctuary
//     before the sanctuary_immune that would stop the next);
//  4. concentrating, given last to the caster under the same link when the
//     spell keeps concentration and anything was given under the link.
//
// An attack cast (guiding bolt) is the strike's, which raises attacked at
// its target (an attack's targeting, [status.Targeted]'s own godoc); a hit
// then gives the attack's OnHitStatuses to the target under the link.
//
// Every giving goes through [courier.give]: the recipient hears given first,
// the giver is the caster and the link is the cast's
// ([ActionInput.ApplicationID]). One cast is one link, so a link ending (the
// caster's concentrating ending) ends everything the cast gave but what an
// effect keeps outside it ([combatActions.CastEffect.IndependentDuration]:
// sanctuary_immune, given with no link).
//
// Damage on a save, a heal, stabilizing and a move are delivered beside the
// statuses, in the legacy contest's order ([castMachine.statusReach],
// cast_status_deliver.go). What this path does not carry is refused by name
// before the door charges anybody: damage with no save, an effect that
// gives no status, a status given for a count of rounds, and a save gate with more than one
// ability. An offer nobody answers pauses the cast, which freezes and
// resumes as the strike does (pose_cast_status.go).

// statusCastTarget is one target's preflighted state on the statuses path:
// a known target remembered somewhere it no longer is, and an attack cast's
// strike, already started.
type statusCastTarget struct {
	missed bool
	strike Step
	// noEffect is a heal's "No effect on <type>" for a target its
	// exclusions name, or "" ([preparedHealing.prepare]).
	noEffect string
	// unaffected is set when the cast does not affect this target, why its
	// reason ([castMachine.statusAffects]).
	unaffected bool
	why        string
}

// statusStart is Start on the statuses path: the preflight, and the first
// step, which raises cast. Nothing is heard or given before the door
// charges, so a cast the door refuses changes nothing.
//
// Errors: [ErrBadAction] for a shape this path does not carry or a giving
// with no link to give it under; the caster missing; every target check the
// legacy path makes (range, touch, a remembered target); an attack cast's
// strike preflight.
func (m *castMachine) statusStart(ctx context.Context, cast *Participants) (Step, error) {
	if _, err := cast.entity(m.casterID); err != nil {
		return nil, fmt.Errorf("%w: caster %q is absent: %w", ErrBadAction, m.casterID, err)
	}
	if err := m.statusCarried(); err != nil {
		return nil, err
	}
	if err := m.statusRefused(cast.courier); err != nil {
		return nil, err
	}
	m.outcome = CastOutcome{Spell: m.spell, CasterID: m.casterID}
	cast.courier.chooser = m.chooser
	cast.courier.useRoller(m.roller)
	if m.profile.Attack != nil && len(m.profile.Attack.Damage) > 0 {
		m.outcome.AttackDamageType = m.profile.Attack.Damage[0].Type
	}
	targets, err := m.statusPreflight(ctx, cast, 0)
	if err != nil {
		return nil, err
	}
	return Gather{name: "cast " + m.spell.String() + ", heard", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		if err := m.statusLetGo(ctx); err != nil {
			return nil, err
		}
		return m.statusHearCast(ctx, targets, "")
	}}, nil
}

// statusLetGo ends the caster's concentration, recast, as a spell that
// keeps concentration is cast: casting it ends the old at once, before
// anyone hears the cast, so a cast that stops to ask has already ended
// the old spell and its pause tells that (the break and everything under
// the old link). A caster concentrating on nothing, or a spell that keeps
// no concentration, ends nothing. The new concentration is given once
// the cast lands ([castMachine.statusConcentrate]).
//
// Errors: the ending's.
func (m *castMachine) statusLetGo(ctx context.Context) error {
	if m.profile.Concentrating == nil {
		return nil
	}
	id := status.ConcentratingID
	if m.profile.Concentrating.ID != "" {
		id = m.profile.Concentrating.ID
	}
	c := m.cast.courier
	held := false
	for _, st := range c.heldBy(m.casterID) {
		held = held || st.Name == id
	}
	if !held {
		return nil
	}
	_, err := c.end(ctx, sourced{Holder: m.casterID, Status: id},
		status.End{Status: id, To: "holder", Why: status.ReasonRecast},
		courierEvent{Holder: m.casterID, Parts: m.statusParts("")})
	return err
}

// statusPreflight checks each target from index from on, as the legacy
// path checks them, and starts an attack cast's strike at each: a target
// remembered where it no longer is is missed, a heal's or a stabilize's
// recipient is prepared. The targets before from are left unchecked (a
// resumed cast already reached them, pose_cast_status.go).
//
// Errors: a target's check; a strike's preflight.
func (m *castMachine) statusPreflight(ctx context.Context, cast *Participants, from int) ([]statusCastTarget, error) {
	targets := make([]statusCastTarget, len(m.targets))
	ids := make([]string, 0, len(m.targets))
	for _, target := range m.targets[min(from, len(m.targets)):] {
		ids = append(ids, target.targetID)
	}
	affected, err := m.statusAffects(ctx, cast, ids)
	if err != nil {
		return nil, err
	}
	for id, a := range affected {
		if a.unperceived {
			if m.unperceived == nil {
				m.unperceived = map[string]bool{}
			}
			m.unperceived[id] = true
		}
	}
	for i := from; i < len(m.targets); i++ {
		target := m.targets[i]
		missed, err := m.statusCheckTarget(ctx, cast, target.targetID)
		if err != nil {
			return nil, fmt.Errorf("target %d %q: %w", i, target.targetID, err)
		}
		targets[i].missed = missed
		targets[i].unaffected, targets[i].why = affected[target.targetID].unaffected, affected[target.targetID].why
		if targets[i].unaffected {
			continue
		}
		if !missed {
			if targets[i].noEffect, err = m.statusPrepare(cast, target.targetID); err != nil {
				return nil, fmt.Errorf("target %d %q: %w", i, target.targetID, err)
			}
		}
		if m.profile.Attack == nil || missed {
			continue
		}
		first, err := newAttackCast(m.statusStrikeDefinition(), m.casterID, target.targetID, m.roller, m.chooser).
			Start(ctx, cast)
		if err != nil {
			return nil, fmt.Errorf("target %d %q: %w", i, target.targetID, err)
		}
		targets[i].strike = first
	}
	return targets, nil
}

// statusRefused refuses the cast whole, before anything is paid, when
// every giving it would make to a target is refused
// ([status.Game.RefusesGiving]): each target already holds what the
// spell gives ("already guided"), so the cast does nothing and the caster
// keeps the action (rpg-project#1932). A cast with a target that does not
// refuse goes on, and each holder is skipped where its giving is made
// ([castMachine.statusDeliver]), as a chosen giving skips its holders.
//
// Errors: [SecondGivingRefusedError] in the first refusal's words;
// [courier.refusesGiving]'s.
func (m *castMachine) statusRefused(c *courier) error {
	givings, refused, said := 0, 0, ""
	for _, t := range m.targets {
		for _, e := range m.profile.Effects {
			if e.Recipient != combatActions.CastRecipientTarget {
				continue
			}
			givings++
			words, refuses, err := c.refusesGiving(t.targetID, e.Status.ID)
			if err != nil {
				return err
			}
			if refuses {
				refused++
				if said == "" {
					said = words
				}
			}
		}
	}
	if givings > 0 && refused == givings {
		return &SecondGivingRefusedError{Words: said}
	}
	return nil
}

// statusCarried refuses, before anything is charged, what the statuses
// path does not carry (the file's godoc), and a cast that gives a status
// with no link to give it under.
func (m *castMachine) statusCarried() error {
	p := m.profile
	refuse := func(what string) error {
		return fmt.Errorf("%w: %s on the statuses path: %s is not carried yet", ErrBadAction, m.spell.String(), what)
	}
	switch {
	case (len(p.Damage) > 0 || len(p.DamageIfInjured) > 0) && p.Save == nil:
		return fmt.Errorf("%w: %s deals damage with no save, which this module cannot yet deliver", ErrBadAction, m.spell.String())
	case p.Healing != nil && m.roller == nil:
		return fmt.Errorf("%w: healing requires a roller", ErrBadAction)
	case p.Save != nil && len(p.Save.Abilities) != 1:
		return refuse("a save of more than one ability")
	case p.Save != nil && len(p.Effects) > 1:
		// A save's scope is one saver, one gate, one status: more than one
		// effect on one save is refused rather than half-delivered.
		return fmt.Errorf("%w: %s declares %d effects on one save, and a contest delivers one",
			ErrBadAction, m.spell.String(), len(p.Effects))
	case p.Save != nil && len(p.Effects) == 1 && p.Effects[0].Recipient != combatActions.CastRecipientTarget:
		// What a failed save gives lands on the saver, never the caster.
		return fmt.Errorf("%w: %s contests a save and delivers to its caster, which no contest can do",
			ErrBadAction, m.spell.String())
	}
	for _, pools := range [][]damage.Damage{p.Damage, p.DamageIfInjured} {
		if len(pools) == 0 {
			continue
		}
		if err := damage.Validate(pools); err != nil {
			return fmt.Errorf("%w: %w", ErrBadAction, err)
		}
	}
	if p.Save != nil {
		// The gate is judged against what the cast delivers before anything
		// is charged or rolled, as a contest's is ([validateGate]): half is
		// for one damage type, and for damage alone.
		types := map[damage.Type]struct{}{}
		for _, pool := range p.Damage {
			types[pool.Type] = struct{}{}
		}
		shape := contestShape{damageOnly: len(p.Damage) > 0 && len(p.Effects) == 0, damageTypes: len(types)}
		if err := validateGate(p.Save, shape); err != nil {
			return err
		}
	}
	givings := 0
	for i, e := range p.Effects {
		if e.Status == nil {
			return refuse(fmt.Sprintf("effect %d, which gives no status", i))
		}
		if err := statusGivingCarried(*e.Status, refuse); err != nil {
			return err
		}
		givings++
	}
	if p.Attack != nil {
		if p.Attack.OnHitSave != nil {
			return refuse("a save against what the attack's hit gives")
		}
		for _, g := range p.Attack.OnHitStatuses {
			if err := statusGivingCarried(g, refuse); err != nil {
				return err
			}
			givings++
		}
	}
	if p.Area != nil && p.Area.Place != nil {
		if err := statusGivingCarried(p.Area.Place.Status, refuse); err != nil {
			return err
		}
		if m.areaCenter == nil {
			return fmt.Errorf("%w: %s opens a place and names no centre for it", ErrBadAction, m.spell.String())
		}
		givings++
	}
	if givings > 0 && m.statusLink == "" {
		return fmt.Errorf("%w: %s gives statuses and names no application to give them under: "+
			"the caller sets ActionInput.ApplicationID", ErrBadAction, m.spell.String())
	}
	return nil
}

// statusGivingCarried refuses a giving this path does not carry: one given
// for a count of rounds. A giving names its status by id, which the Game
// holds or refuses where it is given.
func statusGivingCarried(g combatActions.StatusGiving, refuse func(string) error) error {
	if g.Rounds > 0 {
		return refuse(fmt.Sprintf("%q given for %d rounds", g.ID, g.Rounds))
	}
	return nil
}

// statusCheckTarget is the legacy path's check of one named target (the
// same switch as [castMachine.Start]): it reports a known target remembered
// where it no longer is.
func (m *castMachine) statusCheckTarget(ctx context.Context, cast *Participants, targetID string) (bool, error) {
	switch {
	case m.profile.Target == combatActions.CastTargetKnownCreature:
		return validateKnownCreatureTarget(ctx, cast, m.casterID, targetID, m.profile.RangeFeet, m.staleTargetPolicy)
	case m.profile.Target == combatActions.CastTargetTouch:
		return false, validateTouchTarget(ctx, m.casterID, targetID)
	case m.profile.Healing != nil:
		return false, validateRangedHealingTarget(ctx, m.casterID, targetID, m.profile.RangeFeet)
	case m.derivedTargets:
		return false, castRecipientIsEligible(cast, targetID)
	default:
		return false, validateCastTarget(ctx, cast, m.casterID, targetID, m.profile.RangeFeet)
	}
}

// statusStrikeDefinition is the definition an attack cast's strike runs on
// this path: the spell's attack with no rider of its own (no OnHitStatuses,
// no OnHitSave), because the cast gives the hit's statuses itself and the
// strike gives only what its own definition carries, so the two never both
// give.
func (m *castMachine) statusStrikeDefinition() combatActions.Definition {
	attack := m.profile.Attack.Clone()
	attack.OnHitStatuses, attack.OnHitSave = nil, nil
	cast := m.profile.Clone()
	cast.Attack = &attack
	return combatActions.Definition{Ref: m.spell, Name: m.spellName, Cast: &cast}
}

// statusParts are the parts of the cast a step may name.
func (m *castMachine) statusParts(targetID string) map[string][]string {
	targets := make([]string, 0, len(m.targets))
	for _, t := range m.targets {
		targets = append(targets, t.targetID)
	}
	parts := map[string][]string{"attacker": {m.casterID}, "caster": {m.casterID}, "targets": targets}
	if targetID != "" {
		parts["target"] = []string{targetID}
	}
	return parts
}

// statusHarms is whether the cast harms targetID ([status.FacetHarms]): Yes
// when the caster's authoritative stance toward it is hostile, No when it is
// known and not hostile. A cast on oneself harms nobody. A stance that
// cannot be read fails the cast (R13): a ward decided by harms is never
// skipped because nobody could say.
//
// Errors: no cast installed ([ErrBadWorld]); a stance the cast cannot
// answer (wrapping [contributions.ErrRuleCannotAnswer]).
func (m *castMachine) statusHarms(ctx context.Context, targetID string) (generic.Value, error) {
	if targetID == m.casterID {
		return status.No, nil
	}
	cast, ok := gamectx.CastOf(ctx)
	if !ok {
		return "", fmt.Errorf("%w: whether %s harms %q: no cast installed", ErrBadWorld, m.spell.String(), targetID)
	}
	stance, known := authoritativeStance(cast, m.casterID, targetID).Get()
	if !known {
		return "", fmt.Errorf("whether %s harms %q: %w: the stance from %q is unknown",
			m.spell.String(), targetID, contributions.ErrRuleCannotAnswer, m.casterID)
	}
	return pick(stance == contributions.StanceHostile, status.Yes, status.No), nil
}

// statusHearCast raises cast at the caster (harms Yes when any target's
// stance is hostile, No when none is; a stance that cannot be read fails
// the cast, [castMachine.statusHarms]) and
// cast_seen at every other participant, then goes on to the targets. after
// is the participant whose hearing a resumed cast already finished ("" for
// a fresh cast, the caster for one that paused in its own): the hearings
// start after it. An offer nobody answers pauses the cast
// ([castMachine.statusPose]).
//
// Errors: whatever a hearing returns but a pause.
func (m *castMachine) statusHearCast(ctx context.Context, targets []statusCastTarget, after string) (Step, error) {
	c := m.cast.courier
	parts := m.statusParts("")
	if after == "" {
		facts := generic.Facts{status.FacetSpell: generic.Value(m.spell.ID)}
		harms := status.No
		for _, t := range m.targets {
			h, err := m.statusHarms(ctx, t.targetID)
			if err != nil {
				return nil, err
			}
			if h == status.Yes {
				harms = status.Yes
			}
		}
		facts[status.FacetHarms] = harms
		if _, err := c.hear(ctx, courierEvent{Holder: m.casterID, Parts: parts,
			Event: generic.Event{Subject: status.Cast, Facts: facts}}); err != nil {
			return m.statusPose(err, castPhaseSeen, m.casterID, 0)
		}
		after = m.casterID
	}
	reached := after == m.casterID
	for _, id := range m.cast.order {
		if !reached {
			reached = id == after
			continue
		}
		if id == m.casterID {
			continue
		}
		seen := generic.Facts{status.FacetSpell: generic.Value(m.spell.ID), status.FacetAttacker: generic.Value(m.casterID)}
		if _, err := c.hear(ctx, courierEvent{Holder: id, Parts: parts,
			Event: generic.Event{Subject: status.CastSeen, Facts: seen}}); err != nil {
			return m.statusPose(err, castPhaseSeen, id, 0)
		}
	}
	return m.statusTarget(targets, 0), nil
}

// statusTarget is the step for target index, then the next, then the
// concentration and the outcome.
func (m *castMachine) statusTarget(targets []statusCastTarget, index int) Step {
	if index >= len(m.targets) {
		return Gather{name: "cast " + m.spell.String() + ", concentration", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			if err := m.statusOpenPlace(ctx); err != nil {
				return nil, err
			}
			if err := m.statusConcentrate(ctx); err != nil {
				return nil, err
			}
			return Done{Outcome: m.outcome}, nil
		}}
	}
	targetID := m.targets[index].targetID
	next := func() Step { return m.statusTarget(targets, index+1) }
	if targets[index].missed {
		m.told(CastTargetOutcome{TargetID: targetID, Missed: true})
		return next()
	}
	if targets[index].unaffected {
		// Caught and not affected: it hears nothing of the cast.
		m.told(CastTargetOutcome{TargetID: targetID, Unaffected: true, UnaffectedWhy: targets[index].why})
		return next()
	}
	if targets[index].strike != nil {
		return m.statusStrike(startedStatusMachine{first: targets[index].strike}, targets, index)
	}
	return Gather{name: "cast " + m.spell.String() + " on " + targetID, run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		c := m.cast.courier
		savesBefore, told := len(c.saves), len(m.cast.saved)
		// AN AREA TARGETS NOBODY (call 25a): a recipient the cast did not
		// name is caught, not targeted, so it hears no targeted and nothing
		// on targeted (Sanctuary's ward against spells) answers for it. The
		// spell reaches it, and its own save decides the rest.
		if m.targets[index].caught {
			if err := m.statusReach(ctx, targetID, targets[index].noEffect, nil, savesBefore); err != nil {
				return m.statusPose(err, castPhaseTargeted, "", index)
			}
			return next(), nil
		}
		facts, err := m.statusTargetedFacts(ctx, targetID)
		if err != nil {
			return nil, err
		}
		h, err := c.hear(ctx, courierEvent{Holder: targetID, Parts: m.statusParts(targetID),
			Event: generic.Event{Subject: status.Targeted, Facts: facts}})
		if err != nil {
			return m.statusPose(err, castPhaseTargeted, "", index)
		}
		// A save told while the target heard targeted decided whether the
		// spell reached it.
		m.cast.gateSaves(told)
		if err := m.statusReach(ctx, targetID, targets[index].noEffect, h.Answers, savesBefore); err != nil {
			return m.statusPose(err, castPhaseTargeted, "", index)
		}
		return next(), nil
	}}
}

// statusStrike is target index's strike, run by machine (fresh, or resumed
// from its own pause), then the next target. A pause inside the strike is
// the cast's ([castMachine.statusPoseStrike]).
func (m *castMachine) statusStrike(machine Machine, targets []statusCastTarget, index int) Step {
	targetID := m.targets[index].targetID
	return Request{
		name:    "cast " + m.spell.String() + " on " + targetID,
		machine: machine,
		onPause: func(_ context.Context, inner Pause) (Step, error) { return m.statusPoseStrike(index, inner) },
		next: func(ctx context.Context, out Outcome) (Step, error) {
			if err := m.statusStruck(ctx, targetID, out); err != nil {
				return nil, err
			}
			return m.statusTarget(targets, index+1), nil
		},
	}
}

// statusStruck records an attack cast's strike on targetID and, on a hit,
// gives the attack's OnHitStatuses to the target under the link. Those
// ride the hit: one the target cannot hold is not given and is told on
// [Output.Refused] ([courier.riderNotHeld]).
func (m *castMachine) statusStruck(ctx context.Context, targetID string, out Outcome) error {
	struck, ok := out.(StrikeOutcome)
	if !ok {
		return fmt.Errorf("%w: %s's attack produced %T", ErrBadStep, m.spell.String(), out)
	}
	result := CastTargetOutcome{TargetID: targetID}
	if struck.Warded != nil {
		result.Warded = struck.Warded
		m.told(result)
		return nil
	}
	result.Attack = &struck
	// A strike resumed after its blow landed reports the Continued half,
	// which is a hit told at the pause: what the hit gives is given now.
	if struck.Hit || struck.Continued {
		mark := len(m.cast.courier.given)
		for _, g := range m.profile.Attack.OnHitStatuses {
			apply := status.Apply{Status: g.ID, To: targetID, With: maps.Clone(g.With), Link: m.statusLink}
			notHeld, err := m.cast.courier.riderNotHeld(m.statusFrom(), apply)
			if err != nil {
				return err
			}
			if notHeld {
				continue
			}
			if err := m.statusGive(ctx, targetID, apply); err != nil {
				return err
			}
		}
		if m.profile.Move != nil {
			move := directiveFor(m.profile.Move, m.casterID)
			ref := m.spell
			result.Applied = append(result.Applied, ImposedEffect{
				Kind: ImposedMove, Ref: &ref, Description: describeMove(*move), RecipientID: targetID, Move: move,
			})
		}
		result.Applied = append(result.Applied, m.statusApplied(mark)...)
	}
	m.told(result)
	return nil
}

// statusTargetedFacts are the facts targeted carries at targetID: the
// spell, the caster as attacker, harms, and by save when the spell has
// one.
//
// Errors: [castMachine.statusHarms]'s.
func (m *castMachine) statusTargetedFacts(ctx context.Context, targetID string) (generic.Facts, error) {
	harms, err := m.statusHarms(ctx, targetID)
	if err != nil {
		return nil, err
	}
	facts := generic.Facts{status.FacetSpell: generic.Value(m.spell.ID), status.FacetAttacker: generic.Value(m.casterID),
		status.FacetHarms: harms}
	if m.profile.Save != nil {
		facts[status.FacetBy] = status.BySave
	}
	return facts, nil
}

// statusReach is one target of a cast with no attack, once the target has
// heard targeted and answered: a Stop among answers is the ward (the spell
// is lost against it, the ward's save made since savesBefore); otherwise the
// save, then what it costs, in the legacy contest's order: a made save
// against a Half gate deals half the damage and nothing else; a failed
// save, or no save, deals the damage, heals, stabilizes, gives the
// effects' statuses in the order written, and last describes the move
// ([castMachine.statusDeliver]). noEffect is a heal's exclusion, or "".
func (m *castMachine) statusReach(ctx context.Context, targetID, noEffect string, answers []sourced, savesBefore int) error {
	if len(status.Of[status.Stop](dosOf(answers))) > 0 {
		m.told(CastTargetOutcome{TargetID: targetID, Warded: m.statusWard(savesBefore)})
		return nil
	}
	if m.profile.Save == nil {
		return m.statusSaved(ctx, targetID, noEffect, nil, nil)
	}
	// Read before the save is rolled, as the legacy contest reads it
	// before anything is dealt.
	pools, err := m.statusPools(targetID)
	if err != nil {
		return err
	}
	door, err := m.statusSaveDoor(ctx, targetID)
	if err != nil {
		return err
	}
	open := newOpenTest(door)
	if err := m.cast.courier.carryTest(ctx, door, open, nil); err != nil {
		var stop *courierPaused
		if errors.As(err, &stop) {
			return &castSavePaused{stop: err, open: open, pools: pools, noEffect: noEffect}
		}
		return err
	}
	return m.statusSaved(ctx, targetID, noEffect, pools, open.Test)
}

// statusSaved is what the cast costs targetID once its save, if it has one,
// is settled (t, nil for none), in the legacy contest's order: a made save
// against a Half gate deals half of pools and nothing else; a failed save,
// or no save, deals pools, then delivers ([castMachine.statusDelivered]).
// The target hears hurt from the damage where the cast can pause: an offer
// nobody answers stops it ([castHurtPaused]), the damage landed.
//
// Errors: the damage's; the hearing's; the delivery's.
func (m *castMachine) statusSaved(ctx context.Context, targetID, noEffect string, pools []damage.Damage, t *pendingTest) error {
	result := CastTargetOutcome{TargetID: targetID}
	deliver := true
	if t != nil {
		contest := m.statusSaveOf(t)
		result.Save = contest
		deliver = !contest.Succeeded
		if len(pools) > 0 && (deliver || m.profile.Save.OnSuccess == saves.Half) {
			dealt, hurt, described, err := m.statusDamage(ctx, targetID, pools, !deliver)
			var stop *blowPaused
			if errors.As(err, &stop) {
				return &castDroppedPaused{stop: stop.stop, landing: stop.landing, hp: stop.hp, described: described,
					result: result, deliver: deliver, noEffect: noEffect}
			}
			if err != nil {
				return err
			}
			return m.statusLanded(ctx, result, dealt, hurt, deliver, noEffect)
		}
	}
	return m.statusDelivered(ctx, result, deliver, noEffect)
}

// statusLanded adds dealt, the damage landed, to result, the target's
// outcome so far; the target hears hurt where the cast can pause (an offer
// nobody answers stops it, [castHurtPaused]); then the cast delivers
// ([castMachine.statusDelivered]).
//
// Errors: the hearing's; the delivery's.
func (m *castMachine) statusLanded(ctx context.Context, result CastTargetOutcome, dealt ImposedEffect, hurt *courierEvent, deliver bool, noEffect string) error {
	result.Applied = append(result.Applied, dealt)
	if hurt != nil {
		if _, err := m.cast.courier.hear(ctx, *hurt); err != nil {
			if errors.As(err, new(*courierPaused)) {
				return &castHurtPaused{stop: err, result: result, deliver: deliver, noEffect: noEffect}
			}
			return err
		}
	}
	return m.statusDelivered(ctx, result, deliver, noEffect)
}

// castDroppedPaused is a cast's target stopped at an offer in the
// dropped_to_zero its damage brought (Undead Fortitude's save): the
// courier's pause, the blow pending and the target's hit points before it
// ([blowPaused]), the damage line's description, the target's outcome so
// far (its save), whether the cast still delivers to it, and a heal's
// exclusion.
type castDroppedPaused struct {
	stop      error
	landing   *pendingBlow
	hp        int
	described string
	result    CastTargetOutcome
	deliver   bool
	noEffect  string
}

// Error is the courier's pause's.
func (p *castDroppedPaused) Error() string { return p.stop.Error() }

// Unwrap is the courier's pause.
func (p *castDroppedPaused) Unwrap() error { return p.stop }

// statusDelivered finishes result, the target's outcome so far: when
// deliver (no save, or a failed one) what the cast lands
// ([castMachine.statusDeliver]); then the save's imposed, and the target
// on the cast's outcome.
//
// Errors: the delivery's.
func (m *castMachine) statusDelivered(ctx context.Context, result CastTargetOutcome, deliver bool, noEffect string) error {
	if deliver {
		delivered, err := m.statusDeliver(ctx, result.TargetID, noEffect)
		if err != nil {
			return err
		}
		result.Applied = append(result.Applied, delivered...)
	}
	if result.Save != nil {
		result.Save.Imposed = result.Applied
	}
	m.told(result)
	return nil
}

// castHurtPaused is a cast's target stopped at an offer on the hurt its
// damage dealt: the courier's pause, the target's outcome so far (the
// save and the damage landed), whether the cast still delivers to it,
// and a heal's exclusion.
type castHurtPaused struct {
	stop     error
	result   CastTargetOutcome
	deliver  bool
	noEffect string
}

// Error is the courier's pause's.
func (p *castHurtPaused) Error() string { return p.stop.Error() }

// Unwrap is the courier's pause.
func (p *castHurtPaused) Unwrap() error { return p.stop }

// statusDeliver is what a cast lands on targetID once nothing stands in
// its way (no save, or a failed one): the heal, the stabilizing, each
// effect's status in the order written, then the move, last, so what the
// cast put on the creature is on it before it is moved.
func (m *castMachine) statusDeliver(ctx context.Context, targetID, noEffect string) ([]ImposedEffect, error) {
	c := m.cast.courier
	var applied []ImposedEffect
	if m.profile.Healing != nil {
		healed, err := m.statusHeal(ctx, targetID, noEffect)
		if err != nil {
			return nil, err
		}
		applied = append(applied, healed)
	}
	if m.profile.Stabilize {
		stable, err := m.statusStabilize(targetID)
		if err != nil {
			return nil, err
		}
		applied = append(applied, stable)
	}
	mark := len(c.given)
	for _, e := range m.profile.Effects {
		recipient, counterpart := m.casterID, targetID
		if e.Recipient == combatActions.CastRecipientTarget {
			recipient, counterpart = targetID, m.casterID
		}
		with := maps.Clone(e.Status.With)
		if with == nil {
			with = map[string]any{}
		}
		maps.Copy(with, e.WithByOption[m.option])
		if e.CounterpartHole != "" {
			with[e.CounterpartHole] = counterpart
		}
		link := m.statusLink
		if e.IndependentDuration {
			link = ""
		}
		// A holder whose status refuses a second giving is skipped
		// ([castMachine.statusRefused]): it keeps what it holds.
		_, refuses, err := c.refusesGiving(recipient, e.Status.ID)
		if err != nil {
			return nil, err
		}
		if refuses {
			continue
		}
		if err := m.statusGive(ctx, recipient, status.Apply{Status: e.Status.ID, To: recipient, With: with, Link: link}); err != nil {
			return nil, err
		}
	}
	applied = append(applied, m.statusApplied(mark)...)
	if m.profile.Move != nil {
		moved, ok, err := m.statusMove(ctx, targetID)
		if err != nil {
			return nil, err
		}
		if ok {
			applied = append(applied, moved)
		}
	}
	return applied, nil
}

// told adds result, one target's outcome, to the cast's, marked when the
// caster does not perceive the target ([CastTargetOutcome.Unperceived]).
func (m *castMachine) told(result CastTargetOutcome) {
	result.Unperceived = m.unperceived[result.TargetID]
	m.outcome.Targets = append(m.outcome.Targets, result)
}

// statusWard is the ward that lost the spell: the last save made since
// mark, the caster's, as a [WardOutcome] naming the ward's giver.
func (m *castMachine) statusWard(mark int) *WardOutcome {
	c := m.cast.courier
	for i := len(c.saves) - 1; i >= mark; i-- {
		thrown := c.saves[i]
		if thrown.Saver != m.casterID || thrown.Test == nil || thrown.Test.Die == nil {
			continue
		}
		m.cast.wardSaveTold(m.casterID, status.RefOf(thrown.By.Status).String())
		return &WardOutcome{SourceID: m.statusGiverOf(thrown.By), Ability: thrown.Ability, Save: savingThrowOf(thrown.Test)}
	}
	return &WardOutcome{Ability: abilities.WIS}
}

// statusGiverOf is the giver of the status src names, when its holder still
// holds it, and src's holder otherwise ([courier.sourceOf]).
func (m *castMachine) statusGiverOf(src heldSource) string {
	return m.cast.courier.sourceOf(src)
}

// statusSaveDoor is the spell's saving throw made by saverID as the
// courier throws it ([courier.gateTest]): save heard by the saver, the d20
// sourced to the spell and its caster, rolled heard.
//
// Errors: [courier.gateTest]'s.
func (m *castMachine) statusSaveDoor(ctx context.Context, saverID string) (*doorTest, error) {
	spell := m.spell
	return m.cast.courier.gateTest(ctx, &gateSave{
		Saver: saverID, Gate: m.profile.Save,
		Source: dnd5eEvents.RollSource{Ref: &spell, Name: m.spellName, SourceID: m.casterID},
		Parts:  m.statusParts(saverID),
	})
}

// castSavePaused is a cast's save stopped at an offer: the courier's pause,
// the save where it stands, and what the target's reach needs to go on
// after it (the damage pools read before the save, a heal's exclusion).
type castSavePaused struct {
	stop     error
	open     *openTest
	pools    []damage.Damage
	noEffect string
}

// Error is the courier's pause's.
func (p *castSavePaused) Error() string { return p.stop.Error() }

// Unwrap is the courier's pause.
func (p *castSavePaused) Unwrap() error { return p.stop }

// statusSaveOf is the settled save t as the cast's contest outcome
// ([courier.gateOutcome]).
func (m *castMachine) statusSaveOf(t *pendingTest) *ContestOutcome {
	return m.cast.courier.gateOutcome(m.profile.Save, t)
}

// statusGive gives one status from the cast: the caster is the giver
// ([courier.give] fills it), the step carried under cast at the caster.
func (m *castMachine) statusGive(ctx context.Context, targetID string, apply status.Apply) error {
	_, err := m.cast.courier.giveOne(ctx, m.statusFrom(), apply, courierEvent{Holder: m.casterID, Parts: m.statusParts(targetID),
		Event: generic.Event{Subject: status.Cast}})
	return err
}

// statusFrom is every cast giving's source: the caster, the spell as its
// origin.
func (m *castMachine) statusFrom() sourced {
	return sourced{Holder: m.casterID, Status: m.spell.ID, From: status.OriginOfRef(&m.spell)}
}

// statusOpenPlace opens the cast's place, when the spell opens one
// ([combatActions.CastArea.Place]): a new holder whose id is the cast's
// link, given the place's status under that link with the spell as its
// origin, as every cast giving is. That is a giving under the link, so the
// caster's concentrating and spell_lasting follow it
// ([castMachine.statusConcentrate]); when either ends, its letting go ends
// the place's status, and the place, holding nothing, closes. The area the
// encounter opens for it is the cast's outcome, under the same id.
//
// Errors: a place id already standing ([ErrBadAction]); the giving's.
func (m *castMachine) statusOpenPlace(ctx context.Context) error {
	if m.profile.Area == nil || m.profile.Area.Place == nil {
		return nil
	}
	place := m.profile.Area.Place
	id := m.statusLink
	if err := m.cast.courier.openPlace(id); err != nil {
		return err
	}
	with := maps.Clone(place.Status.With)
	if with == nil {
		with = map[string]any{}
	}
	// The giving carries the cast's link; the courier fills it into the
	// status's hole only when the status reads one ([courier.fillLink]): a
	// burning floor's marker given under it, never Fog Cloud's.
	if err := m.statusGive(ctx, id, status.Apply{Status: place.Status.ID, To: id, With: with, Link: m.statusLink}); err != nil {
		return err
	}
	m.outcome.openedArea = &encounter.SightAreaInput{
		ID: id, SourceID: id, Ref: m.spell.String(), Name: m.spellName, Center: *m.areaCenter,
		RadiusFeet: m.profile.Area.Footprint.SizeFeet, Told: place.Told,
	}
	return nil
}

// statusConcentrate gives the caster what keeps the spell up, under the
// cast's link, when something landed under the link: the spell's lasting
// (spell_lasting, the cast's one duration count, when the spell has a
// maintenance), then concentrating last (when the spell keeps
// concentration). Each giving's With passes through as the profile names
// it (rounds, the save's ability); the cast fills only giver and link.
// A second concentration's giving replaces the first (concentrating's
// again), which ends everything of the first's link.
func (m *castMachine) statusConcentrate(ctx context.Context) error {
	if m.profile.Lasting == nil && m.profile.Concentrating == nil {
		return nil
	}
	landed := false
	for _, g := range m.cast.courier.given {
		if !g.Stopped && g.Link == m.statusLink && g.Giver == m.casterID {
			landed = true
			break
		}
	}
	if !landed {
		return nil
	}
	if err := m.statusKeep(ctx, m.profile.Lasting, status.SpellLastingID); err != nil {
		return err
	}
	return m.statusKeep(ctx, m.profile.Concentrating, status.ConcentratingID)
}

// statusKeep gives held to the caster under the cast's link, as id when
// held names none. A nil held gives nothing.
func (m *castMachine) statusKeep(ctx context.Context, held *combatActions.StatusGiving, id string) error {
	if held == nil {
		return nil
	}
	if held.ID != "" {
		id = held.ID
	}
	with := maps.Clone(held.With)
	if with == nil {
		with = map[string]any{}
	}
	with[status.LinkHole] = m.statusLink
	c := m.cast.courier
	mark := len(c.given)
	if err := m.statusGive(ctx, m.casterID, status.Apply{Status: id, To: m.casterID, With: with, Link: m.statusLink}); err != nil {
		return err
	}
	// The keeper is the cast's to tell, as its concentration and its
	// lasting, never as a status given: it is marked told so the call
	// does not tell it again ([courier.untoldGivings]). Only the keeper's
	// own giving: anything its giving set off is still the call's to tell.
	for i := mark; i < len(c.given); i++ {
		if g := c.given[i]; g.Holder == m.casterID && g.Status == id && g.Link == m.statusLink {
			c.given[i].Told, c.given[i].Keeper = true, true
		}
	}
	return nil
}

// statusApplied is every giving that landed since mark, as the cast's
// applied effects ([appliedStatuses]).
func (m *castMachine) statusApplied(mark int) []ImposedEffect {
	return appliedStatuses(m.cast.courier, mark)
}

// appliedStatuses is every giving that landed on c since mark, as applied
// effects: the status's ref and title, the recipient, its address
// (member, ref, link) and its giver beside the address. A copy a giving
// replaced is told just ahead of it, as a removal with the reason
// [generic.Replaced] ([givenRecord.Replaced]), as the record reads
// the rules: the old copy came off, then the new one went on.
//
// It tells what it reads: each giving it reads is marked told
// ([givenRecord.Told]), so the call does not tell it again.
func appliedStatuses(c *courier, mark int) []ImposedEffect {
	var applied []ImposedEffect
	for i := mark; i < len(c.given); i++ {
		applied = append(applied, c.tell(i)...)
	}
	return applied
}

// untoldGivings is every giving of the call no teller has told yet
// ([givenRecord.Told]), told as [appliedStatuses] tells them and marked
// told: what the call itself tells on [Output.Given], a boundary's
// [BoundaryOutcome.Given] or a rest's Given. A giving to a place is not
// here. A nil courier gave nothing.
func (c *courier) untoldGivings() []ImposedEffect {
	if c == nil {
		return nil
	}
	var out []ImposedEffect
	for i := range c.given {
		// A place is no participant: its givings are its area's to tell
		// (a cast's opened area, a place's DirtyPlaces), never a member's,
		// as its endings are never on Output.Ended ([goneRecord.place]).
		if !c.given[i].Told && !c.isPlace(c.given[i].Holder) {
			out = append(out, c.tell(i)...)
		}
	}
	return out
}

// tell is giving i as applied effects ([courier.imposed]), marked told
// when anything is told of it: a giving no one is told
// ([givenRecord.untold]) is left as it was.
func (c *courier) tell(i int) []ImposedEffect {
	applied := c.imposed(c.given[i])
	if len(applied) > 0 {
		c.given[i].Told = true
	}
	return applied
}

// imposed is the giving g as applied effects: the copy it replaced, as a
// removal, then the giving. Nothing for a giving no one is told
// ([givenRecord.untold]).
func (c *courier) imposed(g givenRecord) []ImposedEffect {
	if g.untold() {
		return nil
	}
	var applied []ImposedEffect
	for _, r := range g.Replaced {
		address := status.Address{Holder: r.Holder, Status: g.Status, Link: r.Gone.Link}
		applied = append(applied, removedEffect(address, r.Title, string(generic.Replaced),
			fmt.Sprintf("%s replaced by a newer instance", r.Title)))
	}
	return append(applied, ImposedEffect{
		Kind: ImposedStatusGiven, Ref: status.RefOf(g.Status), Description: c.givenTitle(g),
		Detail:      c.instanceDetail(g),
		RecipientID: g.Holder,
		Address:     status.Address{Holder: g.Holder, Status: g.Status, Link: g.heldLink()},
		GiverID:     g.Giver,
		Given:       g.Given,
		Deepened:    g.Deepened,
		From:        g.From,
		FromLink:    g.FromLink,
	})
}

// startedStatusMachine is [startedMachine] on the statuses path: an attack
// cast's strike, preflighted at the cast's Start, handed to the driver as a
// statuses door so the one-flip guard reads the call the way the cast did.
type startedStatusMachine struct{ first Step }

// Start hands back the step the cast's preflight already started.
func (m startedStatusMachine) Start(context.Context, *Participants) (Step, error) {
	return m.first, nil
}

// tellingWitness, when set, is shown each call's courier, the machine it
// ran (nil for a rest) and its output as the call returns ([witness]). It
// is nil in every build: only this package's tests set it (TestMain), to
// hold the law that every giving is told once over the whole suite
// ([courier.untoldGivings]), across a pause and its resume
// ([resumeWitness]). Nothing in the package reads what it sees.
var tellingWitness func(c *courier, ran Machine, out any)

// resumeWitness, when set, is shown each pause [Resume] takes up and the
// machine it returns, so [tellingWitness] can hold a resumed call to what
// the paused call left untold. Nil in every build but this package's
// tests.
var resumeWitness func(frozen []byte, m Machine)

// checkWitness, when set, is shown each check's courier, the pause it
// took up (nil for [MakeCheck]; the frozen bytes for [ResumeCheck]) and
// its output, so [tellingWitness]'s law holds the check door too, across
// its own pauses. Nil in every build but this package's tests.
var checkWitness func(c *courier, frozen []byte, out *CheckOutput)

// witnessCheck shows c, frozen and out to [checkWitness] when a test has
// set it.
func witnessCheck(c *courier, frozen []byte, out *CheckOutput) {
	if checkWitness != nil {
		checkWitness(c, frozen, out)
	}
}

// witness shows c, ran and out to [tellingWitness] when a test has set it;
// in every other build the call does nothing but read that it is unset.
func witness(c *courier, ran Machine, out any) {
	if tellingWitness != nil {
		tellingWitness(c, ran, out)
	}
}
